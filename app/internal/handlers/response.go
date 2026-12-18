package handlers

import (
	"context"
	"errors"
	"form/internal/booking"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const maxResponseBodyBytes = 1 << 20 // 1 MiB

type responseRequest struct {
	Answers map[string]any `json:"answers" binding:"required"`
	// Version the respondent loaded. Optional; when set it must be the live
	// version, otherwise 409 so the client reloads the updated form.
	Version int `json:"version"`
	// Meta is optional traffic-source data; sanitized, never fails the submission.
	Meta any `json:"meta"`
	// Tracking is Meta Pixel matching data (event_id, fbp, fbc, page URL); sent only by
	// forms with a Pixel. Sanitized, never fails the submission.
	Tracking   any    `json:"tracking"`
	Experiment string `json:"experiment"`
}

// SubmitResponse stores a public submission to a published form.
func SubmitResponse(forms *repository.FormRepository, responses *repository.ResponseRepository, bookings *booking.Service, enqueue ...func(context.Context, string, string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxResponseBodyBytes)
		var req responseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		live, variant, err := forms.GetSubmissionVersion(ctx, c.Param("id"), req.Version, req.Experiment)
		if err != nil {
			respondFormError(c, "submit response", err)
			return
		}
		if req.Version != 0 && req.Version != live.Version {
			c.JSON(http.StatusConflict, gin.H{"error": "form was updated", "version": live.Version})
			return
		}

		cleaned, errs := models.ValidateAnswers(live.Fields, req.Answers)
		if len(errs) > 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid answers", "details": errs})
			return
		}

		resp := &models.Response{FormID: live.FormID, VersionID: live.ID, Answers: cleaned, Meta: models.SanitizeMeta(req.Meta),
			Tracking: models.SanitizeTracking(req.Tracking, c.ClientIP(), c.Request.UserAgent())}
		if variant != nil {
			id := req.Experiment
			resp.ExperimentID = &id
			resp.Variant = variant
		}
		resp.Score = models.ComputeScore(live.Settings.Scoring, live.Fields, cleaned)
		if err := responses.Create(ctx, resp); err != nil {
			respondResponseError(c, "create response", err)
			return
		}
		if len(enqueue) > 0 && enqueue[0] != nil {
			if err := enqueue[0](ctx, resp.ID, resp.FormID); err != nil {
				log.Printf("enqueue integration delivery: %v", err)
			}
		}
		out := gin.H{"id": resp.ID, "version": live.Version, "submitted_at": resp.SubmittedAt}
		if bookings != nil {
			if token := bookings.Offer(ctx, live, cleaned, resp.Score, resp.ID); token != "" {
				out["booking_token"] = token
			}
		}
		c.JSON(http.StatusCreated, out)
	}
}

// ownedForm checks the form belongs to the caller, writing 404 otherwise.
func ownedForm(c *gin.Context, forms *repository.FormRepository, op string) (*models.Form, bool) {
	form, err := forms.Get(c.Request.Context(), c.Param("id"), middleware.CompanyID(c))
	if err != nil {
		respondFormError(c, op, err)
		return nil, false
	}
	return form, true
}

func ListResponses(forms *repository.FormRepository, responses *repository.ResponseRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}
		version, err := strconv.Atoi(c.DefaultQuery("version", "0"))
		if err != nil || version < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "version must be a positive integer"})
			return
		}
		form, ok := ownedForm(c, forms, "list responses")
		if !ok {
			return
		}
		list, err := responses.ListByForm(c.Request.Context(), form.ID, version, limit, offset)
		if err != nil {
			respondResponseError(c, "list responses", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": list, "limit": limit, "offset": offset})
	}
}

func GetResponse(forms *repository.FormRepository, responses *repository.ResponseRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, ok := ownedForm(c, forms, "get response")
		if !ok {
			return
		}
		resp, err := responses.Get(c.Request.Context(), form.ID, c.Param("responseId"))
		if err != nil {
			respondResponseError(c, "get response", err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func DeleteResponse(forms *repository.FormRepository, responses *repository.ResponseRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, ok := ownedForm(c, forms, "delete response")
		if !ok {
			return
		}
		if err := responses.Delete(c.Request.Context(), form.ID, c.Param("responseId")); err != nil {
			respondResponseError(c, "delete response", err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func respondResponseError(c *gin.Context, op string, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "response not found"})
		return
	}
	log.Printf("%s: %v", op, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
}
