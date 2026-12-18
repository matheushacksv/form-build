package handlers

import (
	"encoding/json"
	"errors"
	"form/internal/integrations"
	"form/internal/models"
	"form/internal/repository"
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type integrationHandler struct {
	forms *repository.FormRepository
	svc   *integrations.Service
}

func RegisterIntegrations(forms *repository.FormRepository, svc *integrations.Service) *integrationHandler {
	return &integrationHandler{forms: forms, svc: svc}
}
func (h *integrationHandler) List(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "list integrations")
	if !ok {
		return
	}
	out, err := h.svc.List(c, f.ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "internal error"})
		return
	}
	c.JSON(200, gin.H{"data": out})
}

type integrationInput struct {
	Kind    string         `json:"kind"`
	Enabled *bool          `json:"enabled"`
	Config  map[string]any `json:"config"`
}

func (h *integrationHandler) Save(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "save integration")
	if !ok {
		return
	}
	var in integrationInput
	if c.ShouldBindJSON(&in) != nil || (in.Kind != "webhook" && in.Kind != "pipedrive" && in.Kind != "meta") {
		c.JSON(400, gin.H{"error": "invalid integration"})
		return
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if in.Config == nil {
		in.Config = map[string]any{}
	}
	if err := IntegrationFieldIDs(f.Fields, in.Config); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.Kind == "webhook" {
		url, _ := in.Config["url"].(string)
		if err := integrations.ValidateWebhookURL(url); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		secret, _ := in.Config["secret"].(string)
		if secret == "" {
			secret, _ = integrations.GenerateSecret()
		}
		in.Config["secret"] = secret
	}
	if in.Kind == "meta" {
		delete(in.Config, "has_token")
		if err := integrations.ValidateMetaConfig(in.Config); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		// Write-only token: a blank one keeps what is stored.
		token, _ := in.Config["access_token"].(string)
		token = strings.TrimSpace(token)
		if token == "" && c.Param("iid") != "" {
			token = h.svc.StoredMetaToken(c, f.ID, c.Param("iid"))
		}
		if token == "" || len(token) > 1000 {
			c.JSON(400, gin.H{"error": "access_token required"})
			return
		}
		in.Config["access_token"] = token
	}
	if in.Kind == "pipedrive" {
		delete(in.Config, "api_token")
		if err := integrations.NormalizePipedriveIDs(in.Config); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if _, hasMappings := in.Config["mappings"]; hasMappings {
			// New saves write mappings only.
			for _, k := range []string{"name_field", "email_field", "phone_field"} {
				delete(in.Config, k)
			}
		} else if name, _ := in.Config["name_field"].(string); name == "" {
			c.JSON(400, gin.H{"error": "person.name mapping required"})
			return
		}
		integrations.NormalizeOwner(in.Config)
	}
	raw, _ := json.Marshal(in.Config)
	rec, err := h.svc.Save(c, f.ID, c.Param("iid"), in.Kind, enabled, raw)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(404, gin.H{"error": "integration not found"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, rec)
}
func (h *integrationHandler) Delete(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "delete integration")
	if !ok {
		return
	}
	if err := h.svc.Delete(c, f.ID, c.Param("iid")); errors.Is(err, pgx.ErrNoRows) {
		c.JSON(404, gin.H{"error": "integration not found"})
		return
	} else if err != nil {
		c.JSON(500, gin.H{"error": "internal error"})
		return
	}
	c.Status(204)
}
func (h *integrationHandler) Deliveries(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "list deliveries")
	if !ok {
		return
	}
	out, err := h.svc.Deliveries(c, f.ID, c.Param("iid"))
	if err != nil {
		c.JSON(500, gin.H{"error": "internal error"})
		return
	}
	c.JSON(200, gin.H{"data": out})
}
func (h *integrationHandler) Retry(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "retry delivery")
	if !ok {
		return
	}
	err := h.svc.Retry(c, f.ID, c.Param("iid"), c.Param("did"))
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(404, gin.H{"error": "delivery not found"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "internal error"})
		return
	}
	c.Status(202)
}
func (h *integrationHandler) Test(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "test integration")
	if !ok {
		return
	}
	list, err := h.svc.List(c, f.ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "internal error"})
		return
	}
	for _, rec := range list {
		if rec.ID == c.Param("iid") {
			status, warning, err := h.svc.TestIntegration(c, rec.ID)
			if err != nil {
				c.JSON(200, gin.H{"success": false, "status": status, "error": err.Error()})
				return
			}
			out := gin.H{"success": true, "status": status}
			if warning != "" {
				out["warning"] = warning
			}
			c.JSON(200, out)
			return
		}
	}
	c.JSON(404, gin.H{"error": "integration not found"})
}

// pipedriveToken reads the optional api_token from the body, falling back to
// the stored token of the form's Pipedrive integration.
func (h *integrationHandler) pipedriveToken(c *gin.Context, formID string) string {
	return h.svc.FormOwnerPipedriveToken(c, formID)
}

func (h *integrationHandler) Pipelines(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "list Pipedrive pipelines")
	if !ok {
		return
	}
	token := h.pipedriveToken(c, f.ID)
	if token == "" {
		c.JSON(409, gin.H{"error": "pipedrive_not_connected"})
		return
	}
	out, err := h.svc.Pipelines(c, token)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, out)
}

// PipedriveFields lists the custom fields of person, deal and organization.
func (h *integrationHandler) PipedriveFields(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "list Pipedrive fields")
	if !ok {
		return
	}
	token := h.pipedriveToken(c, f.ID)
	if token == "" {
		c.JSON(409, gin.H{"error": "pipedrive_not_connected"})
		return
	}
	out, err := h.svc.CustomFields(c, token)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, out)
}

// PipedriveUsers lists active Pipedrive users for owner assignment.
func (h *integrationHandler) PipedriveUsers(c *gin.Context) {
	f, ok := ownedForm(c, h.forms, "list Pipedrive users")
	if !ok {
		return
	}
	token := h.pipedriveToken(c, f.ID)
	if token == "" {
		c.JSON(409, gin.H{"error": "pipedrive_not_connected"})
		return
	}
	out, err := h.svc.Users(c, token)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"data": out})
}

// IntegrationFieldIDs validates configured mappings against the current form fields.
func IntegrationFieldIDs(fields []models.Field, config map[string]any) error {
	valid := map[string]bool{}
	for _, f := range fields {
		valid[f.ID] = true
	}
	for _, key := range []string{"name_field", "email_field", "phone_field"} {
		if id, ok := config[key].(string); ok && id != "" && !valid[id] {
			return errors.New("field mapping does not exist")
		}
	}
	if raw, exists := config["mappings"]; exists {
		mappings, ok := raw.([]any)
		if !ok {
			return errors.New("mappings must be an array")
		}
		seen, names := map[string]bool{}, 0
		meta := map[string]bool{"score.points": true, "score.level": true}
		for _, k := range models.MetaKeys {
			meta["meta."+k] = true
		}
		for _, item := range mappings {
			m, ok := item.(map[string]any)
			if !ok {
				return errors.New("invalid mapping")
			}
			id, _ := m["field_id"].(string)
			target, _ := m["target"].(string)
			if (!valid[id] && !meta[id]) || id == "" {
				return errors.New("field mapping does not exist")
			}
			if target == "person.name" {
				names++
			}
			if seen[target] || !validMappingTarget(target) {
				return errors.New("mapping targets must be valid and unique")
			}
			seen[target] = true
		}
		if names != 1 {
			return errors.New("exactly one person.name mapping required")
		}
	}
	if raw, exists := config["owner"]; exists {
		owner, ok := raw.(map[string]any)
		if !ok {
			return errors.New("owner must be an object")
		}
		mode, _ := owner["mode"].(string)
		ids, validIDs := owner["user_ids"].([]any)
		if mode != "none" && mode != "single" && mode != "round_robin" {
			return errors.New("invalid owner mode")
		}
		if (mode == "single" && len(ids) != 1) || (mode == "round_robin" && len(ids) < 2) {
			return errors.New("invalid owner user_ids")
		}
		if mode != "none" && !validIDs {
			return errors.New("invalid owner user_ids")
		}
		unique := map[int64]bool{}
		for _, id := range ids {
			n, ok := integrations.PositiveID(id)
			if !ok {
				return errors.New("owner ids must be positive integers")
			}
			if unique[n] {
				return errors.New("owner ids must be unique")
			}
			unique[n] = true
		}
		if rawW, has := owner["weights"]; has && rawW != nil {
			if err := validateWeights(rawW, mode, len(ids)); err != nil {
				return err
			}
		}
	}
	for _, id := range []string{"url"} {
		if raw, ok := config[id].(string); ok && strings.TrimSpace(raw) == "" {
			return errors.New("required config is missing")
		}
	}
	return nil
}

func validMappingTarget(t string) bool {
	switch t {
	case "person.name", "person.email", "person.phone", "organization.name", "deal.value":
		return true
	}
	for _, p := range []string{"person.custom:", "deal.custom:", "organization.custom:"} {
		if strings.HasPrefix(t, p) && len(strings.TrimPrefix(t, p)) > 0 {
			return true
		}
	}
	return false
}

// validateWeights checks owner.weights: round_robin only, one per user, each
// > 0 with at most 2 decimals, summing to 100 (tolerance 0.01).
func validateWeights(raw any, mode string, n int) error {
	list, ok := raw.([]any)
	if mode != "round_robin" || !ok || len(list) != n {
		return errors.New("owner weights must match user_ids")
	}
	sum := 0.0
	for _, v := range list {
		f, ok := v.(float64)
		if !ok || f <= 0 || math.Abs(f*100-math.Round(f*100)) > 1e-6 {
			return errors.New("owner weights must be positive with at most 2 decimals")
		}
		sum += f
	}
	if math.Abs(sum-100) > 0.01 {
		return errors.New("owner weights must sum to 100")
	}
	return nil
}
