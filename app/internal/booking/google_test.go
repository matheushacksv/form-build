package booking

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeGoogle serves the token endpoint, freeBusy and the Meet API.
type fakeGoogle struct {
	*httptest.Server
	mu        sync.Mutex
	tokens    int
	claims    []map[string]any
	busy      string // JSON of the calendar entry for the asked email
	rooms     int
	key       *rsa.PublicKey
	badSig    bool
	tokenFail bool
}

func newFakeGoogle(t *testing.T) (*fakeGoogle, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeGoogle{key: &key.PublicKey, busy: `{"busy":[]}`}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		parts := strings.Split(r.PostForm.Get("assertion"), ".")
		f.mu.Lock()
		defer f.mu.Unlock()
		f.tokens++
		if f.tokenFail || len(parts) != 3 || r.PostForm.Get("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
			http.Error(w, "nope", http.StatusBadRequest)
			return
		}
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		if rsa.VerifyPKCS1v15(f.key, crypto.SHA256, sum[:], sig) != nil {
			f.badSig = true
		}
		raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
		var claims map[string]any
		_ = json.Unmarshal(raw, &claims)
		f.claims = append(f.claims, claims)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-" + claims["sub"].(string) + "-" + claims["scope"].(string), "expires_in": 3600})
	})
	mux.HandleFunc("/calendar/v3/freeBusy", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Items []struct{ ID string } `json:"items"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer tok-") || len(body.Items) != 1 {
			http.Error(w, "bad", http.StatusUnauthorized)
			return
		}
		f.mu.Lock()
		cal := f.busy
		f.mu.Unlock()
		if cal == "" {
			_, _ = w.Write([]byte(`{"calendars":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"calendars":{"` + body.Items[0].ID + `":` + cal + `}}`))
	})
	mux.HandleFunc("/v2/spaces", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.rooms++
		f.mu.Unlock()
		_, _ = w.Write([]byte(`{"meetingUri":"https://meet.google.com/abc-defg-hij"}`))
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f, key
}

func keyJSON(t *testing.T, key *rsa.PrivateKey, tokenURI string) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	raw, _ := json.Marshal(map[string]string{"client_email": "svc@example.iam.gserviceaccount.com", "private_key": string(pemKey), "token_uri": tokenURI})
	return string(raw)
}

func (f *fakeGoogle) client(t *testing.T, key *rsa.PrivateKey, companies ...string) *Google {
	t.Helper()
	g, err := NewGoogle(keyJSON(t, key, f.URL+"/token"), companies)
	if err != nil {
		t.Fatal(err)
	}
	g.CalendarBase, g.MeetBase = f.URL, f.URL
	return g
}

func TestGoogleTokenExchangeAndCache(t *testing.T) {
	f, key := newFakeGoogle(t)
	g := f.client(t, key, "c1")
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	g.now = func() time.Time { return now }
	ctx := context.Background()
	from, to := now, now.Add(48*time.Hour)

	for range 3 {
		if _, err := g.Busy(ctx, "c1", "ana@x.com", from, to); err != nil {
			t.Fatal(err)
		}
	}
	if f.tokens != 1 {
		t.Fatalf("token exchanges = %d, want 1 (cached)", f.tokens)
	}
	if f.badSig {
		t.Fatal("JWT signature did not verify")
	}
	c := f.claims[0]
	if c["iss"] != "svc@example.iam.gserviceaccount.com" || c["sub"] != "ana@x.com" || c["scope"] != scopeCalendar || c["aud"] != f.URL+"/token" {
		t.Fatalf("claims = %v", c)
	}
	// One scope per token, and one token per user.
	if _, err := g.CreateRoom(ctx, "c1", "ana@x.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Busy(ctx, "c1", "bia@x.com", from, to); err != nil {
		t.Fatal(err)
	}
	if f.tokens != 3 || f.claims[1]["scope"] != scopeMeet {
		t.Fatalf("tokens = %d, claims = %v", f.tokens, f.claims)
	}
	// Close to expiry the token is fetched again.
	now = now.Add(3550 * time.Second)
	if _, err := g.Busy(ctx, "c1", "ana@x.com", from, to); err != nil {
		t.Fatal(err)
	}
	if f.tokens != 4 {
		t.Fatalf("tokens = %d, want 4 after expiry", f.tokens)
	}
}

func TestGoogleBusyParsesIntervals(t *testing.T) {
	f, key := newFakeGoogle(t)
	f.busy = `{"busy":[{"start":"2026-12-21T12:00:00Z","end":"2026-12-21T13:00:00Z"}]}`
	got, err := f.client(t, key, "c1").Busy(context.Background(), "c1", "ana@x.com", time.Now(), time.Now().Add(time.Hour))
	if err != nil || len(got) != 1 || !got[0].End.Equal(time.Date(2026, 12, 21, 13, 0, 0, 0, time.UTC)) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestGoogleFreeBusyErrorsAreNeverFree(t *testing.T) {
	f, key := newFakeGoogle(t)
	g := f.client(t, key, "c1")
	f.busy = `{"errors":[{"domain":"global","reason":"notFound"}],"busy":[]}`
	if _, err := g.Busy(context.Background(), "c1", "ana@x.com", time.Now(), time.Now().Add(time.Hour)); err == nil {
		t.Fatal("a calendar with errors must be an error")
	}
	// The calendar missing from the answer is not free either.
	f.busy = "" // the answer has no entry for the calendar
	if _, err := g.Busy(context.Background(), "c1", "ana@x.com", time.Now(), time.Now().Add(time.Hour)); err == nil {
		t.Fatal("a missing calendar must be an error")
	}
}

func TestGoogleOnlyAllowedCompanies(t *testing.T) {
	f, key := newFakeGoogle(t)
	g := f.client(t, key, "c1")
	ctx := context.Background()
	if _, err := g.Busy(ctx, "other", "ana@x.com", time.Now(), time.Now().Add(time.Hour)); !errors.Is(err, ErrGoogleNotAllowed) {
		t.Fatalf("err = %v", err)
	}
	if _, err := g.CreateRoom(ctx, "other", "ana@x.com"); !errors.Is(err, ErrGoogleNotAllowed) {
		t.Fatalf("err = %v", err)
	}
	if f.tokens != 0 || f.rooms != 0 {
		t.Fatalf("a company outside the allowlist reached Google: tokens=%d rooms=%d", f.tokens, f.rooms)
	}
	// Empty list means nobody.
	none, err := NewGoogle(keyJSON(t, key, f.URL+"/token"), nil)
	if err != nil || none.Allowed("c1") || none.Allowed("") {
		t.Fatalf("empty allowlist: %v %v", err, none.Allowed("c1"))
	}
	var off *Google
	if off.Allowed("c1") {
		t.Fatal("nil Google must be off")
	}
}

func TestGoogleRoomAndTokenFailure(t *testing.T) {
	f, key := newFakeGoogle(t)
	g := f.client(t, key, "c1")
	url, err := g.CreateRoom(context.Background(), "c1", "ana@x.com")
	if err != nil || url != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("%q %v", url, err)
	}
	f.tokenFail = true
	g.tokens = map[string]cachedToken{}
	_, err = g.CreateRoom(context.Background(), "c1", "ana@x.com")
	if err == nil || strings.Contains(err.Error(), "BEGIN") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewGoogleKeyFormats(t *testing.T) {
	_, key := newFakeGoogle(t)
	raw := keyJSON(t, key, "https://oauth2.example/token")
	if g, err := NewGoogle("  ", nil); g != nil || err != nil {
		t.Fatalf("empty key must turn Google off: %v %v", g, err)
	}
	if _, err := NewGoogle(raw, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGoogle(base64.StdEncoding.EncodeToString([]byte(raw)), nil); err != nil {
		t.Fatalf("base64: %v", err)
	}
	for _, bad := range []string{"not base64 !!", `{"client_email":"a"}`, base64.StdEncoding.EncodeToString([]byte("{}"))} {
		if _, err := NewGoogle(bad, nil); err == nil {
			t.Fatalf("%q accepted", bad)
		} else if strings.Contains(err.Error(), bad) {
			t.Fatal("the error repeats the key")
		}
	}
}
