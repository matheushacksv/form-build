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
	AccountConnected bool `json:"account_connected"`
	// OwnerNextUserID is who gets the next lead when the owner mode is round_robin.
	OwnerNextUserID *int64 `json:"owner_next_user_id"`
	// OwnerNextPosition is the queue position (rr_cursor) of the next lead, for round_robin.
	OwnerNextPosition *int64 `json:"owner_next_position"`
	cursor            int64
}

func (s *Service) List(ctx context.Context, formID string) ([]PublicRecord, error) {
	rows, err := s.Pool.Query(ctx, `SELECT i.id::text,i.form_id::text,i.kind,i.enabled,i.config,i.created_at::text,i.updated_at::text,i.rr_cursor,EXISTS(SELECT 1 FROM forms f JOIN company_integrations ci ON ci.company_id=f.company_id AND ci.kind='pipedrive' WHERE f.id=i.form_id) FROM form_integrations i WHERE i.form_id=$1 ORDER BY i.created_at`, formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicRecord{}
	for rows.Next() {
		var x PublicRecord
		if err := rows.Scan(&x.ID, &x.FormID, &x.Kind, &x.Enabled, &x.Config, &x.CreatedAt, &x.UpdatedAt, &x.cursor, &x.AccountConnected); err != nil {
			return nil, err
		}
		x.scrub()
		out = append(out, x)
	}
	return out, rows.Err()
}
func (x *PublicRecord) scrub() {
	if x.Kind == "meta" {
		// The token is write-only: the editor only learns whether one is stored.
		var c map[string]any
		_ = json.Unmarshal(x.Config, &c)
		token, _ := c["access_token"].(string)
		delete(c, "access_token")
		c["has_token"] = token != ""
		x.Config, _ = json.Marshal(c)
		return
	}
	if x.Kind != "pipedrive" {
		return
	}
	var c map[string]any
	_ = json.Unmarshal(x.Config, &c)
	delete(c, "api_token")
	x.OwnerNextUserID = nextOwner(c, x.cursor)
	if x.OwnerNextUserID != nil {
		pos := x.cursor
		x.OwnerNextPosition = &pos
	}
	x.Config, _ = json.Marshal(c)
}
func (s *Service) Save(ctx context.Context, formID, id, kind string, enabled bool, raw json.RawMessage) (PublicRecord, error) {
	var x Record
	var cursor int64
	var err error
	if id == "" {
		err = s.Pool.QueryRow(ctx, `INSERT INTO form_integrations(form_id,kind,enabled,config) VALUES($1,$2,$3,$4) RETURNING id::text,form_id::text,kind,enabled,config,created_at::text,updated_at::text,rr_cursor`, formID, kind, enabled, raw).Scan(&x.ID, &x.FormID, &x.Kind, &x.Enabled, &x.Config, &x.CreatedAt, &x.UpdatedAt, &cursor)
	} else {
		err = s.Pool.QueryRow(ctx, `UPDATE form_integrations SET enabled=$4,config=$5,updated_at=now() WHERE form_id=$1 AND id=$2 AND kind=$3 RETURNING id::text,form_id::text,kind,enabled,config,created_at::text,updated_at::text,rr_cursor`, formID, id, kind, enabled, raw).Scan(&x.ID, &x.FormID, &x.Kind, &x.Enabled, &x.Config, &x.CreatedAt, &x.UpdatedAt, &cursor)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return PublicRecord{}, pgx.ErrNoRows
	}
	if err != nil {
		return PublicRecord{}, err
	}
	out := PublicRecord{Record: x, cursor: cursor}
	if kind == "pipedrive" {
		_ = s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM forms f JOIN company_integrations ci ON ci.company_id=f.company_id AND ci.kind='pipedrive' WHERE f.id=$1)`, formID).Scan(&out.AccountConnected)
	}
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

// StoredMetaToken returns the access token saved on a form's Meta Ads integration.
func (s *Service) StoredMetaToken(ctx context.Context, formID, id string) string {
	var token string
	_ = s.Pool.QueryRow(ctx, `SELECT coalesce(config->>'access_token','') FROM form_integrations WHERE form_id=$1 AND id=$2 AND kind='meta'`, formID, id).Scan(&token)
	return token
}

func (s *Service) StoredToken(ctx context.Context, id string) (string, error) {
	var token string
	err := s.Pool.QueryRow(ctx, `SELECT config->>'api_token' FROM form_integrations WHERE id=$1 AND kind='pipedrive'`, id).Scan(&token)
	return token, err
}

// PipedriveConnection exposes account connection metadata without its token.
type PipedriveConnection struct {
	Connected   bool    `json:"connected"`
	TokenLast4  *string `json:"token_last4"`
	CompanyName *string `json:"company_name"`
	UserName    *string `json:"user_name"`
	UpdatedAt   *string `json:"updated_at"`
}

func (s *Service) PipedriveConnection(ctx context.Context, companyID string) (PipedriveConnection, error) {
	var token, updated string
	// company_name/name are absent for tokens moved from forms by the migration.
	var company, name *string
	err := s.Pool.QueryRow(ctx, `SELECT coalesce(config->>'api_token',''),nullif(config->>'company_name',''),nullif(config->>'name',''),updated_at::text FROM company_integrations WHERE company_id=$1 AND kind='pipedrive'`, companyID).Scan(&token, &company, &name, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return PipedriveConnection{Connected: false}, nil
	}
	if err != nil {
		return PipedriveConnection{}, err
	}
	last4 := token
	if len(last4) > 4 {
		last4 = last4[len(last4)-4:]
	}
	return PipedriveConnection{Connected: true, TokenLast4: &last4, CompanyName: company, UserName: name, UpdatedAt: &updated}, nil
}

func (s *Service) PipedriveToken(ctx context.Context, companyID string) (string, error) {
	var token string
	err := s.Pool.QueryRow(ctx, `SELECT config->>'api_token' FROM company_integrations WHERE company_id=$1 AND kind='pipedrive'`, companyID).Scan(&token)
	return token, err
}

func (s *Service) FormOwnerPipedriveToken(ctx context.Context, formID string) string {
	var token string
	err := s.Pool.QueryRow(ctx, `SELECT ci.config->>'api_token' FROM forms f JOIN company_integrations ci ON ci.company_id=f.company_id AND ci.kind='pipedrive' WHERE f.id=$1`, formID).Scan(&token)
	if err != nil {
		return ""
	}
	return token
}

func (s *Service) SavePipedriveConnection(ctx context.Context, companyID, token, company, name string) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO company_integrations(company_id,kind,config) VALUES($1,'pipedrive',jsonb_build_object('api_token',$2::text,'company_name',$3::text,'name',$4::text)) ON CONFLICT(company_id,kind) DO UPDATE SET config=EXCLUDED.config,updated_at=now()`, companyID, token, company, name)
	return err
}

func (s *Service) DeletePipedriveConnection(ctx context.Context, companyID string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM company_integrations WHERE company_id=$1 AND kind='pipedrive'`, companyID)
	return err
}

// TestIntegration sends a sample lead. It never advances the round-robin queue:
// it uses the owner who is next without incrementing. The warning is non-empty
// when the delivery worked but skipped something.
func (s *Service) TestIntegration(ctx context.Context, id string) (int, string, error) {
	var kind string
	var cfg json.RawMessage
	var cursor int64
	var companyID string
	if err := s.Pool.QueryRow(ctx, `SELECT i.kind,i.config,i.rr_cursor,f.company_id::text FROM form_integrations i JOIN forms f ON f.id=i.form_id WHERE i.id=$1`, id).Scan(&kind, &cfg, &cursor, &companyID); err != nil {
		return 0, "", err
	}
	var c map[string]any
	_ = json.Unmarshal(cfg, &c)
	if kind == "webhook" {
		status, err := s.Test(ctx, PublicRecord{Record: Record{Kind: kind, Config: cfg}})
		return status, "", err
	}
	if kind == "meta" {
		status, err := s.testMeta(ctx, c)
		return status, "", err
	}
	token, err := s.PipedriveToken(ctx, companyID)
	if err != nil || token == "" {
		return 0, "", permanentError{errors.New("Pipedrive não conectado. Conecte em Configurações.")}
	}
	c["api_token"] = token
	var owner int64
	if mode, ids := OwnerConfig(c); mode == "single" && len(ids) > 0 {
		owner = ids[0]
	} else if next := nextOwner(c, cursor); next != nil {
		owner = *next
	}
	status, err := s.deliverPipedrive(ctx, c, samplePayload(c), owner)
	var warning warningList
	if errors.As(err, &warning) {
		return status, warning.Error(), nil
	}
	return status, "", err
}

// samplePayload builds a test lead with a sample value for each standard mapping.
func samplePayload(cfg map[string]any) json.RawMessage {
	samples := map[string][2]string{
		"person.name": {"Contato de teste", "short_text"}, "person.email": {"teste@example.com", "email"},
		"person.phone": {"+5511999999999", "phone"}, "organization.name": {"Empresa de teste", "short_text"},
		"deal.value": {"100", "number"},
	}
	answers := map[string]any{}
	fields := []map[string]any{}
	for _, m := range configMappings(cfg) {
		sample, ok := samples[m.Target]
		if !ok || strings.HasPrefix(m.FieldID, "meta.") || strings.HasPrefix(m.FieldID, "score.") {
			continue
		}
		if _, dup := answers[m.FieldID]; dup {
			continue
		}
		answers[m.FieldID] = sample[0]
		fields = append(fields, map[string]any{"id": m.FieldID, "label": m.Target, "type": sample[1], "value": sample[0]})
	}
	payload, _ := json.Marshal(map[string]any{"form": map[string]any{"id": "sample", "title": "Teste de integração"}, "response": map[string]any{"answers": answers, "fields": fields}})
	return payload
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
