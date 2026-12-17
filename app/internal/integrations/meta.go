package integrations

// Meta Ads: sends each response as a conversion to the Meta Conversions API (CAPI).
//
// The public page fires the same event through the Pixel with the same event_id, so
// Meta counts the lead once (deduplication) while the server copy still arrives when
// the browser blocks the Pixel. Matching follows Meta's rules: e-mail, phone and name
// are normalized and SHA-256 hashed here; IP, user agent and the _fbp/_fbc cookies go
// in clear. A different normalization (e.g. "Joao@X.com" vs "joao@x.com") silently
// produces a hash that matches nobody, so it lives in one place: metaHash.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// MetaAPIVersion is the Graph API version used for the Conversions API.
// Override with META_API_VERSION when Meta retires it (versions last about two years).
var MetaAPIVersion = envOr("META_API_VERSION", "v23.0")

// MetaEventNames are the standard events a form can report.
var MetaEventNames = []string{"Lead", "CompleteRegistration", "SubmitApplication", "Contact", "Schedule"}

var (
	pixelIDPattern  = regexp.MustCompile(`^[0-9]{5,20}$`)
	testCodePattern = regexp.MustCompile(`^[A-Za-z0-9]{1,40}$`)
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// ValidateMetaConfig checks a Meta Ads config; the token is checked by the caller,
// which may keep the stored one.
func ValidateMetaConfig(cfg map[string]any) error {
	pixel, _ := cfg["pixel_id"].(string)
	if !pixelIDPattern.MatchString(pixel) {
		return errors.New("pixel_id must be the numeric Pixel ID")
	}
	event, _ := cfg["event_name"].(string)
	if event == "" {
		cfg["event_name"] = "Lead"
	} else if !contains(MetaEventNames, event) {
		return errors.New("invalid event_name")
	}
	if code, _ := cfg["test_event_code"].(string); code != "" && !testCodePattern.MatchString(code) {
		return errors.New("invalid test_event_code")
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// metaHash is SHA-256 of the trimmed, lowercased value ("" stays "").
func metaHash(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

// metaPhoneHash hashes digits only, country code included: "+55 (11) 99999-8888"
// and "5511999998888" are the same person.
func metaPhoneHash(v string) string {
	var b strings.Builder
	for _, r := range v {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return metaHash(b.String())
}

type metaPayload struct {
	Form struct {
		Title string `json:"title"`
	} `json:"form"`
	Response struct {
		ID          string            `json:"id"`
		SubmittedAt time.Time         `json:"submitted_at"`
		Meta        map[string]string `json:"meta"`
		Fields      []struct {
			ID    string `json:"id"`
			Type  string `json:"type"`
			Value any    `json:"value"`
		} `json:"fields"`
	} `json:"response"`
}

// buildMetaEvent turns a delivery payload into one Conversions API event.
func buildMetaEvent(cfg map[string]any, payload json.RawMessage, tracking map[string]string, now time.Time) (map[string]any, error) {
	var p metaPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	nameField, _ := cfg["name_field"].(string)
	var email, phone, name string
	for _, f := range p.Response.Fields {
		v, ok := f.Value.(string)
		if !ok || strings.TrimSpace(v) == "" {
			continue
		}
		switch {
		case f.Type == "email" && email == "":
			email = v
		case f.Type == "phone" && phone == "":
			phone = v
		case nameField != "" && f.ID == nameField:
			name = v
		}
	}
	first, last, _ := strings.Cut(strings.Join(strings.Fields(name), " "), " ")

	user := map[string]any{}
	set := func(k, v string) {
		if v != "" {
			user[k] = v
		}
	}
	set("em", metaHash(email))
	set("ph", metaPhoneHash(phone))
	set("fn", metaHash(first))
	set("ln", metaHash(last))
	set("external_id", metaHash(p.Response.ID))
	set("client_ip_address", tracking["client_ip"])
	set("client_user_agent", tracking["client_user_agent"])
	set("fbp", tracking["fbp"])
	fbc := tracking["fbc"]
	if fbc == "" && p.Response.Meta["fbclid"] != "" {
		// Cookie missing (Pixel blocked) but the ad click id came in the URL.
		fbc = fmt.Sprintf("fb.1.%d.%s", p.Response.SubmittedAt.UnixMilli(), p.Response.Meta["fbclid"])
	}
	set("fbc", fbc)

	eventID := tracking["event_id"]
	if eventID == "" {
		eventID = p.Response.ID
	}
	eventTime := p.Response.SubmittedAt
	if eventTime.IsZero() {
		eventTime = now
	}
	eventName, _ := cfg["event_name"].(string)
	if eventName == "" {
		eventName = "Lead"
	}
	event := map[string]any{
		"event_name":    eventName,
		"event_time":    eventTime.Unix(),
		"event_id":      eventID,
		"action_source": "website",
		"user_data":     user,
	}
	if url := tracking["event_source_url"]; url != "" {
		event["event_source_url"] = url
	}
	if p.Form.Title != "" {
		event["custom_data"] = map[string]any{"content_name": p.Form.Title}
	}
	return event, nil
}

func (s *Service) metaBase() string {
	if s.MetaBase != "" {
		return s.MetaBase
	}
	return "https://graph.facebook.com"
}

// sendMeta posts events to the Pixel. The token goes in the body, never in the URL,
// so transport errors (which quote the URL) cannot leak it into the delivery log.
func (s *Service) sendMeta(ctx context.Context, cfg map[string]any, events []map[string]any, testCode string) (int, error) {
	pixel, _ := cfg["pixel_id"].(string)
	token, _ := cfg["access_token"].(string)
	if pixel == "" || token == "" {
		return 0, permanentError{errors.New("Meta Ads sem Pixel ID ou token de acesso.")}
	}
	body := map[string]any{"data": events, "access_token": token}
	if testCode != "" {
		body["test_event_code"] = testCode
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	url := fmt.Sprintf("%s/%s/%s/events", s.metaBase(), MetaAPIVersion, pixel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.Client.Do(req)
	if err != nil {
		return 0, errors.New(strings.ReplaceAll(err.Error(), token, "***"))
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp.StatusCode, nil
	}
	var e struct {
		Error struct {
			Message      string `json:"message"`
			ErrorUserMsg string `json:"error_user_msg"`
		} `json:"error"`
	}
	_ = json.Unmarshal(data, &e)
	msg := e.Error.ErrorUserMsg
	if msg == "" {
		msg = e.Error.Message
	}
	err = fmt.Errorf("meta returned HTTP %d: %s", resp.StatusCode, strings.ReplaceAll(msg, token, "***"))
	// Bad token, pixel or payload will not fix itself; 429 and 5xx are retried.
	if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 408 && resp.StatusCode != 429 {
		return resp.StatusCode, permanentError{err}
	}
	return resp.StatusCode, err
}

func (s *Service) deliverMeta(ctx context.Context, cfg map[string]any, d Delivery) (int, error) {
	tracking := map[string]string{}
	if len(d.Tracking) > 0 {
		_ = json.Unmarshal(d.Tracking, &tracking)
	}
	event, err := buildMetaEvent(cfg, d.Payload, tracking, time.Now())
	if err != nil {
		return 0, permanentError{err}
	}
	// test_event_code only applies to the "Enviar teste" button: real leads always
	// count, even if a test code was left in the config.
	return s.sendMeta(ctx, cfg, []map[string]any{event}, "")
}

// testMeta sends a sample lead under the config's test event code, so it shows only
// in Events Manager > Test events and never counts as a conversion.
func (s *Service) testMeta(ctx context.Context, cfg map[string]any) (int, error) {
	code, _ := cfg["test_event_code"].(string)
	if code == "" {
		return 0, permanentError{errors.New("Preencha o código de teste do Gerenciador de Eventos para enviar um teste.")}
	}
	now := time.Now()
	payload, _ := json.Marshal(map[string]any{
		"form": map[string]any{"title": "Teste de integração"},
		"response": map[string]any{
			"id": fmt.Sprintf("test-%d", now.UnixNano()), "submitted_at": now,
			"fields": []map[string]any{
				{"id": "email", "type": "email", "value": "teste@example.com"},
				{"id": "phone", "type": "phone", "value": "+5511999999999"},
			},
		},
	})
	// Website events need a user agent; the sample uses a fixed one.
	event, err := buildMetaEvent(cfg, payload, map[string]string{"client_user_agent": "Mozilla/5.0 (teste do formulário)"}, now)
	if err != nil {
		return 0, err
	}
	return s.sendMeta(ctx, cfg, []map[string]any{event}, code)
}
