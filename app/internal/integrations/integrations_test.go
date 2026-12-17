package integrations

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBlockedIPRanges(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.2.3.4", "169.254.1.2", "100.64.0.1", "0.0.0.0", "224.0.0.1", "::1", "fc00::1", "fe80::1"} {
		if !blocked(net.ParseIP(raw)) {
			t.Errorf("blocked(%s)=false", raw)
		}
	}
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"} {
		if blocked(net.ParseIP(raw)) {
			t.Errorf("blocked(%s)=true", raw)
		}
	}
}

func TestWebhookSigning(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mac := hmac.New(sha256.New, []byte("shared-secret"))
		_, _ = mac.Write(body)
		if got, want := r.Header.Get("X-Form-Signature"), "sha256="+hex.EncodeToString(mac.Sum(nil)); got != want {
			t.Errorf("signature %q want %q", got, want)
		}
		if r.Header.Get("X-Form-Delivery") != "delivery-1" {
			t.Errorf("delivery header missing")
		}
		w.WriteHeader(204)
	}))
	defer server.Close()
	s := &Service{Client: server.Client()}
	status, err := s.Deliver(context.Background(), Delivery{ID: "delivery-1", Kind: "webhook", Config: json.RawMessage(`{"url":"` + server.URL + `","secret":"shared-secret"}`), Payload: json.RawMessage(`{"event":"response.created"}`)})
	if err != nil || status != 204 {
		t.Fatalf("status=%d err=%v", status, err)
	}
}

func TestPipedriveFindOrCreateDealAndNote(t *testing.T) {
	var paths []string
	var dealTitle, noteContent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		if r.Header.Get("x-api-token") != "api-secret" {
			t.Error("x-api-token header missing")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v2/persons/search":
			io.WriteString(w, `{"success":true,"data":{"items":[]}}`)
		case "POST /api/v2/persons":
			io.WriteString(w, `{"success":true,"data":{"id":11}}`)
		case "POST /api/v2/deals":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			dealTitle, _ = body["title"].(string)
			io.WriteString(w, `{"success":true,"data":{"id":22}}`)
		case "POST /api/v1/notes":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			noteContent, _ = body["content"].(string)
			io.WriteString(w, `{"success":true,"data":{"id":33}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	s := &Service{Client: server.Client(), PipedriveBase: server.URL}
	cfg := map[string]any{"api_token": "api-secret", "name_field": "name", "email_field": "email", "deal_title": "Lead {name} / {tags} / {consent}"}
	payload := json.RawMessage(`{"form":{"title":"Form"},"response":{"answers":{"name":"Ana","email":"ana@example.com"},"fields":[{"id":"name","label":"Nome","value":"Ana"},{"id":"email","label":"E-mail","value":"ana@example.com"},{"id":"tags","label":"Tags","value":["A","B"]},{"id":"consent","label":"Consentimento","value":true},{"id":"empty","label":"Vazio","value":null}]}}`)
	status, err := s.deliverPipedrive(context.Background(), cfg, payload, 0)
	if err != nil || status != 200 {
		t.Fatalf("status=%d err=%v", status, err)
	}
	want := []string{"GET /api/v2/persons/search", "POST /api/v2/persons", "POST /api/v2/deals", "POST /api/v1/notes"}
	if strings.Join(paths, "|") != strings.Join(want, "|") {
		t.Fatalf("calls %v want %v", paths, want)
	}
	if dealTitle != "Lead Ana / A, B / Sim" {
		t.Fatalf("deal title %q", dealTitle)
	}
	if noteContent != "Resposta do formulário: Form<br>Nome: Ana<br>E-mail: ana@example.com<br>Tags: A, B<br>Consentimento: Sim<br>" {
		t.Fatalf("note content %q", noteContent)
	}
}

func TestPublicRecordScrubsPipedriveToken(t *testing.T) {
	x := PublicRecord{Record: Record{Kind: "pipedrive", Config: json.RawMessage(`{"api_token":"secret-token-1234","pipeline_id":2}`)}}
	x.scrub()
	if x.AccountConnected {
		t.Fatalf("connection should default false: %#v", x)
	}
	var config map[string]any
	if err := json.Unmarshal(x.Config, &config); err != nil {
		t.Fatal(err)
	}
	if _, ok := config["api_token"]; ok {
		t.Fatal("token leaked in config")
	}
}

func TestValidatePipedriveToken(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"valid", http.StatusOK, `{"success":true,"data":{"company_name":"Acme","name":"Ana"}}`, false},
		{"invalid", http.StatusUnauthorized, `{"success":false}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/users/me" || r.Header.Get("x-api-token") != "secret-token" {
					t.Errorf("unexpected request %s token=%q", r.URL.Path, r.Header.Get("x-api-token"))
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			svc := New(nil)
			svc.PipedriveBase = server.URL
			svc.Client = server.Client()
			_, company, name, err := svc.ValidatePipedriveToken(context.Background(), "secret-token")
			if (err != nil) != tc.wantErr {
				t.Fatalf("error %v", err)
			}
			if !tc.wantErr && (company != "Acme" || name != "Ana") {
				t.Fatalf("metadata %q %q", company, name)
			}
		})
	}
}

func TestRetryBackoffTransitions(t *testing.T) {
	want := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour}
	for attempt, delay := range want {
		if got := retryDelay(attempt + 1); got != delay {
			t.Errorf("attempt %d delay %v want %v", attempt+1, got, delay)
		}
	}
	if got := deliveryStatus(5, io.ErrUnexpectedEOF); got != "pending" {
		t.Fatalf("fifth attempt state %s", got)
	}
	if got := deliveryStatus(6, io.ErrUnexpectedEOF); got != "failed" {
		t.Fatalf("sixth attempt state %s", got)
	}
	if got := deliveryStatus(1, permanentError{io.ErrUnexpectedEOF}); got != "failed" {
		t.Fatalf("permanent state %s", got)
	}
	state, warning := deliveryOutcome(2, noteWarning{errors.New("HTTP 500")})
	if state != "success" || warning != "nota não criada: HTTP 500" {
		t.Fatalf("note warning outcome %s %q", state, warning)
	}
}

func TestClaimLease(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	attempts, lease := claimLease(2, now)
	if attempts != 3 {
		t.Fatalf("attempt count %d", attempts)
	}
	if want := now.Add(5 * time.Minute); !lease.Equal(want) {
		t.Fatalf("lease %v want %v", lease, want)
	}
}

func TestPipedriveIDNormalization(t *testing.T) {
	config := map[string]any{"pipeline_id": "17", "stage_id": float64(4)}
	if err := NormalizePipedriveIDs(config); err != nil {
		t.Fatal(err)
	}
	if config["pipeline_id"] != int64(17) || config["stage_id"] != int64(4) {
		t.Fatalf("ids not normalized: %#v", config)
	}
	if err := NormalizePipedriveIDs(map[string]any{"stage_id": "4.5"}); err == nil {
		t.Fatal("accepted fractional stage id")
	}
	if got, ok := pipedriveID("invalid"); ok || got != 0 {
		t.Fatalf("invalid id=%d, ok=%v", got, ok)
	}
}

func TestPipedriveFormatValues(t *testing.T) {
	cases := []struct {
		input any
		want  string
		ok    bool
	}{{nil, "", false}, {"  ", "", false}, {[]any{"A", nil, "B"}, "A, B", true}, {true, "Sim", true}, {false, "Não", true}, {"x", "x", true}}
	for _, tc := range cases {
		got, ok := formatValue(tc.input)
		if got != tc.want || ok != tc.ok {
			t.Errorf("formatValue(%#v)=(%q,%v), want (%q,%v)", tc.input, got, ok, tc.want, tc.ok)
		}
	}
}

func TestWriteMetaNote(t *testing.T) {
	var b strings.Builder
	writeMetaNote(&b, nil)
	if b.Len() != 0 {
		t.Fatalf("empty meta wrote %q", b.String())
	}
	writeMetaNote(&b, map[string]string{"utm_campaign": "x<y", "utm_source": "ig", "foo": "bar"})
	want := "<br><b>Origem do lead</b><br>Origem: ig<br>Campanha: x&lt;y<br>"
	if b.String() != want {
		t.Fatalf("got %q want %q", b.String(), want)
	}
}
