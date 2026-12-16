package handlers

import (
	"errors"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxResponseBodyBytes = 1 << 20 // 1 MiB

type responseRequest struct {
	Answers map[string]any `json:"answers" binding:"required"`
}

// SubmitResponse stores a public submission to a published form.
func SubmitResponse(forms *repository.FormRepository, responses *repository.ResponseRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		form, err := forms.GetPublished(ctx, c.Param("id"))
		if err != nil {
			respondFormError(c, "submit response", err)
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxResponseBodyBytes)
		var req responseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}

		cleaned, errs := models.ValidateAnswers(form.Fields, req.Answers)
		if len(errs) > 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid answers", "details": errs})
			return
		}

		resp := &models.Response{FormID: form.ID, Answers: cleaned}
		if err := responses.Create(ctx, resp); err != nil {
			respondResponseError(c, "create response", err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": resp.ID, "submitted_at": resp.SubmittedAt})
	}
}

// ownedForm checks the form belongs to the caller, writing 404 otherwise.
func ownedForm(c *gin.Context, forms *repository.FormRepository, op string) (*models.Form, bool) {
	form, err := forms.Get(c.Request.Context(), c.Param("id"), middleware.UserID(c))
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
		form, ok := ownedForm(c, forms, "list responses")
		if !ok {
			return
		}
		list, err := responses.ListByForm(c.Request.Context(), form.ID, limit, offset)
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
