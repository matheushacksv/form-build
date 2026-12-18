package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"form/internal/database"
	"form/internal/integrations"
	"form/internal/models"
	"form/internal/repository"
	"form/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

// fakePipedrive records every request and answers like the parts of Pipedrive we use.
type fakePipedrive struct {
	*httptest.Server
	mu             sync.Mutex
	reqs           []recorded
	open           map[string][]map[string]any // user id -> open activities
	listFail       map[string]bool
	activityStatus int // 0 = 200
	patchStatus    int // 0 = 200
	dealLabels     []any
}

type recorded struct {
	Method, Path string
	Body         map[string]any
}

func newFakePipedrive(t *testing.T) *fakePipedrive {
	t.Helper()
	f := &fakePipedrive{open: map[string][]map[string]any{}, listFail: map[string]bool{}, dealLabels: []any{float64(5)}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.reqs = append(f.reqs, recorded{r.Method, r.URL.Path, body})
		reply := func(status int, data any) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": status < 300, "data": data})
		}
		if r.Header.Get("x-api-token") != "company-token" {
			reply(401, nil)
			return
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/activities":
			user := r.URL.Query().Get("user_id")
			if f.listFail[user] {
				reply(500, nil)
				return
			}
			reply(200, f.open[user])
		case r.Method == "POST" && r.URL.Path == "/api/v2/activities":
			if f.activityStatus != 0 {
				reply(f.activityStatus, nil)
				return
			}
			reply(200, map[string]any{"id": 555})
		case r.Method == "GET" && r.URL.Path == "/api/v2/deals/900":
			reply(200, map[string]any{"id": 900, "label_ids": f.dealLabels})
		case r.Method == "PATCH" && r.URL.Path == "/api/v2/deals/900":
			if f.patchStatus != 0 {
				reply(f.patchStatus, nil)
				return
			}
			reply(200, map[string]any{"id": 900})
		default:
			reply(404, nil)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakePipedrive) count(method, path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, r := range f.reqs {
		if r.Method == method && r.Path == path {
			n++
		}
	}
	return n
}

func (f *fakePipedrive) last(method, path string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.reqs) - 1; i >= 0; i-- {
		if f.reqs[i].Method == method && f.reqs[i].Path == path {
			return f.reqs[i].Body
		}
	}
	return nil
}

type env struct {
	t         *testing.T
	pool      *pgxpool.Pool
	svc       *Service
	pd        *fakePipedrive
	gg        *fakeGoogle
	company   string
	formID    string
	versionID string
	form      *models.Form
	sellers   []models.BookingSeller
	n         int
}

var monday = at("2026-12-21", "08:00")

// newEnv builds a company with a published form, a Pipedrive connection and integration,
// and two sellers open Monday to Friday 09:00-12:00. DB-backed: skipped without DATABASE_URL.
func newEnv(t *testing.T, sellers int) *env {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, pd: newFakePipedrive(t)}

	user := &models.User{Name: "t", Email: fmt.Sprintf("booking-%d@test.invalid", time.Now().UnixNano())}
	if err := repository.NewUserRepository(pool).CreateWithCompany(ctx, user, "booking test"); err != nil {
		t.Fatal(err)
	}
	e.company = user.CompanyID
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), "DELETE FROM companies WHERE id=$1", e.company); err != nil {
			t.Errorf("deleting a company with bookings: %v", err)
		}
	})

	forms := repository.NewFormRepository(pool)
	owner := user.ID
	e.form = &models.Form{OwnerID: &owner, CompanyID: e.company, Title: "Formulário <Teste> & Cia",
		Fields: []models.Field{
			{ID: "nome", Type: models.FieldShortText, Label: "Nome"},
			{ID: "email", Type: models.FieldEmail, Label: "E-mail"},
			{ID: "telefone", Type: models.FieldShortText, Label: "Telefone"},
			{ID: "porte", Type: models.FieldSingleChoice, Label: "Porte", Options: []models.Option{{Value: "g", Label: "Grande"}, {Value: "p", Label: "Pequena"}}},
		},
		Ending:  models.Ending{Booking: &models.EndingBooking{}},
		Endings: []models.EndingVariant{}}
	if err := forms.Create(ctx, e.form); err != nil {
		t.Fatal(err)
	}
	if _, err := forms.Publish(ctx, e.form.ID, e.company); err != nil {
		t.Fatal(err)
	}
	e.formID = e.form.ID
	live, err := forms.GetLiveVersion(ctx, e.formID, 0)
	if err != nil {
		t.Fatal(err)
	}
	e.versionID = live.ID

	e.exec(`INSERT INTO company_integrations(company_id,kind,config) VALUES($1,'pipedrive','{"api_token":"company-token"}')`, e.company)
	e.exec(`INSERT INTO form_integrations(form_id,kind,enabled,config) VALUES($1,'pipedrive',true,$2)`, e.formID,
		`{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.email"},{"field_id":"telefone","target":"person.phone"}]}`)

	pdSvc := &integrations.Service{Pool: pool, Client: http.DefaultClient, PipedriveBase: e.pd.URL}
	e.svc = New(pool, nil, pdSvc, NewSigner("0123456789abcdef0123456789abcdef"))
	e.svc.Now = func() time.Time { return monday }
	e.svc.DealWait, e.svc.DealPoll = 150*time.Millisecond, 10*time.Millisecond

	hours := Hours{}
	for _, d := range []string{"1", "2", "3", "4", "5"} {
		hours[d] = [][2]string{{"09:00", "12:00"}}
	}
	var ids []string
	for i := range sellers {
		x := &models.BookingSeller{Name: fmt.Sprintf("Vendedor %d", i+1), Email: fmt.Sprintf("v%d@x.com", i+1), PipedriveUserID: int64(10 + i), Hours: hours, Active: true}
		if err := e.svc.CreateSeller(ctx, e.company, x); err != nil {
			t.Fatal(err)
		}
		e.sellers = append(e.sellers, *x)
		ids = append(ids, x.ID)
	}
	cfg := &models.BookingConfig{SellerIDs: ids, Minutes: 30, Days: 2, NoticeHours: 1, Subject: "Reunião: {nome} ({porte})", StageID: 77, LabelIDs: []int64{7, 5}}
	if err := e.svc.SaveConfig(ctx, e.formID, cfg); err != nil {
		t.Fatal(err)
	}
	return e
}

// withGoogle turns Google on for the company (or for another one when other is true).
func (e *env) withGoogle(other bool) {
	f, key := newFakeGoogle(e.t)
	e.gg = f
	allowed := e.company
	if other {
		allowed = "00000000-0000-0000-0000-000000000000"
	}
	e.svc.Google = f.client(e.t, key, allowed)
}

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

type delivery struct {
	status string
	deal   *int64
}

// response stores a submission and its Pipedrive delivery.
func (e *env) response(d delivery) string {
	e.t.Helper()
	e.n++
	resp := &models.Response{FormID: e.formID, VersionID: e.versionID, Answers: map[string]any{
		"nome": fmt.Sprintf("Maria %d", e.n), "email": "maria@x.com", "telefone": "11 9999-0000 <x>", "porte": "g"}}
	if err := repository.NewResponseRepository(e.pool).Create(context.Background(), resp); err != nil {
		e.t.Fatal(err)
	}
	if d.status == "" {
		d.status = "success"
		deal := int64(900)
		d.deal = &deal
	}
	var person *int64
	if d.deal != nil {
		p := int64(800)
		person = &p
	}
	e.exec(`INSERT INTO integration_deliveries(integration_id,response_id,status,pipedrive_deal_id,pipedrive_person_id)
		SELECT id,$1,$2,$3,$4 FROM form_integrations WHERE form_id=$5 AND kind='pipedrive'`, resp.ID, d.status, d.deal, person, e.formID)
	return resp.ID
}

func (e *env) token(responseID string) string { return e.svc.Signer.Issue(responseID, monday) }

func (e *env) book(responseID, day, hhmm string) (*Confirmation, error) {
	return e.svc.Book(context.Background(), e.token(responseID), at(day, hhmm))
}

func (e *env) row(responseID string) (status string, attempts int, activity *int64, lastErr *string, meet string) {
	e.t.Helper()
	err := e.pool.QueryRow(context.Background(), `SELECT status,attempts,pipedrive_activity_id,last_error,meet_url FROM bookings WHERE response_id=$1`, responseID).Scan(&status, &attempts, &activity, &lastErr, &meet)
	if err != nil {
		e.t.Fatalf("booking row: %v", err)
	}
	return
}

func (e *env) bookings() int {
	var n int
	_ = e.pool.QueryRow(context.Background(), `SELECT count(*) FROM bookings b JOIN booking_sellers s ON s.id=b.seller_id WHERE s.company_id=$1`, e.company).Scan(&n)
	return n
}

func (e *env) slots(responseID string) []string {
	e.t.Helper()
	_, list, err := e.svc.Slots(context.Background(), e.token(responseID))
	if err != nil {
		e.t.Fatal(err)
	}
	out := []string{}
	for _, s := range list {
		out = append(out, s.In(Location).Format("02 15:04"))
	}
	return out
}

func TestBookCreatesTheMeetingInPipedrive(t *testing.T) {
	e := newEnv(t, 1)
	e.withGoogle(false)
	id := e.response(delivery{})

	got, err := e.book(id, "2026-12-21", "10:00")
	if err != nil {
		t.Fatal(err)
	}
	if got.Seller != "Vendedor 1" || got.MeetURL != "https://meet.google.com/abc-defg-hij" || !got.EndAt.Equal(got.StartAt.Add(30*time.Minute)) {
		t.Fatalf("confirmation = %+v", got)
	}
	a := e.pd.last("POST", "/api/v2/activities")
	if a["subject"] != "Reunião: Maria 1 (Grande)" || a["type"] != "meeting" || a["owner_id"] != float64(10) || a["deal_id"] != float64(900) {
		t.Fatalf("activity = %v", a)
	}
	// 10:00 in São Paulo is 13:00 UTC.
	if a["due_date"] != "2026-12-21" || a["due_time"] != "13:00" || a["duration"] != "00:30" || a["busy"] != true {
		t.Fatalf("activity time = %v", a)
	}
	attendee := a["attendees"].([]any)[0].(map[string]any)
	if attendee["email"] != "maria@x.com" || attendee["name"] != "Maria 1" || attendee["person_id"] != float64(800) {
		t.Fatalf("attendee = %v", attendee)
	}
	if a["location"].(map[string]any)["value"] != got.MeetURL {
		t.Fatalf("location = %v", a["location"])
	}
	note := a["note"].(string)
	for _, want := range []string{"Formulário &lt;Teste&gt; &amp; Cia", "Telefone: 11 9999-0000 &lt;x&gt;", "Reunião: https://meet.google.com/abc-defg-hij"} {
		if !strings.Contains(note, want) {
			t.Fatalf("note %q lacks %q", note, want)
		}
	}
	// Labels are merged with the ones the deal has, never replaced.
	patch := e.pd.last("PATCH", "/api/v2/deals/900")
	labels, _ := json.Marshal(patch["label_ids"])
	if string(labels) != "[5,7]" || patch["stage_id"] != float64(77) || patch["owner_id"] != float64(10) {
		t.Fatalf("patch = %v", patch)
	}
	if status, attempts, activity, lastErr, meet := e.row(id); status != "success" || attempts != 1 || activity == nil || *activity != 555 || lastErr != nil || meet == "" {
		t.Fatalf("row = %s %d %v %v %q", status, attempts, activity, lastErr, meet)
	}
	if e.gg.rooms != 1 {
		t.Fatalf("rooms = %d", e.gg.rooms)
	}
}

func TestBookWithoutGoogleHasNoMeetLink(t *testing.T) {
	for name, withGoogle := range map[string]func(*env){"off": func(*env) {}, "company not allowed": func(e *env) { e.withGoogle(true) }} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, 1)
			withGoogle(e)
			got, err := e.book(e.response(delivery{}), "2026-12-21", "10:00")
			if err != nil || got.MeetURL != "" {
				t.Fatalf("%+v %v", got, err)
			}
			if _, has := e.pd.last("POST", "/api/v2/activities")["location"]; has {
				t.Fatal("location without a Meet link")
			}
			if e.gg != nil && (e.gg.tokens != 0 || e.gg.rooms != 0) {
				t.Fatalf("Google was used: tokens=%d rooms=%d", e.gg.tokens, e.gg.rooms)
			}
		})
	}
}

func TestBookOnlyOnceAndSlotsAfterwards(t *testing.T) {
	e := newEnv(t, 1)
	id := e.response(delivery{})
	first, err := e.book(id, "2026-12-21", "10:00")
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []func() error{
		func() error { _, err := e.book(id, "2026-12-21", "11:00"); return err },
		func() error { _, _, err := e.svc.Slots(context.Background(), e.token(id)); return err },
	} {
		var booked AlreadyBooked
		if err := call(); !errors.As(err, &booked) || !booked.Booking.StartAt.Equal(first.StartAt) || booked.Booking.Seller != "Vendedor 1" {
			t.Fatalf("err = %v", err)
		}
	}
	if n := e.pd.count("POST", "/api/v2/activities"); n != 1 {
		t.Fatalf("activities = %d", n)
	}
}

func TestBookRejectsBadTokensAndTimes(t *testing.T) {
	e := newEnv(t, 1)
	id := e.response(delivery{})
	ctx := context.Background()
	if _, err := e.svc.Book(ctx, "garbage", at("2026-12-21", "10:00")); !errors.Is(err, ErrInvalidToken) {
		t.Fatal(err)
	}
	old := e.svc.Signer.Issue(id, monday.Add(-TokenTTL-time.Minute))
	if _, err := e.svc.Book(ctx, old, at("2026-12-21", "10:00")); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired: %v", err)
	}
	// A genuine token of a response that does not exist.
	ghost := e.svc.Signer.Issue("0197f3a0-0000-7000-8000-000000000001", monday)
	if _, err := e.svc.Book(ctx, ghost, at("2026-12-21", "10:00")); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("ghost: %v", err)
	}
	for _, hhmm := range []string{"10:07", "08:30", "12:00", "03:00"} {
		if _, err := e.book(id, "2026-12-21", hhmm); !errors.Is(err, ErrSlotTaken) {
			t.Fatalf("%s: %v", hhmm, err)
		}
	}
	if _, err := e.book(id, "2026-12-26", "10:00"); !errors.Is(err, ErrSlotTaken) { // Saturday
		t.Fatalf("saturday: %v", err)
	}
	if e.bookings() != 0 {
		t.Fatal("a booking was stored")
	}
}

func TestBookSpreadsLoadAndFillsUp(t *testing.T) {
	e := newEnv(t, 2)
	a, err := e.book(e.response(delivery{}), "2026-12-21", "10:00")
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.book(e.response(delivery{}), "2026-12-21", "10:00")
	if err != nil {
		t.Fatal(err)
	}
	if a.Seller == b.Seller {
		t.Fatalf("both went to %s", a.Seller)
	}
	if _, err := e.book(e.response(delivery{}), "2026-12-21", "10:00"); !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("third: %v", err)
	}
	// Fewest meetings first: the seller with one meeting takes the next one only after the idle one.
	c, err := e.book(e.response(delivery{}), "2026-12-21", "11:00")
	if err != nil {
		t.Fatal(err)
	}
	d, err := e.book(e.response(delivery{}), "2026-12-21", "11:00")
	if err != nil {
		t.Fatal(err)
	}
	if c.Seller != a.Seller || d.Seller != b.Seller {
		t.Fatalf("order: %s %s", c.Seller, d.Seller)
	}
}

func TestSlotsUnionOfBusySources(t *testing.T) {
	e := newEnv(t, 1)
	e.withGoogle(false)
	e.gg.busy = `{"busy":[{"start":"2026-12-21T14:00:00Z","end":"2026-12-21T14:30:00Z"}]}` // 11:00 SP
	e.pd.open["10"] = []map[string]any{
		{"due_date": "2026-12-21", "due_time": "13:00", "duration": "00:30", "busy_flag": true},  // 10:00 SP
		{"due_date": "2026-12-21", "due_time": "", "duration": "", "busy_flag": true},            // cadence, no time
		{"due_date": "2026-12-21", "due_time": "15:00", "duration": "01:00", "busy_flag": false}, // marked free
	}
	other := e.response(delivery{})
	e.exec(`INSERT INTO bookings(response_id,seller_id,start_at,end_at) VALUES($1,$2,$3,$4)`, other, e.sellers[0].ID, at("2026-12-21", "09:00"), at("2026-12-21", "09:30"))

	got := e.slots(e.response(delivery{}))
	want := []string{"21 09:30", "21 10:30", "21 11:30", "22 09:00", "22 09:30", "22 10:00", "22 10:30", "22 11:00", "22 11:30"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("slots\n got %v\nwant %v", got, want)
	}
}

func TestSlotsCacheAppliesToListingOnly(t *testing.T) {
	e := newEnv(t, 1)
	id := e.response(delivery{})
	e.slots(id)
	e.slots(id)
	if n := e.pd.count("GET", "/api/v1/activities"); n != 1 {
		t.Fatalf("listing read Pipedrive %d times, want 1 (cached)", n)
	}
	if _, err := e.book(id, "2026-12-21", "10:00"); err != nil {
		t.Fatal(err)
	}
	if n := e.pd.count("GET", "/api/v1/activities"); n != 2 {
		t.Fatalf("booking must re-read: %d reads", n)
	}
}

func TestSlotsSkipSellerThatFails(t *testing.T) {
	e := newEnv(t, 2)
	e.pd.listFail["10"] = true
	if got := e.slots(e.response(delivery{})); len(got) != 12 {
		t.Fatalf("slots = %v", got)
	}
	e.pd.listFail["11"] = true
	e.svc.Now = func() time.Time { return monday.Add(2 * time.Minute) } // past the 60 s cache
	if got := e.slots(e.response(delivery{})); len(got) != 0 {
		t.Fatalf("slots = %v", got)
	}
}

func TestBookUndoneOnPermanentPipedriveError(t *testing.T) {
	e := newEnv(t, 1)
	e.pd.activityStatus = 400
	id := e.response(delivery{})
	if _, err := e.book(id, "2026-12-21", "10:00"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if e.bookings() != 0 {
		t.Fatal("the booking was not undone")
	}
	// The time is back on the grid and the lead can try again.
	e.pd.activityStatus = 0
	if _, err := e.book(id, "2026-12-21", "10:00"); err != nil {
		t.Fatal(err)
	}
}

func TestBookUndoneWhenTheDealFailed(t *testing.T) {
	e := newEnv(t, 1)
	id := e.response(delivery{status: "failed"})
	if _, err := e.book(id, "2026-12-21", "10:00"); !errors.Is(err, ErrUnavailable) || e.bookings() != 0 {
		t.Fatalf("err = %v, bookings = %d", err, e.bookings())
	}
}

func TestBookPendingUntilTheDealExists(t *testing.T) {
	e := newEnv(t, 1)
	id := e.response(delivery{status: "pending"})
	got, err := e.book(id, "2026-12-21", "10:00")
	if err != nil || got == nil {
		t.Fatalf("a pending deal must still answer success: %v", err)
	}
	status, attempts, activity, lastErr, _ := e.row(id)
	if status != "pending" || attempts != 1 || activity != nil || lastErr == nil {
		t.Fatalf("row = %s %d %v %v", status, attempts, activity, lastErr)
	}
	if e.pd.count("POST", "/api/v2/activities") != 0 {
		t.Fatal("activity created without a deal")
	}
	// Not due yet: the loop leaves it alone.
	if done, err := e.svc.RetryOne(context.Background()); err != nil || done {
		t.Fatalf("RetryOne = %v %v", done, err)
	}
	// The delivery worker creates the deal; the loop finishes the meeting.
	e.exec(`UPDATE integration_deliveries SET status='success',pipedrive_deal_id=900,pipedrive_person_id=800 WHERE response_id=$1`, id)
	e.exec(`UPDATE bookings SET next_attempt_at=now() WHERE response_id=$1`, id)
	if done, err := e.svc.RetryOne(context.Background()); err != nil || !done {
		t.Fatalf("RetryOne = %v %v", done, err)
	}
	if status, attempts, activity, lastErr, _ := e.row(id); status != "success" || attempts != 2 || activity == nil || lastErr != nil {
		t.Fatalf("row = %s %d %v %v", status, attempts, activity, lastErr)
	}
	if done, _ := e.svc.RetryOne(context.Background()); done {
		t.Fatal("nothing should be left")
	}
	if n := e.pd.count("POST", "/api/v2/activities"); n != 1 {
		t.Fatalf("activities = %d", n)
	}
}

func TestRetryNeverCreatesTheActivityTwice(t *testing.T) {
	e := newEnv(t, 1)
	e.pd.patchStatus = 500
	id := e.response(delivery{})
	if _, err := e.book(id, "2026-12-21", "10:00"); err != nil {
		t.Fatal(err)
	}
	status, _, activity, lastErr, _ := e.row(id)
	if status != "pending" || activity == nil || *activity != 555 || lastErr == nil {
		t.Fatalf("row = %s %v %v", status, activity, lastErr)
	}
	e.pd.patchStatus = 0
	e.exec(`UPDATE bookings SET next_attempt_at=now() WHERE response_id=$1`, id)
	if done, err := e.svc.RetryOne(context.Background()); err != nil || !done {
		t.Fatal(done, err)
	}
	if status, _, _, _, _ := e.row(id); status != "success" {
		t.Fatalf("status = %s", status)
	}
	if n := e.pd.count("POST", "/api/v2/activities"); n != 1 {
		t.Fatalf("activities = %d", n)
	}
}

func TestRetryGivesUpAfterSixAttempts(t *testing.T) {
	e := newEnv(t, 1)
	e.pd.patchStatus = 500
	id := e.response(delivery{})
	if _, err := e.book(id, "2026-12-21", "10:00"); err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE bookings SET attempts=5, next_attempt_at=now() WHERE response_id=$1`, id)
	if done, err := e.svc.RetryOne(context.Background()); err != nil || !done {
		t.Fatal(done, err)
	}
	status, attempts, _, lastErr, _ := e.row(id)
	if status != "failed" || attempts != 6 || lastErr == nil || !strings.Contains(*lastErr, "500") {
		t.Fatalf("row = %s %d %v", status, attempts, lastErr)
	}
}

func TestPermanentErrorAfterTheActivityKeepsTheBooking(t *testing.T) {
	e := newEnv(t, 1)
	e.pd.patchStatus = 404
	id := e.response(delivery{})
	if _, err := e.book(id, "2026-12-21", "10:00"); err != nil {
		t.Fatalf("the meeting exists, the lead must get success: %v", err)
	}
	status, _, activity, lastErr, _ := e.row(id)
	if status != "failed" || activity == nil || lastErr == nil {
		t.Fatalf("row = %s %v %v", status, activity, lastErr)
	}
}

func TestReserveKeepsDifferentLengthsApart(t *testing.T) {
	e := newEnv(t, 1)
	ctx := context.Background()
	seller := e.sellers[0].ID
	ids := []string{e.response(delivery{}), e.response(delivery{}), e.response(delivery{}), e.response(delivery{})}
	if _, err := e.svc.reserve(ctx, ids[0], seller, at("2026-12-21", "10:00"), at("2026-12-21", "10:30")); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"10:15", "11:15"}, {"09:30", "10:15"}, {"09:00", "11:00"}, {"10:00", "10:30"}} {
		if _, err := e.svc.reserve(ctx, ids[1], seller, at("2026-12-21", c[0]), at("2026-12-21", c[1])); !errors.Is(err, errConflict) {
			t.Fatalf("%v: %v", c, err)
		}
	}
	if _, err := e.svc.reserve(ctx, ids[1], seller, at("2026-12-21", "10:30"), at("2026-12-21", "11:30")); err != nil {
		t.Fatalf("adjacent meetings must fit: %v", err)
	}
	// The same response cannot book twice.
	var booked AlreadyBooked
	if _, err := e.svc.reserve(ctx, ids[1], seller, at("2026-12-22", "10:00"), at("2026-12-22", "10:30")); !errors.As(err, &booked) {
		t.Fatalf("err = %v", err)
	}
	// Many at once for the same time: exactly one wins.
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := 0
	for _, id := range []string{ids[2], ids[3]} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.svc.reserve(ctx, id, seller, at("2026-12-23", "10:00"), at("2026-12-23", "11:00")); err == nil {
				mu.Lock()
				won++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if won != 1 {
		t.Fatalf("winners = %d", won)
	}
}

func TestOfferAndEndingChoice(t *testing.T) {
	e := newEnv(t, 1)
	ctx := context.Background()
	live, err := repository.NewFormRepository(e.pool).GetLiveVersion(ctx, e.formID, 0)
	if err != nil {
		t.Fatal(err)
	}
	answers := map[string]any{"nome": "Ana", "porte": "g"}
	id := e.response(delivery{})
	verify := func(token string) bool { got, ok := e.svc.Signer.Verify(token, monday); return ok && got == id }
	offer := func(answers map[string]any) string {
		return e.svc.Offer(ctx, live, answers, models.ComputeScore(live.Settings.Scoring, live.Fields, answers), id)
	}

	if tok := offer(answers); !verify(tok) {
		t.Fatalf("token = %q", tok)
	}
	// Ending of a variant wins over the default; a redirect never shows the calendar.
	live.Endings = []models.EndingVariant{{
		Condition: &models.Condition{Logic: models.LogicAll, Rules: []models.Rule{{Field: "porte", Operator: "equals", Value: "g"}}},
		Ending:    models.Ending{Type: models.EndingRedirect, RedirectURL: "https://example.com", Booking: &models.EndingBooking{}},
	}}
	if tok := offer(answers); tok != "" {
		t.Fatal("redirect ending offered a calendar")
	}
	// Scored: the variant can match on the level, and "hot" only books hot leads.
	live.Fields[3].Options[0].Points = 10
	live.Settings.Scoring = &models.Scoring{Warm: 5, Hot: 10}
	live.Ending = models.Ending{Booking: &models.EndingBooking{Show: "hot"}}
	live.Endings = nil
	if tok := offer(answers); !verify(tok) {
		t.Fatalf("hot lead: %q", tok)
	}
	if tok := offer(map[string]any{"porte": "p"}); tok != "" {
		t.Fatal("cold lead offered a hot-only calendar")
	}
	live.Endings = []models.EndingVariant{{
		Condition: &models.Condition{Logic: models.LogicAll, Rules: []models.Rule{{Field: models.ScoreField, Operator: "equals", Value: "hot"}}},
		Ending:    models.Ending{Title: "Quente"},
	}}
	if got := PickEnding(live, answers, models.ComputeScore(live.Settings.Scoring, live.Fields, answers)); got.Title != "Quente" {
		t.Fatalf("ending = %+v", got)
	}
	if got := PickEnding(live, map[string]any{"porte": "p"}, models.ComputeScore(live.Settings.Scoring, live.Fields, map[string]any{"porte": "p"})); got.Title != "" {
		t.Fatalf("ending = %+v", got)
	}

	// Not ready: no seller, no connection, no Pipedrive integration.
	live.Ending, live.Endings = models.Ending{Booking: &models.EndingBooking{}}, nil
	forForm := `(SELECT id FROM forms WHERE company_id=$1)`
	for _, c := range []struct{ name, code, undo, redo string }{
		{"no active seller", "no_active_seller", `UPDATE booking_sellers SET active=false WHERE company_id=$1`, `UPDATE booking_sellers SET active=true WHERE company_id=$1`},
		{"no connection", "no_pipedrive_connection", `DELETE FROM company_integrations WHERE company_id=$1`,
			`INSERT INTO company_integrations(company_id,kind,config) VALUES($1,'pipedrive','{"api_token":"company-token"}')`},
		{"no pipedrive integration", "no_pipedrive_integration", `UPDATE form_integrations SET enabled=false WHERE form_id=` + forForm, `UPDATE form_integrations SET enabled=true WHERE form_id=` + forForm},
	} {
		e.exec(c.undo, e.company)
		if tok := offer(answers); tok != "" {
			t.Fatalf("%s: offered", c.name)
		}
		if problems, _ := e.svc.Problems(ctx, e.formID, e.company); !strings.Contains(strings.Join(problems, ","), c.code) {
			t.Fatalf("%s: problems = %v", c.name, problems)
		}
		e.exec(c.redo, e.company)
	}
}
