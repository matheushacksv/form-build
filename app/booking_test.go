package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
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

// Meeting booking through the HTTP API, with a fake Pipedrive. Uses a migrated test database.
func TestBookingAPI(t *testing.T) {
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

	pd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := any(nil)
		switch {
		case r.URL.Path == "/api/v1/users":
			data = []map[string]any{{"id": 10, "name": "Ana", "email": "ana@x.com", "active_flag": true}}
		case r.URL.Path == "/api/v1/dealFields":
			data = []map[string]any{{"key": "label", "name": "Etiqueta", "field_type": "enum", "options": []map[string]any{{"id": 5, "label": "Quente"}}}}
		case r.URL.Path == "/api/v1/activities":
			data = []any{}
		case r.Method == "POST" && r.URL.Path == "/api/v2/activities":
			data = map[string]any{"id": 1}
		default:
			data = map[string]any{"id": 900, "label_ids": []int{}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": data})
	}))
	defer pd.Close()

	cfg := &config.Config{JWTSecret: rand.Text() + rand.Text(), JWTTTL: time.Hour}
	r := gin.New()
	svc := integrations.New(pool)
	svc.PipedriveBase, svc.Client = pd.URL, http.DefaultClient
	registerRoutes(r, cfg, pool, nil, svc)
	users := repository.NewUserRepository(pool)
	newCompany := func(role string) (models.User, string) {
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
	a, admin := newCompany("admin")
	b, other := newCompany("admin")
	for _, c := range []string{a.CompanyID, b.CompanyID} {
		defer func() {
			pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", c) //nolint:errcheck
		}()
	}
	call := func(token, method, path, body string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: expected %d got %d %s", method, path, status, w.Code, w.Body)
		}
		var out map[string]any
		if w.Body.Len() > 0 {
			_ = json.Unmarshal(w.Body.Bytes(), &out)
		}
		return out
	}
	details := func(out map[string]any) string {
		var list []string
		for _, d := range out["details"].([]any) {
			list = append(list, d.(string))
		}
		return strings.Join(list, " | ")
	}

	// Only admins, and always inside the company.
	call("", "GET", "/booking/sellers", "", 401)
	if err := svc.SavePipedriveConnection(ctx, a.CompanyID, "tok", "", ""); err != nil {
		t.Fatal(err)
	}
	always := `{"0":[["00:00","23:30"]],"1":[["00:00","23:30"]],"2":[["00:00","23:30"]],"3":[["00:00","23:30"]],"4":[["00:00","23:30"]],"5":[["00:00","23:30"]],"6":[["00:00","23:30"]]}`
	seller := func(name string, pdUser int, hours string) string {
		return fmt.Sprintf(`{"name":%q,"email":"v@x.com","pipedrive_user_id":%d,"hours":%s}`, name, pdUser, hours)
	}
	listed := call(admin, "GET", "/booking/sellers", "", 200)
	if len(listed["sellers"].([]any)) != 0 || listed["google"] != false {
		t.Fatalf("sellers = %v", listed)
	}
	bad := call(admin, "POST", "/booking/sellers", `{"name":"","email":"no","pipedrive_user_id":0,"hours":{"1":[["09:00","08:00"],["25:00","26:00"]],"2":[["09:00","12:00"],["11:00","13:00"]],"9":[]}}`, 422)
	for _, want := range []string{"seller.name: must have 1 to 120 characters", "seller.email: must be a valid email", "seller.pipedrive_user_id: must be a positive id",
		"seller.hours[1]: period 1: start must be before end", "seller.hours[1]: period 2: times must be HH:MM", "seller.hours[2]: periods overlap", "seller.hours: hours[9]: weekday must be 0 (Sunday) to 6 (Saturday)"} {
		if !strings.Contains(details(bad), want) {
			t.Fatalf("details lack %q: %s", want, details(bad))
		}
	}
	one := call(admin, "POST", "/booking/sellers", seller("Ana", 10, always), 201)["id"].(string)
	call(admin, "POST", "/booking/sellers", seller("Outra Ana", 10, always), 409)
	call(other, "PUT", "/booking/sellers/"+one, seller("Roubada", 10, always), 404)
	call(other, "DELETE", "/booking/sellers/"+one, "", 404)
	if got := call(other, "GET", "/booking/sellers", "", 200); len(got["sellers"].([]any)) != 0 {
		t.Fatal("sellers leaked to another company")
	}
	if got := call(admin, "PUT", "/booking/sellers/"+one, seller("Ana Souza", 10, always), 200); got["name"] != "Ana Souza" || got["active"] != true {
		t.Fatalf("seller = %v", got)
	}
	if got := call(admin, "GET", "/booking/pipedrive-users", "", 200)["data"].([]any); len(got) != 1 || got[0].(map[string]any)["name"] != "Ana" {
		t.Fatalf("users = %v", got)
	}
	call(other, "GET", "/booking/pipedrive-users", "", 409)
	if got := call(admin, "GET", "/booking/deal-labels", "", 200)["data"].([]any); len(got) != 1 || got[0].(map[string]any)["name"] != "Quente" || got[0].(map[string]any)["id"] != float64(5) {
		t.Fatalf("labels = %v", got)
	}

	// A form with a calendar on its ending, and a Pipedrive integration.
	form := `{"title":"Contato","fields":[{"id":"nome","type":"short_text","label":"Nome"},{"id":"email","type":"email","label":"E-mail"}],"ending":{"booking":{}}}`
	formID := call(admin, "POST", "/forms", form, 201)["id"].(string)
	path := "/forms/" + formID
	call(admin, "POST", path+"/publish", "", 200)
	cfg1 := fmt.Sprintf(`{"seller_ids":[%q],"minutes":30,"days":3,"notice_hours":0,"subject":"Reunião {nome}","stage_id":0}`, one)
	got := call(admin, "GET", path+"/booking", "", 200)
	if got["config"] != nil || fmt.Sprint(got["problems"]) != "[no_pipedrive_integration no_active_seller google_off]" {
		t.Fatalf("empty setup = %v", got)
	}
	for body, want := range map[string]string{
		`{"seller_ids":[],"minutes":5,"days":0,"notice_hours":200,"subject":" ","stage_id":-1,"label_ids":[0]}`:        "booking.seller_ids: choose 1 to 50 sellers | booking.minutes: must be between 10 and 240 | booking.days: must be between 1 and 30 | booking.notice_hours: must be between 0 and 168 | booking.subject: must have 1 to 200 characters | booking.stage_id: must be 0 or more | booking.label_ids: must be positive ids",
		`{"seller_ids":["0197f3a0-0000-7000-8000-000000000001"],"minutes":30,"days":1,"notice_hours":0,"subject":"x"}`: "booking.seller_ids: every seller must exist in this company, once",
	} {
		if got := details(call(admin, "PUT", path+"/booking", body, 422)); got != want {
			t.Fatalf("details\n got %s\nwant %s", got, want)
		}
	}
	call(other, "PUT", path+"/booking", cfg1, 404)
	call(admin, "PUT", path+"/booking", cfg1, 200)
	call(admin, "POST", path+"/integrations", `{"kind":"pipedrive","config":{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.email"}]}}`, 200)
	got = call(admin, "GET", path+"/booking", "", 200)
	if got["config"].(map[string]any)["minutes"] != float64(30) || fmt.Sprint(got["problems"]) != "[google_off]" {
		t.Fatalf("setup = %v", got)
	}
	copyID := call(admin, "POST", path+"/duplicate", "", 201)["id"].(string)
	if got := call(admin, "GET", "/forms/"+copyID+"/booking", "", 200); got["config"] == nil {
		t.Fatal("duplicate did not copy the booking setup")
	}

	// A submission gets a token; the lead books; reloading shows the meeting.
	submit := func() map[string]any {
		return call("", "POST", "/public/forms/"+formID+"/responses", `{"answers":{"nome":"Maria","email":"maria@x.com"}}`, 201)
	}
	sub := submit()
	token, _ := sub["booking_token"].(string)
	if token == "" {
		t.Fatalf("no booking_token: %v", sub)
	}
	call("", "POST", "/public/bookings/slots", `{"token":"forged"}`, 403)
	slots := call("", "POST", "/public/bookings/slots", fmt.Sprintf(`{"token":%q}`, token), 200)
	list := slots["slots"].([]any)
	if slots["minutes"] != float64(30) || len(list) == 0 {
		t.Fatalf("slots = %v", slots)
	}
	// The delivery worker creates the deal and saves its ids for the meeting.
	for {
		if done, err := svc.ProcessOne(ctx); err != nil || !done {
			if err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	var deal, person *int64
	if err := pool.QueryRow(ctx, `SELECT pipedrive_deal_id, pipedrive_person_id FROM integration_deliveries WHERE response_id=$1`, sub["id"]).Scan(&deal, &person); err != nil || deal == nil || person == nil {
		t.Fatalf("deal and person ids not saved: %v %v %v", deal, person, err)
	}
	body := fmt.Sprintf(`{"token":%q,"start":%q}`, token, list[0])
	done := call("", "POST", "/public/bookings", body, 200)
	if done["seller"] != "Ana Souza" || done["start_at"] == nil || done["end_at"] == nil {
		t.Fatalf("booked = %v", done)
	}
	again := call("", "POST", "/public/bookings", body, 409)
	if again["error"] != "already booked" || again["booking"].(map[string]any)["seller"] != "Ana Souza" {
		t.Fatalf("again = %v", again)
	}
	call("", "POST", "/public/bookings", fmt.Sprintf(`{"token":%q,"start":"nope"}`, token), 400)
	other2 := submit()
	call("", "POST", "/public/bookings", fmt.Sprintf(`{"token":%q,"start":%q}`, other2["booking_token"], list[0]), 409)

	resp := call(admin, "GET", path+"/responses/"+sub["id"].(string), "", 200)
	bk, _ := resp["booking"].(map[string]any)
	if bk["seller"] != "Ana Souza" || bk["status"] != "success" {
		t.Fatalf("response booking = %v", resp["booking"])
	}
	call(other, "GET", path+"/responses/"+sub["id"].(string), "", 404)

	// Sellers with meetings are deactivated, not deleted.
	if got := call(admin, "DELETE", "/booking/sellers/"+one, "", 200); got["deactivated"] != true {
		t.Fatalf("delete = %v", got)
	}
	if got := call(admin, "GET", path+"/booking", "", 200); fmt.Sprint(got["problems"]) != "[no_active_seller google_off]" {
		t.Fatalf("problems = %v", got["problems"])
	}
	if submit()["booking_token"] != nil {
		t.Fatal("a token was issued with no active seller")
	}
	free := call(admin, "POST", "/booking/sellers", seller("Livre", 11, "{}"), 201)["id"].(string)
	call(admin, "DELETE", "/booking/sellers/"+free, "", 204)
}
