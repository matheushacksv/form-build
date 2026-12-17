package handlers

import (
	"encoding/json"
	"errors"
	"form/internal/integrations"
	"form/internal/models"
	"form/internal/repository"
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
	if c.ShouldBindJSON(&in) != nil || (in.Kind != "webhook" && in.Kind != "pipedrive") {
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
	if in.Kind == "pipedrive" {
		if err := integrations.NormalizePipedriveIDs(in.Config); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		token, _ := in.Config["api_token"].(string)
		if token == "" && c.Param("iid") == "" {
			c.JSON(400, gin.H{"error": "api_token required"})
			return
		}
		if name, _ := in.Config["name_field"].(string); name == "" {
			c.JSON(400, gin.H{"error": "name_field required"})
			return
		}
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
			status, err := h.svc.TestIntegration(c, rec.ID)
			if err != nil {
				c.JSON(200, gin.H{"success": false, "status": status, "error": err.Error()})
				return
			}
			c.JSON(200, gin.H{"success": true, "status": status})
			return
		}
	}
	c.JSON(404, gin.H{"error": "integration not found"})
}

func (h *integrationHandler) Pipelines(c *gin.Context) {
	if _, ok := ownedForm(c, h.forms, "list Pipedrive pipelines"); !ok {
		return
	}
	var req struct {
		APIToken string `json:"api_token"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.APIToken == "" {
		list, err := h.svc.List(c, c.Param("id"))
		if err == nil {
			for _, item := range list {
				if item.Kind == "pipedrive" { // Stored token remains private to the service.
					// Load token through an internal query method.
					token, e := h.svc.StoredToken(c, item.ID)
					if e == nil {
						req.APIToken = token
					}
				}
			}
		}
	}
	if req.APIToken == "" {
		c.JSON(400, gin.H{"error": "api_token required"})
		return
	}
	out, err := h.svc.Pipelines(c, req.APIToken)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, out)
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
	for _, id := range []string{"url"} {
		if raw, ok := config[id].(string); ok && strings.TrimSpace(raw) == "" {
			return errors.New("required config is missing")
		}
	}
	return nil
}
