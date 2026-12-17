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
	"form/internal/integrations"
	"form/internal/models"
	"form/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Uses a migrated test database. Each fixture owns a separate company.
func TestTeam(t *testing.T) {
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
	cfg := &config.Config{JWTSecret: rand.Text(), JWTTTL: time.Hour}
	r := gin.New()
	svc := integrations.New(pool)
	registerRoutes(r, cfg, pool, nil, svc)
	users := repository.NewUserRepository(pool)
	admin := func() (models.User, string) {
		u := models.User{Name: "admin", Email: rand.Text() + "@test.invalid"}
		if err := users.CreateWithCompany(ctx, &u, "Company"); err != nil {
			t.Fatal(err)
		}
		token, _, err := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL).Issue(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return u, token
	}
	a, first := admin()
	defer pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", a.CompanyID)
	b, other := admin()
	defer pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", b.CompanyID)
	call := func(token, method, path, body string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: expected %d got %d %s", method, path, status, w.Code, w.Body)
		}
		var out map[string]any
		if w.Body.Len() > 0 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	call("", "POST", "/users", "{}", 403)
	invite := func() map[string]any { return call(first, "POST", "/team/invites", `{"role":"member"}`, 201) }
	revoked := invite()
	call(first, "DELETE", "/team/invites/"+revoked["id"].(string), "", 204)
	call("", "POST", "/invites/preview", fmt.Sprintf(`{"token":%q}`, revoked["token"]), 404)
	expired := invite()
	if _, err := pool.Exec(ctx, "UPDATE invites SET expires_at=now() WHERE id=$1", expired["id"]); err != nil {
		t.Fatal(err)
	}
	call("", "POST", "/invites/preview", fmt.Sprintf(`{"token":%q}`, expired["token"]), 404)
	i := invite()
	call(other, "DELETE", "/team/invites/"+i["id"].(string), "", 204)
	accept := func(email string, status int) map[string]any {
		return call("", "POST", "/invites/accept", fmt.Sprintf(`{"token":%q,"name":"M","email":%q,"password":"testpass","role":"admin","company_id":%q}`, i["token"], email, b.CompanyID), status)
	}
	accept(a.Email, 409)
	member := accept(rand.Text()+"@test.invalid", 200)["access_token"].(string)
	accept(rand.Text()+"@test.invalid", 404)
	me := call(member, "GET", "/auth/me", "", 200)
	if me["role"] != "member" || me["company_id"] != a.CompanyID {
		t.Fatal("incorrect membership")
	}
	call(member, "POST", "/team/invites", "{}", 403)
	call(member, "PUT", "/me/integrations/pipedrive", "{}", 403)
	call(first, "DELETE", "/users/"+a.ID, "", 404)
	form := `{"title":"Shared","fields":[{"id":"a","type":"short_text","label":"Name"}]}`
	id := call(member, "POST", "/forms", form, 201)["id"].(string)
	path := "/forms/" + id
	call(first, "PUT", path, form, 200)
	call(member, "POST", path+"/publish", "", 200)
	call(member, "DELETE", path, "", 403)
	call(member, "GET", path+"/integrations", "", 403)
	call(other, "PUT", path, form, 404)
	call(other, "DELETE", path, "", 404)
	if err := svc.SavePipedriveConnection(ctx, a.CompanyID, "test-token", "", ""); err != nil {
		t.Fatal(err)
	}
	if svc.FormOwnerPipedriveToken(ctx, id) != "test-token" {
		t.Fatal("missing company token")
	}
	response := call("", "POST", "/public"+path+"/responses", `{"answers":{"a":"test"}}`, 201)
	detail := path + "/responses/" + response["id"].(string)
	call(member, "GET", detail, "", 200)
	call(member, "DELETE", detail, "", 403)
	for _, p := range []string{path, detail, path + "/responses", path + "/analytics", path + "/versions", path + "/integrations"} {
		call(other, "GET", p, "", 404)
	}
	upload := &models.Upload{ObjectKey: rand.Text(), ContentType: "image/png", Size: 42}
	creator := me["id"].(string)
	upload.OwnerID = &creator
	uploads := repository.NewUploadRepository(pool)
	if err := uploads.Create(ctx, upload); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, "DELETE FROM uploads WHERE id=$1", upload.ID)
	remove := "/team/members/" + me["id"].(string)
	call(other, "DELETE", remove, "", 404)
	call(first, "DELETE", remove, "", 204)
	call(member, "GET", "/forms", "", 401)
	if image, err := uploads.Get(ctx, upload.ID); err != nil || image.OwnerID != nil {
		t.Fatalf("image after removal: %v, %v", image, err)
	}
	call(first, "GET", detail, "", 200)
	if svc.FormOwnerPipedriveToken(ctx, id) != "test-token" {
		t.Fatal("lost company token")
	}
}
