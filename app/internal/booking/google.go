package booking

import (
	"bytes"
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
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	scopeCalendar = "https://www.googleapis.com/auth/calendar"
	scopeMeet     = "https://www.googleapis.com/auth/meetings.space.created"
)

// ErrGoogleNotAllowed is returned for a company that is not in the allowlist.
var ErrGoogleNotAllowed = errors.New("google is not enabled for this company")

type serviceAccount struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// Google reads calendars and creates Meet rooms by acting as a Workspace user (domain-wide
// delegation). Delegation can impersonate anyone in the Workspace, so only companies in the
// allowlist may use it; token() is the one place that enforces it. Neither the key nor the
// tokens are ever logged.
type Google struct {
	// CalendarBase and MeetBase are the API roots; tests point them elsewhere.
	CalendarBase string
	MeetBase     string
	HTTP         *http.Client

	account serviceAccount
	key     *rsa.PrivateKey
	allowed map[string]bool

	mu     sync.Mutex
	tokens map[string]cachedToken
	now    func() time.Time
}

type cachedToken struct {
	value   string
	expires time.Time
}

// NewGoogle reads the key (JSON, or base64 of the JSON). An empty key returns nil: Google is off.
func NewGoogle(rawKey string, companies []string) (*Google, error) {
	rawKey = strings.TrimSpace(rawKey)
	if rawKey == "" {
		return nil, nil
	}
	data := []byte(rawKey)
	if !strings.HasPrefix(rawKey, "{") {
		dec, err := base64.StdEncoding.DecodeString(rawKey)
		if err != nil {
			dec, err = base64.RawStdEncoding.DecodeString(rawKey)
		}
		if err != nil {
			return nil, errors.New("GOOGLE_SERVICE_ACCOUNT is neither JSON nor base64 of JSON")
		}
		data = dec
	}
	g := &Google{
		CalendarBase: "https://www.googleapis.com",
		MeetBase:     "https://meet.googleapis.com",
		HTTP:         &http.Client{Timeout: 10 * time.Second},
		allowed:      map[string]bool{},
		tokens:       map[string]cachedToken{},
		now:          time.Now,
	}
	if err := json.Unmarshal(data, &g.account); err != nil {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT is not a valid service account key")
	}
	if g.account.TokenURI == "" {
		g.account.TokenURI = "https://oauth2.googleapis.com/token"
	}
	block, _ := pem.Decode([]byte(g.account.PrivateKey))
	if g.account.ClientEmail == "" || block == nil {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT needs client_email and private_key")
	}
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rk, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("GOOGLE_SERVICE_ACCOUNT private_key is not RSA")
		}
		g.key = rk
	} else if rk, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		g.key = rk
	} else {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT private_key cannot be read")
	}
	for _, id := range companies {
		g.allowed[id] = true
	}
	return g, nil
}

// Allowed tells whether the company may use Google. Safe on a nil Google.
func (g *Google) Allowed(companyID string) bool {
	return g != nil && g.allowed[companyID]
}

// token returns an access token that acts as email for one scope, cached until shortly
// before it expires. One scope per token: Google denies the whole token when a single
// scope is missing from the delegation, and Calendar must not stop because Meet is not
// released yet (or the other way around).
func (g *Google) token(ctx context.Context, companyID, email, scope string) (string, error) {
	if !g.Allowed(companyID) {
		return "", ErrGoogleNotAllowed
	}
	cacheKey := email + "\x00" + scope
	g.mu.Lock()
	t, ok := g.tokens[cacheKey]
	g.mu.Unlock()
	if ok && g.now().Before(t.expires) {
		return t.value, nil
	}
	assertion, err := g.signJWT(email, scope)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.account.TokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	body, status, err := g.send(req)
	if err != nil {
		return "", fmt.Errorf("google token: %w", err)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if status != http.StatusOK || json.Unmarshal(body, &out) != nil || out.AccessToken == "" {
		return "", fmt.Errorf("google token: HTTP %d", status)
	}
	// Renew a minute early so a token never expires mid-request.
	g.mu.Lock()
	g.tokens[cacheKey] = cachedToken{out.AccessToken, g.now().Add(time.Duration(out.ExpiresIn)*time.Second - time.Minute)}
	g.mu.Unlock()
	return out.AccessToken, nil
}

func (g *Google) signJWT(subject, scope string) (string, error) {
	enc := base64.RawURLEncoding.EncodeToString
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	now := g.now()
	claims, _ := json.Marshal(map[string]any{
		"iss": g.account.ClientEmail, "sub": subject, "scope": scope, "aud": g.account.TokenURI,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})
	signing := enc(header) + "." + enc(claims)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, g.key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signing + "." + enc(sig), nil
}

func (g *Google) send(req *http.Request) ([]byte, int, error) {
	resp, err := g.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return body, resp.StatusCode, nil
}

func (g *Google) post(ctx context.Context, companyID, email, scope, endpoint string, payload any) ([]byte, error) {
	token, err := g.token(ctx, companyID, email, scope)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	body, status, err := g.send(req)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("google HTTP %d", status)
	}
	return body, nil
}

// Busy is the busy time of the primary calendar of email, which holds what Pipedrive
// cannot see (events created straight in Google).
func (g *Google) Busy(ctx context.Context, companyID, email string, from, to time.Time) ([]Interval, error) {
	body, err := g.post(ctx, companyID, email, scopeCalendar, strings.TrimRight(g.CalendarBase, "/")+"/calendar/v3/freeBusy",
		map[string]any{"timeMin": from.Format(time.RFC3339), "timeMax": to.Format(time.RFC3339), "items": []map[string]string{{"id": email}}})
	if err != nil {
		return nil, err
	}
	var out struct {
		Calendars map[string]struct {
			Errors []json.RawMessage `json:"errors"`
			Busy   []struct {
				Start time.Time `json:"start"`
				End   time.Time `json:"end"`
			} `json:"busy"`
		} `json:"calendars"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("freeBusy %s: %w", email, err)
	}
	cal, ok := out.Calendars[email]
	// An unreadable calendar answers 200 with `errors` and an empty `busy`. Reading that as
	// free would offer the whole calendar of someone we cannot see.
	if !ok || len(cal.Errors) > 0 {
		return nil, fmt.Errorf("freeBusy %s: calendar not readable", email)
	}
	busy := make([]Interval, 0, len(cal.Busy))
	for _, b := range cal.Busy {
		busy = append(busy, Interval{b.Start, b.End})
	}
	return busy, nil
}

// CreateRoom makes a Meet room owned by email, with no calendar event: the event comes
// from the Pipedrive calendar sync, and a second one would duplicate the meeting.
func (g *Google) CreateRoom(ctx context.Context, companyID, email string) (string, error) {
	body, err := g.post(ctx, companyID, email, scopeMeet, strings.TrimRight(g.MeetBase, "/")+"/v2/spaces", map[string]any{})
	if err != nil {
		return "", err
	}
	var out struct {
		MeetingURI string `json:"meetingUri"`
	}
	if json.Unmarshal(body, &out) != nil || out.MeetingURI == "" {
		return "", errors.New("meet: no meeting link in the answer")
	}
	return out.MeetingURI, nil
}
