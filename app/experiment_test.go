package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"form/config"
	"form/internal/auth"
	"form/internal/database"
	"form/internal/integrations"
	"form/internal/models"
	"form/internal/repository"
	"form/migrations"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestExperimentLife(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = database.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{JWTSecret: rand.Text() + rand.Text(), JWTTTL: time.Hour}
	r := gin.New()
	registerRoutes(r, cfg, pool, nil, integrations.New(pool))
	users := repository.NewUserRepository(pool)
	newUser := func() (models.User, string) {
		u := models.User{Name: "admin", Email: rand.Text() + "@test.invalid"}
		if e := users.CreateWithCompany(ctx, &u, "Experiment test"); e != nil {
			t.Fatal(e)
		}
		token, _, e := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL).Issue(u.ID)
		if e != nil {
			t.Fatal(e)
		}
		return u, token
	}
	owner, token := newUser()
	defer pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", owner.CompanyID)
	other, _ := newUser()
	defer pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", other.CompanyID)
	call := func(tok, method, path, body string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: expected %d got %d %s", method, path, status, w.Code, w.Body)
		}
		out := map[string]any{}
		if w.Body.Len() > 0 {
			if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	form := `{"title":"Experiment","fields":[{"id":"q","type":"short_text","label":"Question"},{"id":"mapped","type":"short_text","label":"Mapped question"}]}`
	id := call(token, "POST", "/forms", form, 201)["id"].(string)
	base := "/forms/" + id
	call(token, "POST", base+"/publish", "", 200)
	// Outside a test, and with garbage in its place, a visit is still counted.
	visits := func(sid, extra string) {
		t.Helper()
		call("", "POST", "/public/forms/"+id+"/events", fmt.Sprintf(`{"session_id":"10000000-0000-4000-8000-%s","kind":"view"%s}`, sid, extra), 204)
	}
	visits("000000000001", "")
	visits("000000000002", `,"experiment":"not-a-uuid","variant":"b"`)
	if got := call(token, "GET", base+"/analytics", "", 200)["views"]; got != float64(2) {
		t.Fatalf("views = %v", got)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO form_integrations(form_id,kind,enabled,config) VALUES($1,'pipedrive',true,'{"mappings":[{"field_id":"mapped","target":"person.name"}]}')`, id); err != nil {
		t.Fatal(err)
	}
	exp := call(token, "POST", base+"/experiment", "", 201)
	eid := exp["id"].(string)
	draft := exp["draft_form_id"].(string)
	call(token, "PUT", "/forms/"+draft, `{"title":"Experiment","description":"B copy","fields":[{"id":"q","type":"short_text","label":"Question B"}]}`, 200)
	prepared := call(token, "GET", base+"/experiment", "", 200)["current"].(map[string]any)
	if got := prepared["missing_fields"].([]any); len(got) != 1 || got[0] != "Mapped question" {
		t.Fatalf("missing_fields: %v", prepared["missing_fields"])
	}
	call(otherToken(other, users, cfg, t), "GET", base+"/experiment", "", 404)
	call(token, "POST", base+"/experiment/start", `{"split":95}`, 422)
	// Publishing A again while B is being edited must not block the test.
	call(token, "PUT", base, `{"title":"Experiment","description":"A2","fields":[{"id":"q","type":"short_text","label":"Question"},{"id":"mapped","type":"short_text","label":"Mapped question"}]}`, 200)
	call(token, "POST", base+"/publish", "", 200)
	running := call(token, "POST", base+"/experiment/start", `{"split":50}`, 200)
	if running["a_version"] != float64(2) || running["b_version"] != float64(3) {
		t.Fatalf("versions = %v", running)
	}
	bv := int(running["b_version"].(float64))
	public := call("", "GET", fmt.Sprintf("/public/forms/%s?ab=%s.b", id, eid), "", 200)
	if public["experiment"].(map[string]any)["variant"] != "b" || public["description"] != "B copy" {
		t.Fatalf("sticky B selection: %v", public)
	}
	call("", "POST", "/public/forms/"+id+"/responses", fmt.Sprintf(`{"answers":{"q":"A"},"version":2,"experiment":%q}`, eid), 201)
	call("", "POST", "/public/forms/"+id+"/responses", `{"answers":{"q":"B"},"version":3}`, 409)
	call("", "POST", "/public/forms/"+id+"/responses", fmt.Sprintf(`{"answers":{"q":"B"},"version":%d,"experiment":%q}`, bv, eid), 201)
	for i, v := range []string{"a", "b"} {
		call("", "POST", "/public/forms/"+id+"/events", fmt.Sprintf(`{"session_id":"00000000-0000-4000-8000-%012d","kind":"view","experiment":%q,"variant":%q}`, i+1, eid, v), 204)
	}
	current := call(token, "GET", base+"/experiment", "", 200)["current"].(map[string]any)
	results := current["results"].(map[string]any)
	if results["a"].(map[string]any)["submits"].(float64) != 1 || results["b"].(map[string]any)["submits"].(float64) != 1 {
		t.Fatalf("results: %v", results)
	}
	call(token, "PUT", base, `{"title":"Experiment","description":"parent edit","fields":[{"id":"q","type":"short_text","label":"Question"}]}`, 200)
	call(token, "POST", base+"/publish", "", 409)
	call(token, "POST", base+"/experiment/finish", `{"winner":"b"}`, 200)
	call(token, "GET", "/forms/"+draft, "", 404)
	call(token, "PUT", base, `{"title":"Experiment","description":"next","fields":[{"id":"q","type":"short_text","label":"Question B"}]}`, 200)
	published := call(token, "POST", base+"/publish", "", 200)
	if published["published_version"].(float64) != float64(bv+1) {
		t.Fatalf("version after experiment = %v, want %d", published["published_version"], bv+1)
	}
	second := call(token, "POST", base+"/experiment", "", 201)
	hidden := second["draft_form_id"].(string)
	listed := call(token, "GET", "/forms", "", 200)["data"].([]any)
	for _, row := range listed {
		if row.(map[string]any)["id"] == hidden {
			t.Fatal("hidden form listed")
		}
	}
	call(token, "DELETE", base+"/experiment", "", 204)
	call(token, "GET", base+"/experiment", "", 200)
}

func otherToken(u models.User, users *repository.UserRepository, cfg *config.Config, t *testing.T) string {
	t.Helper()
	tok, _, err := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL).Issue(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
