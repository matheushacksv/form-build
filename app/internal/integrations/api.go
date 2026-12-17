package integrations

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Record struct {
	ID        string          `json:"id"`
	FormID    string          `json:"form_id"`
	Kind      string          `json:"kind"`
	Enabled   bool            `json:"enabled"`
	Config    json.RawMessage `json:"config"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}
type PublicRecord struct {
	Record
	APITokenSet   bool   `json:"api_token_set,omitempty"`
	APITokenLast4 string `json:"api_token_last4,omitempty"`
}

func (s *Service) List(ctx context.Context, formID string) ([]PublicRecord, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id::text,form_id::text,kind,enabled,config,created_at::text,updated_at::text FROM form_integrations WHERE form_id=$1 ORDER BY created_at`, formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicRecord{}
	for rows.Next() {
		var x PublicRecord
		if err := rows.Scan(&x.ID, &x.FormID, &x.Kind, &x.Enabled, &x.Config, &x.CreatedAt, &x.UpdatedAt); err != nil {
			return nil, err
		}
		x.scrub()
		out = append(out, x)
	}
	return out, rows.Err()
}
func (x *PublicRecord) scrub() {
	if x.Kind != "pipedrive" {
		return
	}
	var c map[string]any
	_ = json.Unmarshal(x.Config, &c)
	if t, ok := c["api_token"].(string); ok && t != "" {
		x.APITokenSet = true
		if len(t) > 4 {
			x.APITokenLast4 = t[len(t)-4:]
		} else {
			x.APITokenLast4 = t
		}
	}
	delete(c, "api_token")
	x.Config, _ = json.Marshal(c)
}
func (s *Service) Save(ctx context.Context, formID, id, kind string, enabled bool, raw json.RawMessage) (PublicRecord, error) {
	var x Record
	var err error
	if id == "" {
		err = s.Pool.QueryRow(ctx, `INSERT INTO form_integrations(form_id,kind,enabled,config) VALUES($1,$2,$3,$4) RETURNING id::text,form_id::text,kind,enabled,config,created_at::text,updated_at::text`, formID, kind, enabled, raw).Scan(&x.ID, &x.FormID, &x.Kind, &x.Enabled, &x.Config, &x.CreatedAt, &x.UpdatedAt)
	} else {
		err = s.Pool.QueryRow(ctx, `UPDATE form_integrations SET enabled=$4,config=CASE WHEN kind='pipedrive' AND coalesce($5::jsonb->>'api_token','')='' THEN jsonb_set($5::jsonb,'{api_token}',to_jsonb(config->>'api_token')) ELSE $5::jsonb END,updated_at=now() WHERE form_id=$1 AND id=$2 AND kind=$3 RETURNING id::text,form_id::text,kind,enabled,config,created_at::text,updated_at::text`, formID, id, kind, enabled, raw).Scan(&x.ID, &x.FormID, &x.Kind, &x.Enabled, &x.Config, &x.CreatedAt, &x.UpdatedAt)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return PublicRecord{}, pgx.ErrNoRows
	}
	if err != nil {
		return PublicRecord{}, err
	}
	out := PublicRecord{Record: x}
	out.scrub()
	return out, nil
}
func (s *Service) Delete(ctx context.Context, formID, id string) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM form_integrations WHERE form_id=$1 AND id=$2`, formID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
func (s *Service) StoredToken(ctx context.Context, id string) (string, error) {
	var token string
	err := s.Pool.QueryRow(ctx, `SELECT config->>'api_token' FROM form_integrations WHERE id=$1 AND kind='pipedrive'`, id).Scan(&token)
	return token, err
}
func (s *Service) TestIntegration(ctx context.Context, id string) (int, error) {
	var kind string
	var cfg json.RawMessage
	if err := s.Pool.QueryRow(ctx, `SELECT kind,config FROM form_integrations WHERE id=$1`, id).Scan(&kind, &cfg); err != nil {
		return 0, err
	}
	var c map[string]any
	_ = json.Unmarshal(cfg, &c)
	if kind == "webhook" {
		return s.Test(ctx, PublicRecord{Record: Record{Kind: kind, Config: cfg}})
	}
	name, _ := c["name_field"].(string)
	email, _ := c["email_field"].(string)
	phone, _ := c["phone_field"].(string)
	answers := map[string]any{name: "Contato de teste"}
	if email != "" {
		answers[email] = "teste@example.com"
	}
	if phone != "" {
		answers[phone] = "+5511999999999"
	}
	fields := []map[string]any{{"id": name, "label": "Nome", "type": "short_text", "value": "Contato de teste"}}
	if email != "" {
		fields = append(fields, map[string]any{"id": email, "label": "E-mail", "type": "email", "value": "teste@example.com"})
	}
	if phone != "" {
		fields = append(fields, map[string]any{"id": phone, "label": "Telefone", "type": "phone", "value": "+5511999999999"})
	}
	payload, _ := json.Marshal(map[string]any{"form": map[string]any{"id": "sample", "title": "Teste de integração"}, "response": map[string]any{"answers": answers, "fields": fields}})
	return s.deliverPipedrive(ctx, c, payload)
}
func (s *Service) Deliveries(ctx context.Context, formID, id string) ([]map[string]any, error) {
	rows, err := s.Pool.Query(ctx, `SELECT d.id::text,d.status,d.attempts,d.next_attempt_at,d.last_error,d.last_status,d.created_at,d.updated_at FROM integration_deliveries d JOIN form_integrations i ON i.id=d.integration_id WHERE i.form_id=$1 AND i.id=$2 ORDER BY d.created_at DESC LIMIT 50`, formID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, status string
		var attempts int
		var next, created, updated any
		var lastErr *string
		var lastStatus *int
		if err := rows.Scan(&id, &status, &attempts, &next, &lastErr, &lastStatus, &created, &updated); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "status": status, "attempts": attempts, "next_attempt_at": next, "last_error": lastErr, "last_status": lastStatus, "created_at": created, "updated_at": updated})
	}
	return out, rows.Err()
}
func (s *Service) Retry(ctx context.Context, formID, integrationID, deliveryID string) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE integration_deliveries d SET status='pending',attempts=0,next_attempt_at=now(),last_error=NULL,last_status=NULL,updated_at=now() FROM form_integrations i WHERE d.integration_id=i.id AND i.form_id=$1 AND i.id=$2 AND d.id=$3`, formID, integrationID, deliveryID)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func GenerateSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func ValidatePipedriveEndpoint(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" || u.Host == "" || u.User != nil {
		return errors.New("invalid Pipedrive endpoint")
	}
	if blockedHost(u.Hostname()) {
		return errors.New("blocked endpoint")
	}
	return nil
}
func blockedHost(host string) bool {
	ips, err := net.LookupIP(host)
	if err != nil {
		return true
	}
	for _, ip := range ips {
		if blocked(ip) {
			return true
		}
	}
	return false
}

func (s *Service) Test(ctx context.Context, rec PublicRecord) (int, error) {
	var c map[string]any
	_ = json.Unmarshal(rec.Config, &c)
	payload := []byte(`{"event":"response.created","form":{"id":"sample","title":"Teste"},"response":{"id":"sample","version":1,"submitted_at":"2026-01-01T00:00:00Z","answers":{},"meta":{"utm_source":"teste"},"fields":[]}}`)
	if rec.Kind == "webhook" {
		mac := hmac.New(sha256.New, []byte(fmt.Sprint(c["secret"])))
		_, _ = mac.Write(payload)
		req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprint(c["url"]), strings.NewReader(string(payload)))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Form-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		req.Header.Set("X-Form-Delivery", "test")
		return s.do(req)
	}
	return 0, errors.New("Pipedrive test not configured")
}
