package integrations

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestParseNumber(t *testing.T) {
	cases := map[string]float64{"1.234,56": 1234.56, "1234.56": 1234.56, "1234,5": 1234.5, "R$ 10": 10, "1,234.56": 1234.56, "1.234.567": 1234567, "42": 42}
	for in, want := range cases {
		if got, ok := parseNumber(in); !ok || got != want {
			t.Errorf("parseNumber(%q)=%v,%v want %v", in, got, ok, want)
		}
	}
	for _, in := range []any{"abc", "", "12a", nil, true} {
		if _, ok := parseNumber(in); ok {
			t.Errorf("parseNumber(%#v) accepted", in)
		}
	}
	if got, ok := parseNumber(float64(7.5)); !ok || got != 7.5 {
		t.Errorf("float: %v %v", got, ok)
	}
}

func TestConvertValueByType(t *testing.T) {
	opts := []PipedriveOption{{1, "Pequena"}, {2, "Média"}, {3, "Grande"}}
	cases := []struct {
		name   string
		f      PipedriveField
		in     any
		want   any
		reason bool
	}{
		{"text", PipedriveField{FieldType: "varchar"}, []any{"a", "b"}, "a, b", false},
		{"text bool", PipedriveField{FieldType: "text"}, true, "Sim", false},
		{"phone as text", PipedriveField{FieldType: "phone"}, "+5511", "+5511", false},
		{"double ptbr", PipedriveField{FieldType: "double"}, "1.234,56", 1234.56, false},
		{"double bad", PipedriveField{FieldType: "double"}, "muito", nil, true},
		{"int", PipedriveField{FieldType: "int"}, "12", int64(12), false},
		{"int frac", PipedriveField{FieldType: "int"}, "1,5", nil, true},
		{"monetary", PipedriveField{FieldType: "monetary"}, "10,50", map[string]any{"value": 10.5, "currency": "BRL"}, false},
		{"enum", PipedriveField{FieldType: "enum", Options: opts}, "  média ", int64(2), false},
		{"enum none", PipedriveField{FieldType: "enum", Options: opts}, "Gigante", nil, true},
		{"set", PipedriveField{FieldType: "set", Options: opts}, []any{"pequena", "GRANDE", "x"}, []int64{1, 3}, false},
		{"set none", PipedriveField{FieldType: "set", Options: opts}, []any{"x"}, nil, true},
		{"date", PipedriveField{FieldType: "date"}, "2026-12-17", "2026-12-17", false},
		{"date bad", PipedriveField{FieldType: "date"}, "17/12/2026", nil, true},
		{"unsupported", PipedriveField{FieldType: "user"}, "x", nil, true},
	}
	for _, tc := range cases {
		got, reason := convertValue(tc.f, tc.in)
		if (reason != "") != tc.reason || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %#v reason=%q want %#v skip=%v", tc.name, got, reason, tc.want, tc.reason)
		}
	}
}

func TestPickOwnerRoundRobinSequence(t *testing.T) {
	ids := []int64{10, 20, 30}
	var got []int64
	for cursor := int64(0); cursor < 4; cursor++ { // three leads plus the wrap-around
		got = append(got, pickOwner(ids, nil, cursor))
	}
	if !reflect.DeepEqual(got, []int64{10, 20, 30, 10}) {
		t.Fatalf("sequence %v", got)
	}
	cfg := map[string]any{"owner": map[string]any{"mode": "round_robin", "user_ids": []any{float64(10), float64(20), float64(30)}}}
	if n := nextOwner(cfg, 4); n == nil || *n != 20 {
		t.Fatalf("next owner %v", n)
	}
	if nextOwner(map[string]any{"owner": map[string]any{"mode": "single", "user_ids": []any{float64(1)}}}, 0) != nil {
		t.Fatal("next owner only for round_robin")
	}
}

// fakePipedrive records calls and answers like the real API.
type fakePipedrive struct {
	mu     sync.Mutex
	calls  []string
	bodies map[string]map[string]any
	orgs   bool // organization already exists
	fail   map[string]int
}

func (f *fakePipedrive) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		key := r.Method + " " + r.URL.Path
		f.calls = append(f.calls, key)
		if code := f.fail[key]; code != 0 {
			w.WriteHeader(code)
			return
		}
		var body map[string]any
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		if f.bodies == nil {
			f.bodies = map[string]map[string]any{}
		}
		f.bodies[key] = body
		switch key {
		case "GET /api/v2/organizations/search":
			if f.orgs {
				io.WriteString(w, `{"success":true,"data":{"items":[{"item":{"id":7}}]}}`)
				return
			}
			io.WriteString(w, `{"success":true,"data":{"items":[]}}`)
		case "POST /api/v2/organizations":
			io.WriteString(w, `{"success":true,"data":{"id":8}}`)
		case "GET /api/v2/persons/search":
			io.WriteString(w, `{"success":true,"data":{"items":[]}}`)
		case "POST /api/v2/persons":
			io.WriteString(w, `{"success":true,"data":{"id":11}}`)
		case "POST /api/v2/deals":
			io.WriteString(w, `{"success":true,"data":{"id":22}}`)
		case "POST /api/v1/notes":
			io.WriteString(w, `{"success":true,"data":{"id":33}}`)
		case "GET /api/v1/personFields":
			io.WriteString(w, `{"success":true,"data":[{"key":"name","name":"Name","field_type":"varchar","edit_flag":false},{"key":"pkey","name":"Cidade","field_type":"varchar","edit_flag":true},{"key":"size","name":"Porte","field_type":"enum","edit_flag":true,"options":[{"id":1,"label":"Pequena"},{"id":2,"label":"Grande"}]}]}`)
		case "GET /api/v1/dealFields":
			io.WriteString(w, `{"success":true,"data":[{"key":"budget","name":"Orçamento","field_type":"double","edit_flag":true},{"key":"due","name":"Prazo","field_type":"date","edit_flag":true},{"key":"tags","name":"Tags","field_type":"set","edit_flag":true,"options":[{"id":5,"label":"A"},{"id":6,"label":"B"}]}]}`)
		case "GET /api/v1/organizationFields":
			io.WriteString(w, `{"success":true,"data":[{"key":"okey","name":"Setor","field_type":"varchar","edit_flag":true}]}`)
		case "GET /api/v1/users":
			io.WriteString(w, `{"success":true,"data":[{"id":1,"name":"Ana","email":"a@x.com","active_flag":true},{"id":2,"name":"Off","email":"o@x.com","active_flag":false}]}`)
		default:
			http.NotFound(w, r)
		}
	})
}

const mappedPayload = `{"form":{"title":"Form"},"response":{"meta":{"utm_source":"ig"},"fields":[
{"id":"nome","label":"Nome","value":"Ana"},{"id":"email","label":"E-mail","value":"ana@example.com"},
{"id":"empresa","label":"Empresa","value":"Acme"},{"id":"cidade","label":"Cidade","value":"Recife"},
{"id":"porte","label":"Porte","value":"grande"},{"id":"budget","label":"Orçamento","value":"1.234,56"},
{"id":"prazo","label":"Prazo","value":"amanhã"},{"id":"tags","label":"Tags","value":["a","b"]}]}}`

func mappedConfig() map[string]any {
	var cfg map[string]any
	_ = json.Unmarshal([]byte(`{"api_token":"tok","pipeline_id":1,"stage_id":3,"deal_title":"Lead {nome}","mappings":[
{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.email"},
{"field_id":"empresa","target":"organization.name"},{"field_id":"cidade","target":"person.custom:pkey"},
{"field_id":"porte","target":"person.custom:size"},{"field_id":"budget","target":"deal.custom:budget"},
{"field_id":"budget","target":"deal.value"},{"field_id":"prazo","target":"deal.custom:due"},
{"field_id":"tags","target":"deal.custom:tags"},{"field_id":"meta.utm_source","target":"deal.custom:missing"}]}`), &cfg)
	return cfg
}

func TestDeliverMappingsOwnerAndWarnings(t *testing.T) {
	fake := &fakePipedrive{}
	server := httptest.NewServer(fake.handler(t))
	defer server.Close()
	s := &Service{Client: server.Client(), PipedriveBase: server.URL}
	status, err := s.deliverPipedrive(context.Background(), mappedConfig(), json.RawMessage(mappedPayload), 99)
	var warnings warningList
	if status != 200 || !asWarnings(err, &warnings) {
		t.Fatalf("status=%d err=%v", status, err)
	}
	// org is created before the person.
	order := strings.Join(fake.calls, "|")
	if strings.Index(order, "POST /api/v2/organizations") > strings.Index(order, "POST /api/v2/persons") || !strings.Contains(order, "POST /api/v2/deals") {
		t.Fatalf("call order %s", order)
	}
	org, person, deal := fake.bodies["POST /api/v2/organizations"], fake.bodies["POST /api/v2/persons"], fake.bodies["POST /api/v2/deals"]
	for name, body := range map[string]map[string]any{"org": org, "person": person, "deal": deal} {
		if body["owner_id"] != float64(99) {
			t.Errorf("%s owner_id=%v", name, body["owner_id"])
		}
	}
	if person["org_id"] != float64(8) || deal["org_id"] != float64(8) || deal["person_id"] != float64(11) {
		t.Errorf("links person=%v deal=%v", person, deal)
	}
	pc, _ := person["custom_fields"].(map[string]any)
	if pc["pkey"] != "Recife" || pc["size"] != float64(2) {
		t.Errorf("person custom %v", pc)
	}
	dc, _ := deal["custom_fields"].(map[string]any)
	if dc["budget"] != 1234.56 || dc["tags"] == nil || deal["value"] != 1234.56 {
		t.Errorf("deal custom %v value %v", dc, deal["value"])
	}
	if _, bad := dc["due"]; bad {
		t.Error("invalid date was sent")
	}
	text := warnings.Error()
	if !strings.Contains(text, `"Prazo"`) || !strings.Contains(text, "utm_source") {
		t.Errorf("warnings %q", text)
	}
}

func asWarnings(err error, out *warningList) bool {
	w, ok := err.(warningList)
	*out = w
	return ok
}

func TestDeliverExistingOrganizationAndNoOwner(t *testing.T) {
	fake := &fakePipedrive{orgs: true}
	server := httptest.NewServer(fake.handler(t))
	defer server.Close()
	s := &Service{Client: server.Client(), PipedriveBase: server.URL}
	cfg := map[string]any{"api_token": "tok", "mappings": []any{
		map[string]any{"field_id": "nome", "target": "person.name"}, map[string]any{"field_id": "empresa", "target": "organization.name"}}}
	if _, err := s.deliverPipedrive(context.Background(), cfg, json.RawMessage(mappedPayload), 0); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(fake.calls, "|"), "POST /api/v2/organizations") {
		t.Error("existing organization was recreated")
	}
	if _, has := fake.bodies["POST /api/v2/deals"]["owner_id"]; has {
		t.Error("owner_id sent with mode none")
	}
	if fake.bodies["POST /api/v2/persons"]["org_id"] != float64(7) {
		t.Errorf("person org %v", fake.bodies["POST /api/v2/persons"])
	}
}

func TestDeliverNoteFailureIsSuccessWithWarning(t *testing.T) {
	fake := &fakePipedrive{fail: map[string]int{"POST /api/v1/notes": 500}}
	server := httptest.NewServer(fake.handler(t))
	defer server.Close()
	s := &Service{Client: server.Client(), PipedriveBase: server.URL}
	cfg := map[string]any{"api_token": "tok", "name_field": "nome"}
	_, err := s.deliverPipedrive(context.Background(), cfg, json.RawMessage(mappedPayload), 0)
	state, text := deliveryOutcome(1, err)
	if state != "success" || !strings.Contains(text, "nota não criada") {
		t.Fatalf("state=%s text=%q", state, text)
	}
}

func TestLegacyConfigReadAsMappings(t *testing.T) {
	got := configMappings(map[string]any{"name_field": "n", "email_field": "e", "phone_field": "p"})
	want := []mapping{{"n", "person.name"}, {"e", "person.email"}, {"p", "person.phone"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	// mappings win over legacy keys
	got = configMappings(map[string]any{"name_field": "old", "mappings": []any{map[string]any{"field_id": "new", "target": "person.name"}}})
	if len(got) != 1 || got[0].FieldID != "new" {
		t.Fatalf("%v", got)
	}
}

func TestOwnerConfigAndNormalize(t *testing.T) {
	cfg := map[string]any{"owner": map[string]any{"mode": "round_robin", "user_ids": []any{float64(3), "4"}}}
	NormalizeOwner(cfg)
	mode, ids := OwnerConfig(cfg)
	if mode != "round_robin" || !reflect.DeepEqual(ids, []int64{3, 4}) {
		t.Fatalf("%s %v", mode, ids)
	}
	cfg = map[string]any{"owner": map[string]any{"mode": "none", "user_ids": []any{float64(3)}}}
	NormalizeOwner(cfg)
	if _, ids := OwnerConfig(cfg); len(ids) != 0 {
		t.Fatal("none keeps ids")
	}
}

func TestSamplePayloadStandardTargetsOnly(t *testing.T) {
	var p struct {
		Response struct {
			Fields []struct{ ID, Value string } `json:"fields"`
		} `json:"response"`
	}
	cfg := map[string]any{"mappings": []any{
		map[string]any{"field_id": "n", "target": "person.name"}, map[string]any{"field_id": "c", "target": "person.custom:k"},
		map[string]any{"field_id": "meta.utm_source", "target": "deal.custom:k"}}}
	if err := json.Unmarshal(samplePayload(cfg), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Response.Fields) != 1 || p.Response.Fields[0].ID != "n" {
		t.Fatalf("%+v", p)
	}
}

func TestFieldsAndUsers(t *testing.T) {
	fake := &fakePipedrive{}
	server := httptest.NewServer(fake.handler(t))
	defer server.Close()
	s := &Service{Client: server.Client(), PipedriveBase: server.URL}
	fields, err := s.CustomFields(context.Background(), "tok")
	if err != nil {
		t.Fatal(err)
	}
	if len(fields["person"]) != 2 || fields["person"][1].Options[0].Label != "Pequena" || len(fields["deal"]) != 3 || len(fields["organization"]) != 1 {
		t.Fatalf("%+v", fields)
	}
	users, err := s.Users(context.Background(), "tok")
	if err != nil || len(users) != 1 || users[0].ID != 1 {
		t.Fatalf("%v %v", users, err)
	}
}

// DB part: skipped without DATABASE_URL. Uses temp tables inside a rolled-back
// transaction, so no real data is touched.
func TestAssignOwnerRoundRobinStableAcrossRetries(t *testing.T) {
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
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, q := range []string{
		`CREATE TEMP TABLE form_integrations(id text PRIMARY KEY, rr_cursor bigint NOT NULL DEFAULT 0)`,
		`CREATE TEMP TABLE integration_deliveries(id text PRIMARY KEY, assigned_owner_id bigint NULL)`,
		`INSERT INTO form_integrations(id) VALUES('i1')`,
		`INSERT INTO integration_deliveries(id) VALUES('d1'),('d2'),('d3'),('d4')`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	cfg := json.RawMessage(`{"owner":{"mode":"round_robin","user_ids":[10,20,30]}}`)
	s := &Service{}
	var got []int64
	for _, id := range []string{"d1", "d2", "d3", "d4"} {
		d := &Delivery{ID: id, IntegrationID: "i1", Kind: "pipedrive", Config: cfg}
		if err := s.assignOwner(ctx, tx, d); err != nil {
			t.Fatal(err)
		}
		got = append(got, *d.AssignedOwner)
		if id == "d2" { // retry of d2 already has an owner: cursor must not move
			again := &Delivery{ID: id, IntegrationID: "i1", Kind: "pipedrive", Config: cfg, AssignedOwner: d.AssignedOwner}
			if err := s.assignOwner(ctx, tx, again); err != nil || *again.AssignedOwner != got[1] {
				t.Fatalf("retry changed owner: %v", err)
			}
		}
	}
	if !reflect.DeepEqual(got, []int64{10, 20, 30, 10}) {
		t.Fatalf("sequence %v", got)
	}
	var cursor int64
	_ = tx.QueryRow(ctx, `SELECT rr_cursor FROM form_integrations WHERE id='i1'`).Scan(&cursor)
	if cursor != 4 {
		t.Fatalf("cursor %d", cursor)
	}
}

func TestWeightedCycleVectors(t *testing.T) {
	cases := []struct {
		w    []float64
		n    int
		want []int
	}{
		{[]float64{37.5, 37.5, 25}, 3, []int{0, 1, 2, 0, 1, 2, 0, 1}},
		{[]float64{60, 40}, 2, []int{0, 1, 0, 1, 0}},
		{[]float64{40, 40, 20}, 3, []int{0, 1, 2, 0, 1}},
		{nil, 3, []int{0, 1, 2}},
	}
	for _, tc := range cases {
		if got := weightedCycle(tc.w, tc.n); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: got %v want %v", tc.w, got, tc.want)
		}
	}
}

func TestPickOwnerWeighted(t *testing.T) {
	cfg := map[string]any{"owner": map[string]any{"mode": "round_robin", "user_ids": []any{float64(10), float64(20)}, "weights": []any{60.0, 40.0}}}
	var got []int64
	for c := int64(0); c < 6; c++ {
		got = append(got, *nextOwner(cfg, c))
	}
	if !reflect.DeepEqual(got, []int64{10, 20, 10, 20, 10, 10}) {
		t.Fatalf("got %v", got)
	}
}
