package integrations

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool          *pgxpool.Pool
	Client        *http.Client
	PipedriveBase string
}
type Delivery struct {
	ID, IntegrationID, ResponseID, Kind string
	Attempts                            int
	Config, Payload                     json.RawMessage
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{Pool: pool, Client: SafeClient(), PipedriveBase: "https://api.pipedrive.com"}
}

func (s *Service) EnqueueResponse(ctx context.Context, responseID, formID string) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO integration_deliveries(integration_id,response_id) SELECT id,$2 FROM form_integrations WHERE form_id=$1 AND enabled`, formID, responseID)
	return err
}

// Start polls durable deliveries. Stop the context during server shutdown.
func (s *Service) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for ctx.Err() == nil {
				processed, err := s.ProcessOne(ctx)
				if err != nil {
					log.Printf("integration worker: %v", err)
					break
				}
				if !processed {
					break
				}
			}
		}
	}
}

// ProcessOne claims and delivers one due row. Its DB lock ends before HTTP starts.
func (s *Service) ProcessOne(ctx context.Context) (bool, error) {
	if _, err := s.Pool.Exec(ctx, `UPDATE integration_deliveries SET status='failed',last_error='resposta excluída',updated_at=now() WHERE status='pending' AND response_id IS NULL`); err != nil {
		return false, err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var d Delivery
	err = tx.QueryRow(ctx, `SELECT d.id::text,d.integration_id::text,r.id::text,i.kind,d.attempts,i.config,
		jsonb_build_object('event','response.created','form',jsonb_build_object('id',f.id,'title',fv.title),'response',jsonb_build_object('id',r.id,'version',fv.version,'submitted_at',r.submitted_at,'answers',r.answers,'meta',r.meta,'fields',(SELECT coalesce(jsonb_agg(jsonb_build_object('id',x->>'id','label',x->>'label','type',x->>'type','value',r.answers->(x->>'id')) ORDER BY ord),'[]'::jsonb) FROM jsonb_array_elements(fv.fields) WITH ORDINALITY AS field(x,ord) WHERE x->>'type' <> 'page')))
		FROM integration_deliveries d JOIN form_integrations i ON i.id=d.integration_id JOIN responses r ON r.id=d.response_id JOIN form_versions fv ON fv.id=r.version_id JOIN forms f ON f.id=fv.form_id
		WHERE d.status='pending' AND d.response_id IS NOT NULL AND d.next_attempt_at<=now() ORDER BY d.next_attempt_at,d.created_at LIMIT 1 FOR UPDATE OF d SKIP LOCKED`).Scan(&d.ID, &d.IntegrationID, &d.ResponseID, &d.Kind, &d.Attempts, &d.Config, &d.Payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	attempts, leaseUntil := claimLease(d.Attempts, time.Now())
	d.Attempts = attempts
	if _, err = tx.Exec(ctx, `UPDATE integration_deliveries SET attempts=$2,next_attempt_at=$3,updated_at=now() WHERE id=$1`, d.ID, d.Attempts, leaseUntil); err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	status, deliverErr := s.Deliver(ctx, d)
	state, errorText := deliveryOutcome(d.Attempts, deliverErr)
	var lastErr any
	if errorText != "" {
		lastErr = errorText
	}
	delay := retryDelay(d.Attempts)
	if state != "pending" {
		delay = 0
	}
	_, err = s.Pool.Exec(ctx, `UPDATE integration_deliveries SET status=$2,last_error=$3,last_status=$4,next_attempt_at=now()+$5::interval,updated_at=now() WHERE id=$1`, d.ID, state, lastErr, status, fmt.Sprintf("%f seconds", delay.Seconds()))
	if err != nil {
		return true, err
	}
	return true, nil
}

func claimLease(attempts int, now time.Time) (int, time.Time) {
	return attempts + 1, now.Add(5 * time.Minute)
}
func retryDelay(attempt int) time.Duration {
	delays := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour}
	if attempt < 1 {
		return delays[0]
	}
	if attempt > len(delays) {
		return delays[len(delays)-1]
	}
	return delays[attempt-1]
}
func deliveryStatus(attempt int, err error) string {
	if err == nil {
		return "success"
	}
	var permanent interface{ Permanent() bool }
	if attempt >= 6 || (errors.As(err, &permanent) && permanent.Permanent()) {
		return "failed"
	}
	return "pending"
}
func deliveryOutcome(attempt int, err error) (string, string) {
	if err == nil {
		return "success", ""
	}
	var warning noteWarning
	if errors.As(err, &warning) {
		return "success", "nota não criada: " + warning.Error()
	}
	return deliveryStatus(attempt, err), err.Error()
}

func (s *Service) Deliver(ctx context.Context, d Delivery) (int, error) {
	var cfg map[string]any
	if err := json.Unmarshal(d.Config, &cfg); err != nil {
		return 0, err
	}
	if d.Kind == "webhook" {
		var payload map[string]any
		_ = json.Unmarshal(d.Payload, &payload)
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, err
		}
		secret, _ := cfg["secret"].(string)
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write(raw)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprint(cfg["url"]), strings.NewReader(string(raw)))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Form-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		req.Header.Set("X-Form-Delivery", d.ID)
		return s.do(req)
	}
	if d.Kind == "pipedrive" {
		return s.deliverPipedrive(ctx, cfg, d.Payload)
	}
	return 0, errors.New("unsupported integration kind")
}

func (s *Service) pipedrive(ctx context.Context, token, method, path string, body any) (int, map[string]any, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = strings.NewReader(string(b))
	}
	apiBase := s.PipedriveBase
	if apiBase == "" {
		apiBase = "https://api.pipedrive.com"
	}
	base := strings.TrimRight(apiBase, "/") + "/api/v2/" + path
	if strings.HasPrefix(path, "../v1/") {
		base = strings.TrimRight(apiBase, "/") + "/api/v1/" + strings.TrimPrefix(path, "../v1/")
	}
	req, err := http.NewRequestWithContext(ctx, method, base, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("x-api-token", token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.Client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var result map[string]any
	_ = json.Unmarshal(raw, &result)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err := fmt.Errorf("Pipedrive returned HTTP %d", resp.StatusCode)
		if resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 400 || resp.StatusCode == 404 {
			return resp.StatusCode, nil, permanentError{err}
		}
		return resp.StatusCode, nil, err
	}
	if result["success"] == false {
		return resp.StatusCode, nil, fmt.Errorf("Pipedrive rejected request")
	}
	return resp.StatusCode, result, nil
}

type permanentError struct{ error }

func (e permanentError) Permanent() bool { return true }

type noteWarning struct{ error }

func (s *Service) deliverPipedrive(ctx context.Context, cfg map[string]any, payload json.RawMessage) (int, error) {
	token, _ := cfg["api_token"].(string)
	if token == "" {
		return 0, permanentError{errors.New("Pipedrive API token is missing")}
	}
	var p struct {
		Form struct {
			Title string `json:"title"`
		} `json:"form"`
		Response struct {
			Meta    map[string]string `json:"meta"`
			Answers map[string]any    `json:"answers"`
			Fields  []struct {
				ID, Label, Type string
				Value           any
			} `json:"fields"`
		} `json:"response"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return 0, err
	}
	values := map[string]any{}
	for _, f := range p.Response.Fields {
		values[f.ID] = f.Value
	}
	get := func(key string) string {
		id, _ := cfg[key].(string)
		if id == "" {
			return ""
		}
		value, ok := formatValue(values[id])
		if !ok {
			return ""
		}
		return value
	}
	name := get("name_field")
	if name == "" {
		return 0, permanentError{errors.New("mapped person name is empty")}
	}
	var personID any
	if email := get("email_field"); email != "" {
		status, res, err := s.pipedrive(ctx, token, http.MethodGet, "persons/search?term="+url.QueryEscape(email)+"&fields=email&exact_match=true", nil)
		if err != nil {
			return status, err
		}
		data, _ := res["data"].(map[string]any)
		items, _ := data["items"].([]any)
		if len(items) > 0 {
			item, _ := items[0].(map[string]any)
			person, _ := item["item"].(map[string]any)
			personID = person["id"]
		}
	}
	if personID == nil {
		body := map[string]any{"name": name}
		if x := get("email_field"); x != "" {
			body["emails"] = []map[string]any{{"value": x, "primary": true, "label": "work"}}
		}
		if x := get("phone_field"); x != "" {
			body["phones"] = []map[string]any{{"value": x, "primary": true, "label": "work"}}
		}
		status, res, err := s.pipedrive(ctx, token, http.MethodPost, "persons", body)
		if err != nil {
			return status, err
		}
		data, _ := res["data"].(map[string]any)
		personID = data["id"]
	}
	if personID == nil {
		return 0, errors.New("Pipedrive person response had no id")
	}
	title, _ := cfg["deal_title"].(string)
	for _, f := range p.Response.Fields {
		if value, ok := formatValue(f.Value); ok {
			title = strings.ReplaceAll(title, "{"+f.ID+"}", value)
		} else {
			title = strings.ReplaceAll(title, "{"+f.ID+"}", "")
		}
	}
	if title == "" {
		title = p.Form.Title + " response"
	}
	body := map[string]any{"title": title, "person_id": personID}
	for _, key := range []string{"pipeline_id", "stage_id"} {
		if id, ok := pipedriveID(cfg[key]); ok {
			body[key] = id
		}
	}
	status, res, err := s.pipedrive(ctx, token, http.MethodPost, "deals", body)
	if err != nil {
		return status, err
	}
	data, _ := res["data"].(map[string]any)
	dealID := data["id"]
	if dealID == nil {
		return 0, errors.New("Pipedrive deal response had no id")
	}
	var note strings.Builder
	note.WriteString("Resposta do formulário: " + html.EscapeString(p.Form.Title) + "<br>")
	for _, f := range p.Response.Fields {
		if value, ok := formatValue(f.Value); ok {
			note.WriteString(html.EscapeString(f.Label) + ": " + html.EscapeString(value) + "<br>")
		}
	}
	writeMetaNote(&note, p.Response.Meta)
	status, _, err = s.pipedrive(ctx, token, http.MethodPost, "../v1/notes", map[string]any{"deal_id": dealID, "content": note.String()})
	if err != nil {
		return status, noteWarning{err}
	}
	return status, nil
}

func formatValue(value any) (string, bool) {
	switch v := value.(type) {
	case nil:
		return "", false
	case string:
		if strings.TrimSpace(v) == "" {
			return "", false
		}
		return v, true
	case bool:
		if v {
			return "Sim", true
		}
		return "Não", true
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if part, ok := formatValue(item); ok {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, ", "), true
	default:
		out := fmt.Sprint(v)
		if out == "" || out == "<nil>" {
			return "", false
		}
		return out, true
	}
}

func pipedriveID(value any) (int64, bool) {
	var n int64
	switch v := value.(type) {
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			return 0, false
		}
		n = parsed
	case float64:
		if v != math.Trunc(v) || v >= math.MaxInt64 || v <= 0 {
			return 0, false
		}
		n = int64(v)
	case int:
		n = int64(v)
	case int64:
		n = v
	case json.Number:
		parsed, err := v.Int64()
		if err != nil {
			return 0, false
		}
		n = parsed
	default:
		return 0, false
	}
	return n, n > 0
}

func NormalizePipedriveIDs(config map[string]any) error {
	for _, key := range []string{"pipeline_id", "stage_id"} {
		value := config[key]
		if value == nil || value == "" {
			continue
		}
		id, ok := pipedriveID(value)
		if !ok {
			return fmt.Errorf("%s must be a positive integer", key)
		}
		config[key] = id
	}
	return nil
}

func (s *Service) do(req *http.Request) (int, error) {
	resp, err := s.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err := fmt.Errorf("remote returned HTTP %d", resp.StatusCode)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 408 && resp.StatusCode != 429 {
			return resp.StatusCode, permanentError{err}
		}
		return resp.StatusCode, err
	}
	return resp.StatusCode, nil
}

func SafeClient() *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	tr := &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if blocked(ip.IP) {
				return nil, fmt.Errorf("blocked webhook address %s", ip.IP)
			}
		}
		var last error
		for _, ip := range ips {
			c, e := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
			if e == nil {
				return c, nil
			}
			last = e
		}
		return nil, last
	}}
	return &http.Client{Transport: tr, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (s *Service) Pipelines(ctx context.Context, token string) (map[string]any, error) {
	status, pipes, err := s.pipedrive(ctx, token, http.MethodGet, "pipelines?limit=100", nil)
	if err != nil {
		return nil, fmt.Errorf("Pipedrive HTTP %d: %w", status, err)
	}
	data, _ := pipes["data"].([]any)
	for _, raw := range data {
		p, _ := raw.(map[string]any)
		id := p["id"]
		if id == nil {
			continue
		}
		_, stages, e := s.pipedrive(ctx, token, http.MethodGet, "stages?pipeline_id="+url.QueryEscape(fmt.Sprint(id))+"&limit=100", nil)
		if e == nil {
			p["stages"] = stages["data"]
		}
	}
	return map[string]any{"data": data}, nil
}

func blocked(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() || ip4in(ip, "100.64.0.0/10")
}
func ip4in(ip net.IP, cidr string) bool { _, n, _ := net.ParseCIDR(cidr); return n.Contains(ip) }
func ValidateWebhookURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Host == "" || u.User != nil {
		return errors.New("valid webhook URL required")
	}
	if u.Scheme != "https" && (u.Scheme != "http" || strings.ToLower(strings.TrimSpace(os.Getenv("ALLOW_HTTP_WEBHOOKS"))) != "true") {
		return errors.New("webhook URL must use HTTPS")
	}
	host := u.Hostname()
	ips, err := net.LookupIP(host)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		if blocked(ip) {
			return errors.New("webhook host resolves to a blocked address")
		}
	}
	return nil
}

// metaLabels are the traffic-source keys (models.MetaKeys) in display order.
var metaLabels = []struct{ key, label string }{
	{"utm_source", "Origem"}, {"utm_medium", "Mídia"}, {"utm_campaign", "Campanha"},
	{"utm_term", "Termo"}, {"utm_content", "Conteúdo"}, {"utm_id", "ID da campanha"},
	{"fbclid", "fbclid"}, {"gclid", "gclid"}, {"ttclid", "ttclid"}, {"referrer", "Página de referência"},
}

// writeMetaNote appends the captured traffic source, if any, to a Pipedrive note.
func writeMetaNote(note *strings.Builder, meta map[string]string) {
	first := true
	for _, m := range metaLabels {
		v := strings.TrimSpace(meta[m.key])
		if v == "" {
			continue
		}
		if first {
			note.WriteString("<br><b>Origem do lead</b><br>")
			first = false
		}
		note.WriteString(html.EscapeString(m.label) + ": " + html.EscapeString(v) + "<br>")
	}
}
