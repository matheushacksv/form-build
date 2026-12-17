package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const metaSample = `{"form":{"title":"Mentoria"},"response":{"id":"resp-1","submitted_at":"2026-12-17T12:00:00Z",
"meta":{"fbclid":"IwAR9"},"fields":[
{"id":"n","type":"short_text","value":"  Maria  da Silva "},
{"id":"e","type":"email","value":" Maria@Example.COM "},
{"id":"t","type":"phone","value":"+55 (11) 99999-8888"},
{"id":"c","type":"single_choice","value":"Opção"}]}}`

func TestBuildMetaEvent(t *testing.T) {
	cfg := map[string]any{"event_name": "SubmitApplication", "name_field": "n"}
	tracking := map[string]string{"event_id": "ev-1", "fbp": "fb.1.1.2", "client_ip": "203.0.113.7", "client_user_agent": "UA", "event_source_url": "https://f.example/f/1"}
	ev, err := buildMetaEvent(cfg, json.RawMessage(metaSample), tracking, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ev["event_name"] != "SubmitApplication" || ev["event_id"] != "ev-1" || ev["action_source"] != "website" {
		t.Fatalf("event = %v", ev)
	}
	if ev["event_time"] != time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC).Unix() {
		t.Fatalf("event_time = %v", ev["event_time"])
	}
	if ev["event_source_url"] != "https://f.example/f/1" {
		t.Fatalf("url = %v", ev["event_source_url"])
	}
	u := ev["user_data"].(map[string]any)
	want := map[string]string{
		"em":                metaHash("maria@example.com"),
		"ph":                metaHash("5511999998888"),
		"fn":                metaHash("maria"),
		"ln":                metaHash("da silva"),
		"external_id":       metaHash("resp-1"),
		"client_ip_address": "203.0.113.7",
		"client_user_agent": "UA",
		"fbp":               "fb.1.1.2",
		"fbc":               "fb.1.1797508800000.IwAR9",
	}
	for k, v := range want {
		if u[k] != v {
			t.Errorf("user_data[%s] = %v, want %v", k, u[k], v)
		}
	}
	if len(u) != len(want) {
		t.Errorf("user_data has extra keys: %v", u)
	}
	if ev["custom_data"].(map[string]any)["content_name"] != "Mentoria" {
		t.Errorf("custom_data = %v", ev["custom_data"])
	}
}

func TestBuildMetaEventDefaults(t *testing.T) {
	ev, err := buildMetaEvent(map[string]any{}, json.RawMessage(metaSample), map[string]string{"fbc": "fb.1.5.cookie"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	u := ev["user_data"].(map[string]any)
	if ev["event_name"] != "Lead" || ev["event_id"] != "resp-1" {
		t.Fatalf("defaults: %v", ev)
	}
	if _, ok := u["fn"]; ok {
		t.Error("no name_field: name must not be sent")
	}
	if u["fbc"] != "fb.1.5.cookie" {
		t.Errorf("cookie fbc wins over fbclid, got %v", u["fbc"])
	}
}

func TestMetaHashNormalizes(t *testing.T) {
	if metaHash(" A@B.com ") != metaHash("a@b.com") || metaHash("") != "" {
		t.Fatal("hash must trim and lowercase")
	}
	if metaPhoneHash("+55 (11) 99999-8888") != metaPhoneHash("5511999998888") {
		t.Fatal("phone hash must use digits only")
	}
}

func TestSendMeta(t *testing.T) {
	var got map[string]any
	var path string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.String()
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		w.WriteHeader(status)
		if status != http.StatusOK {
			_, _ = w.Write([]byte(`{"error":{"message":"Invalid OAuth access token - secret-token"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"events_received":1}`))
	}))
	defer srv.Close()
	s := &Service{Client: srv.Client(), MetaBase: srv.URL}
	cfg := map[string]any{"pixel_id": "123456789", "access_token": "secret-token"}
	d := Delivery{Payload: json.RawMessage(metaSample), Tracking: json.RawMessage(`{"event_id":"ev-9","client_user_agent":"UA"}`)}

	if code, err := s.deliverMeta(context.Background(), cfg, d); err != nil || code != 200 {
		t.Fatalf("deliver: %d %v", code, err)
	}
	if path != "/"+MetaAPIVersion+"/123456789/events" || strings.Contains(path, "secret") {
		t.Fatalf("path = %s (token must not be in the URL)", path)
	}
	if got["access_token"] != "secret-token" || got["test_event_code"] != nil {
		t.Fatalf("body = %v", got)
	}
	if ev := got["data"].([]any)[0].(map[string]any); ev["event_id"] != "ev-9" {
		t.Fatalf("event = %v", ev)
	}

	status = http.StatusBadRequest
	_, err := s.deliverMeta(context.Background(), cfg, d)
	var perm interface{ Permanent() bool }
	if err == nil || !errors.As(err, &perm) || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("400 must be permanent and hide the token, got %v", err)
	}
	status = http.StatusInternalServerError
	if _, err = s.deliverMeta(context.Background(), cfg, d); err == nil || errors.As(err, &perm) {
		t.Fatalf("500 must be retried, got %v", err)
	}

	status = http.StatusOK
	if _, err = s.testMeta(context.Background(), cfg); err == nil {
		t.Fatal("test without test_event_code must fail")
	}
	cfg["test_event_code"] = "TEST123"
	if _, err = s.testMeta(context.Background(), cfg); err != nil || got["test_event_code"] != "TEST123" {
		t.Fatalf("test: %v body=%v", err, got)
	}
}

func TestValidateMetaConfig(t *testing.T) {
	cfg := map[string]any{"pixel_id": "123456789012345"}
	if err := ValidateMetaConfig(cfg); err != nil || cfg["event_name"] != "Lead" {
		t.Fatalf("valid config: %v %v", err, cfg)
	}
	for _, bad := range []map[string]any{
		{"pixel_id": "abc"},
		{"pixel_id": "123456", "event_name": "Purchase"},
		{"pixel_id": "123456", "test_event_code": "TEST 1"},
	} {
		if ValidateMetaConfig(bad) == nil {
			t.Errorf("want error for %v", bad)
		}
	}
}
