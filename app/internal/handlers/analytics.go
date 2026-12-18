package handlers

import (
	"form/internal/models"
	"form/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxEventBodyBytes = 2 << 10 // 2 KiB

// TrackEvent records an anonymous funnel event for a published form.
// It stores no IP or user agent.
func TrackEvent(forms *repository.FormRepository, analytics *repository.AnalyticsRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		live, err := forms.GetLiveVersion(ctx, c.Param("id"), 0)
		if err != nil {
			respondFormError(c, "track event", err)
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxEventBodyBytes)
		var req struct {
			SessionID  string `json:"session_id"`
			Kind       string `json:"kind"`
			StepKey    string `json:"step_key"`
			Experiment string `json:"experiment"`
			Variant    string `json:"variant"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		ev := models.FormEvent{SessionID: req.SessionID, Kind: req.Kind, StepKey: req.StepKey}
		if ev.Validate() != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		if err := analytics.RecordExperimentEvent(ctx, live.FormID, ev, req.Experiment, req.Variant); err != nil {
			log.Printf("track event: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// GetAnalytics returns the owner's funnel for ?days=7|30|90 (default 30).
func GetAnalytics(forms *repository.FormRepository, analytics *repository.AnalyticsRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		days, ok := models.AnalyticsDays(c.Query("days"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "days must be 7, 30 or 90"})
			return
		}
		form, ok := ownedForm(c, forms, "get analytics")
		if !ok {
			return
		}
		out, err := analytics.Funnel(c.Request.Context(), form.ID, days)
		if err != nil {
			log.Printf("get analytics: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		c.JSON(http.StatusOK, out)
	}
}
