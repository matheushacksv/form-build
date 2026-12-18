package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// warningList reports a delivery that worked but skipped something. The
// delivery is stored as success and the text goes to last_error.
type warningList []string

func (w warningList) Error() string { return strings.Join(w, "; ") }

type mapping struct{ FieldID, Target string }

// configMappings reads "mappings"; old configs (name_field/email_field/phone_field)
// are read as mappings to person.name/email/phone.
func configMappings(cfg map[string]any) []mapping {
	var out []mapping
	if raw, ok := cfg["mappings"].([]any); ok {
		for _, item := range raw {
			m, _ := item.(map[string]any)
			id, _ := m["field_id"].(string)
			target, _ := m["target"].(string)
			if id != "" && target != "" {
				out = append(out, mapping{id, target})
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, p := range [][2]string{{"name_field", "person.name"}, {"email_field", "person.email"}, {"phone_field", "person.phone"}} {
		if id, _ := cfg[p[0]].(string); id != "" {
			out = append(out, mapping{id, p[1]})
		}
	}
	return out
}

// OwnerConfig returns the owner mode and user ids of a Pipedrive config.
func OwnerConfig(cfg map[string]any) (string, []int64) {
	owner, _ := cfg["owner"].(map[string]any)
	mode, _ := owner["mode"].(string)
	var ids []int64
	switch list := owner["user_ids"].(type) {
	case []any:
		for _, v := range list {
			if id, ok := pipedriveID(v); ok {
				ids = append(ids, id)
			}
		}
	case []int64:
		ids = list
	}
	if mode != "single" && mode != "round_robin" {
		return "none", nil
	}
	return mode, ids
}

// OwnerWeights returns owner.weights when it is a list matching the user ids, else nil (equal split).
func OwnerWeights(cfg map[string]any) []float64 {
	owner, _ := cfg["owner"].(map[string]any)
	var out []float64
	switch list := owner["weights"].(type) {
	case []any:
		for _, v := range list {
			f, ok := v.(float64)
			if !ok {
				return nil
			}
			out = append(out, f)
		}
	case []float64:
		out = list
	}
	_, ids := OwnerConfig(cfg)
	if len(out) != len(ids) {
		return nil
	}
	return out
}

// NormalizeOwner stores owner.user_ids as int64 and drops them (and weights) for mode none.
func NormalizeOwner(cfg map[string]any) {
	owner, ok := cfg["owner"].(map[string]any)
	if !ok {
		return
	}
	mode, ids := OwnerConfig(cfg)
	if mode == "none" {
		cfg["owner"] = map[string]any{"mode": "none", "user_ids": []int64{}}
		return
	}
	owner["user_ids"] = ids
	if mode != "round_robin" {
		delete(owner, "weights")
		return
	}
	if w := OwnerWeights(cfg); w != nil {
		owner["weights"] = w
	} else {
		delete(owner, "weights")
	}
}

// weightedCycle is the smooth weighted round-robin schedule (nginx algorithm).
// Weights are scaled by 100, rounded and divided by their GCD; the result has
// one entry (an index into weights) per slot of the cycle. No weights (or
// invalid ones) means an equal split of n users.
func weightedCycle(weights []float64, n int) []int {
	if n <= 0 {
		return nil
	}
	shares := make([]int, n)
	valid := len(weights) == n
	g := 0
	for i := range shares {
		shares[i] = 1
		if valid {
			shares[i] = int(math.Round(weights[i] * 100))
			if shares[i] <= 0 {
				valid = false
			}
		}
	}
	if !valid {
		for i := range shares {
			shares[i] = 1
		}
	}
	for _, v := range shares {
		a, b := g, v
		for b != 0 {
			a, b = b, a%b
		}
		g = a
	}
	total := 0
	for i := range shares {
		shares[i] /= g
		total += shares[i]
	}
	current := make([]int, n)
	cycle := make([]int, 0, total)
	for range total {
		best := 0
		for i := range current {
			current[i] += shares[i]
			if current[i] > current[best] {
				best = i
			}
		}
		current[best] -= total
		cycle = append(cycle, best)
	}
	return cycle
}

// pickOwner is the round-robin choice: the cycle slot cursor % L of the weighted schedule.
func pickOwner(ids []int64, weights []float64, cursor int64) int64 {
	if len(ids) == 0 || cursor < 0 {
		return 0
	}
	cycle := weightedCycle(weights, len(ids))
	return ids[cycle[cursor%int64(len(cycle))]]
}

// nextOwner is who gets the next lead for round_robin, following the weighted schedule.
func nextOwner(cfg map[string]any, cursor int64) *int64 {
	mode, ids := OwnerConfig(cfg)
	if mode != "round_robin" || len(ids) == 0 {
		return nil
	}
	id := pickOwner(ids, OwnerWeights(cfg), cursor)
	return &id
}

// assignOwner picks the owner on the first attempt and stores it, so retries
// reuse it. It runs in the claim transaction: the cursor only moves when the
// choice is saved.
func (s *Service) assignOwner(ctx context.Context, tx pgx.Tx, d *Delivery) error {
	if d.Kind != "pipedrive" || d.AssignedOwner != nil {
		return nil
	}
	var cfg map[string]any
	if err := json.Unmarshal(d.Config, &cfg); err != nil {
		return nil
	}
	mode, ids := OwnerConfig(cfg)
	var id int64
	switch {
	case mode == "single" && len(ids) > 0:
		id = ids[0]
	case mode == "round_robin" && len(ids) > 0:
		var cursor int64
		if err := tx.QueryRow(ctx, `UPDATE form_integrations SET rr_cursor = rr_cursor + 1 WHERE id=$1 RETURNING rr_cursor - 1`, d.IntegrationID).Scan(&cursor); err != nil {
			return err
		}
		id = pickOwner(ids, OwnerWeights(cfg), cursor)
	default:
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_deliveries SET assigned_owner_id=$2 WHERE id=$1`, d.ID, id); err != nil {
		return err
	}
	d.AssignedOwner = &id
	return nil
}

// Pipedrive field metadata -------------------------------------------------

type PipedriveOption struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type PipedriveField struct {
	Key       string            `json:"key"`
	Name      string            `json:"name"`
	FieldType string            `json:"field_type"`
	Options   []PipedriveOption `json:"options,omitempty"`
	custom    bool
}

var fieldEndpoints = map[string]string{"person": "personFields", "deal": "dealFields", "organization": "organizationFields"}

// fieldsOf lists every field of one entity (person, deal, organization).
// Uses the v1 field endpoints: they expose key, name, field_type, options and
// edit_flag (true for custom fields).
func (s *Service) fieldsOf(ctx context.Context, token, entity string) ([]PipedriveField, error) {
	var out []PipedriveField
	start := 0
	for page := 0; page < 10; page++ {
		status, res, err := s.pipedrive(ctx, token, http.MethodGet, fmt.Sprintf("../v1/%s?limit=500&start=%d", fieldEndpoints[entity], start), nil)
		if err != nil {
			return nil, fmt.Errorf("Pipedrive HTTP %d: %w", status, err)
		}
		data, _ := res["data"].([]any)
		for _, raw := range data {
			m, _ := raw.(map[string]any)
			f := PipedriveField{custom: m["edit_flag"] == true}
			f.Key, _ = m["key"].(string)
			f.Name, _ = m["name"].(string)
			f.FieldType, _ = m["field_type"].(string)
			if opts, ok := m["options"].([]any); ok {
				for _, o := range opts {
					om, _ := o.(map[string]any)
					id, ok := pipedriveID(om["id"])
					label, _ := om["label"].(string)
					if ok {
						f.Options = append(f.Options, PipedriveOption{ID: id, Label: label})
					}
				}
			}
			if f.Key != "" {
				out = append(out, f)
			}
		}
		more := false
		if extra, ok := res["additional_data"].(map[string]any); ok {
			if pg, ok := extra["pagination"].(map[string]any); ok && pg["more_items_in_collection"] == true {
				more = true
				if next, ok := pg["next_start"].(float64); ok {
					start = int(next)
				} else {
					more = false
				}
			}
		}
		if !more {
			break
		}
	}
	return out, nil
}

// CustomFields returns the writable custom fields of person, deal and organization.
func (s *Service) CustomFields(ctx context.Context, token string) (map[string][]PipedriveField, error) {
	out := map[string][]PipedriveField{}
	for _, entity := range []string{"person", "deal", "organization"} {
		list, err := s.fieldsOf(ctx, token, entity)
		if err != nil {
			return nil, err
		}
		custom := []PipedriveField{}
		for _, f := range list {
			if f.custom {
				custom = append(custom, f)
			}
		}
		out[entity] = custom
	}
	return out, nil
}

type PipedriveUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Users lists active Pipedrive users.
func (s *Service) Users(ctx context.Context, token string) ([]PipedriveUser, error) {
	status, res, err := s.pipedrive(ctx, token, http.MethodGet, "../v1/users", nil)
	if err != nil {
		return nil, fmt.Errorf("Pipedrive HTTP %d: %w", status, err)
	}
	out := []PipedriveUser{}
	data, _ := res["data"].([]any)
	for _, raw := range data {
		m, _ := raw.(map[string]any)
		if m["active_flag"] == false {
			continue
		}
		id, ok := pipedriveID(m["id"])
		if !ok {
			continue
		}
		u := PipedriveUser{ID: id}
		u.Name, _ = m["name"].(string)
		u.Email, _ = m["email"].(string)
		out = append(out, u)
	}
	return out, nil
}

// Value conversion ----------------------------------------------------------

// parseNumber accepts "1.234,56", "1234,56", "1234.56", "R$ 10" and JSON numbers.
func parseNumber(value any) (float64, bool) {
	var f float64
	switch v := value.(type) {
	case float64:
		f = v
	case int:
		f = float64(v)
	case int64:
		f = float64(v)
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return 0, false
		}
		f = parsed
	case string:
		s := strings.TrimSpace(strings.NewReplacer("R$", "", "\u00a0", "", " ", "").Replace(v))
		if s == "" {
			return 0, false
		}
		dot, comma := strings.LastIndex(s, "."), strings.LastIndex(s, ",")
		switch {
		case dot >= 0 && comma >= 0:
			if comma > dot { // 1.234,56
				s = strings.ReplaceAll(s, ".", "")
				s = strings.Replace(s, ",", ".", 1)
			} else { // 1,234.56
				s = strings.ReplaceAll(s, ",", "")
			}
		case comma >= 0:
			if strings.Count(s, ",") > 1 {
				s = strings.ReplaceAll(s, ",", "")
			} else {
				s = strings.Replace(s, ",", ".", 1)
			}
		case strings.Count(s, ".") > 1:
			s = strings.ReplaceAll(s, ".", "")
		}
		parsed, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, false
		}
		f = parsed
	default:
		return 0, false
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func answerItems(value any) []string {
	var out []string
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			out = append(out, answerItems(item)...)
		}
	default:
		if s, ok := formatValue(v); ok {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func findOption(opts []PipedriveOption, answer string) (int64, bool) {
	answer = strings.TrimSpace(answer)
	for _, o := range opts {
		if strings.EqualFold(strings.TrimSpace(o.Label), answer) {
			return o.ID, true
		}
	}
	return 0, false
}

// convertValue turns a form answer into the value Pipedrive expects for the
// field. A non-empty reason means "skip", and the delivery gets a warning.
func convertValue(f PipedriveField, answer any) (any, string) {
	switch f.FieldType {
	case "double", "monetary", "int":
		n, ok := parseNumber(answer)
		if !ok {
			return nil, "valor não é um número"
		}
		if f.FieldType == "int" {
			if n != math.Trunc(n) {
				return nil, "valor não é um número inteiro"
			}
			return int64(n), ""
		}
		if f.FieldType == "monetary" {
			return map[string]any{"value": n, "currency": "BRL"}, ""
		}
		return n, ""
	case "enum":
		items := answerItems(answer)
		if len(items) == 0 {
			return nil, "resposta vazia"
		}
		if id, ok := findOption(f.Options, items[0]); ok {
			return id, ""
		}
		return nil, "resposta não corresponde a nenhuma opção"
	case "set":
		ids := []int64{}
		for _, item := range answerItems(answer) {
			if id, ok := findOption(f.Options, item); ok {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return nil, "resposta não corresponde a nenhuma opção"
		}
		return ids, ""
	case "date":
		items := answerItems(answer)
		if len(items) == 0 {
			return nil, "resposta vazia"
		}
		if _, err := time.Parse("2006-01-02", items[0]); err != nil {
			return nil, "data fora do formato AAAA-MM-DD"
		}
		return items[0], ""
	case "varchar", "varchar_auto", "text", "phone", "":
		text, ok := formatValue(answer)
		if !ok {
			return nil, "resposta vazia"
		}
		return text, ""
	}
	return nil, "tipo de campo do Pipedrive não suportado (" + f.FieldType + ")"
}

// Delivery ------------------------------------------------------------------

func (s *Service) findID(ctx context.Context, token, path string) (any, int, error) {
	status, res, err := s.pipedrive(ctx, token, http.MethodGet, path, nil)
	if err != nil {
		return nil, status, err
	}
	data, _ := res["data"].(map[string]any)
	items, _ := data["items"].([]any)
	if len(items) > 0 {
		item, _ := items[0].(map[string]any)
		found, _ := item["item"].(map[string]any)
		return found["id"], status, nil
	}
	return nil, status, nil
}

// deliverPipedrive creates (or finds) organization and person, then the deal and a note.
// owner is the Pipedrive user id for the deal and any new person/organization; 0 keeps the default.
func (s *Service) deliverPipedrive(ctx context.Context, cfg map[string]any, payload json.RawMessage, owner int64) (int, error) {
	token, _ := cfg["api_token"].(string)
	if token == "" {
		return 0, permanentError{errors.New("Pipedrive API token is missing")}
	}
	var p struct {
		Form struct {
			Title string `json:"title"`
		} `json:"form"`
		Response struct {
			Meta       map[string]string `json:"meta"`
			Answers    map[string]any    `json:"answers"`
			Score      *int              `json:"score"`
			ScoreLevel string            `json:"score_level"`
			Fields     []struct {
				ID, Label, Type string
				Value           any
			} `json:"fields"`
		} `json:"response"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return 0, err
	}
	values, labels := map[string]any{}, map[string]string{}
	for _, f := range p.Response.Fields {
		values[f.ID] = f.Value
		labels[f.ID] = f.Label
	}
	for k, v := range p.Response.Meta {
		values["meta."+k] = v
		labels["meta."+k] = k
	}
	if p.Response.Score != nil {
		values["score.points"] = *p.Response.Score
		labels["score.points"] = "Pontuação"
		level := map[string]string{"hot": "Quente", "warm": "Morno", "cold": "Frio"}[p.Response.ScoreLevel]
		values["score.level"] = level
		labels["score.level"] = "Classificação"
	}

	// Resolve mapped answers. Nothing is created before this succeeds.
	var warnings []string
	std := map[string]string{}
	type customItem struct {
		key string
		raw any
		src string
	}
	custom := map[string][]customItem{}
	var dealValue any
	for _, m := range configMappings(cfg) {
		raw := values[m.FieldID]
		text, has := formatValue(raw)
		if !has {
			continue
		}
		label := labels[m.FieldID]
		if label == "" {
			label = m.FieldID
		}
		switch {
		case m.Target == "deal.value":
			if n, ok := parseNumber(raw); ok {
				dealValue = n
			} else {
				warnings = append(warnings, fmt.Sprintf("campo %q ignorado: valor do negócio não é um número", label))
			}
		case strings.Contains(m.Target, ".custom:"):
			entity, key, _ := strings.Cut(m.Target, ".custom:")
			if _, known := fieldEndpoints[entity]; known && key != "" {
				custom[entity] = append(custom[entity], customItem{key, raw, label})
			}
		default:
			std[m.Target] = text
		}
	}
	name := std["person.name"]
	if name == "" {
		return 0, permanentError{errors.New("mapped person name is empty")}
	}
	customValues := map[string]map[string]any{"person": {}, "deal": {}, "organization": {}}
	for entity, items := range custom {
		meta, err := s.fieldsOf(ctx, token, entity)
		if err != nil {
			return 0, err
		}
		byKey := map[string]PipedriveField{}
		for _, f := range meta {
			byKey[f.Key] = f
		}
		for _, it := range items {
			f, ok := byKey[it.key]
			if !ok {
				warnings = append(warnings, fmt.Sprintf("campo %q ignorado: campo do Pipedrive não encontrado", it.src))
				continue
			}
			v, reason := convertValue(f, it.raw)
			if reason != "" {
				warnings = append(warnings, fmt.Sprintf("campo %q ignorado: %s", it.src, reason))
				continue
			}
			customValues[entity][it.key] = v
		}
	}
	withOwner := func(body map[string]any) {
		if owner > 0 {
			body["owner_id"] = owner
		}
	}

	var orgID any
	if orgName := std["organization.name"]; orgName != "" {
		id, status, err := s.findID(ctx, token, "organizations/search?term="+url.QueryEscape(orgName)+"&fields=name&exact_match=true")
		if err != nil {
			return status, err
		}
		if id == nil {
			body := map[string]any{"name": orgName}
			withOwner(body)
			if len(customValues["organization"]) > 0 {
				body["custom_fields"] = customValues["organization"]
			}
			status, res, err := s.pipedrive(ctx, token, http.MethodPost, "organizations", body)
			if err != nil {
				return status, err
			}
			data, _ := res["data"].(map[string]any)
			id = data["id"]
		}
		if id == nil {
			return 0, errors.New("Pipedrive organization response had no id")
		}
		orgID = id
	}

	var personID any
	if email := std["person.email"]; email != "" {
		id, status, err := s.findID(ctx, token, "persons/search?term="+url.QueryEscape(email)+"&fields=email&exact_match=true")
		if err != nil {
			return status, err
		}
		personID = id
	}
	if personID == nil {
		body := map[string]any{"name": name}
		if x := std["person.email"]; x != "" {
			body["emails"] = []map[string]any{{"value": x, "primary": true, "label": "work"}}
		}
		if x := std["person.phone"]; x != "" {
			body["phones"] = []map[string]any{{"value": x, "primary": true, "label": "work"}}
		}
		withOwner(body)
		if orgID != nil {
			body["org_id"] = orgID
		}
		if len(customValues["person"]) > 0 {
			body["custom_fields"] = customValues["person"]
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
	withOwner(body)
	if orgID != nil {
		body["org_id"] = orgID
	}
	if dealValue != nil {
		body["value"] = dealValue
	}
	if len(customValues["deal"]) > 0 {
		body["custom_fields"] = customValues["deal"]
	}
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
	// The deal exists: from here on a failure is a warning, never a retry.
	s.saveCreated(ctx, dealID, personID)
	var note strings.Builder
	note.WriteString("Resposta do formulário: " + html.EscapeString(p.Form.Title) + "<br>")
	for _, f := range p.Response.Fields {
		if value, ok := formatValue(f.Value); ok {
			note.WriteString(html.EscapeString(f.Label) + ": " + html.EscapeString(value) + "<br>")
		}
	}
	if p.Response.Score != nil {
		level := map[string]string{"hot": "Quente", "warm": "Morno", "cold": "Frio"}[p.Response.ScoreLevel]
		note.WriteString(fmt.Sprintf("Pontuação: %d (%s)<br>", *p.Response.Score, html.EscapeString(level)))
	}
	writeMetaNote(&note, p.Response.Meta)
	status, _, err = s.pipedrive(ctx, token, http.MethodPost, "../v1/notes", map[string]any{"deal_id": dealID, "content": note.String()})
	if err != nil {
		warnings = append(warnings, "nota não criada: "+err.Error())
	}
	if len(warnings) > 0 {
		return status, warningList(warnings)
	}
	return status, nil
}
