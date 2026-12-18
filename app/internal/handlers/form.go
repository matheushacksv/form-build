package handlers

import (
	"errors"
	"fmt"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxFormBodyBytes = 1 << 20 // 1 MiB

// formRequest is the body for both create (POST) and full replace (PUT).
type formRequest struct {
	// Title may be empty while drafting; ValidateForm requires it to publish.
	Title       string                 `json:"title" binding:"max=200"`
	Description string                 `json:"description" binding:"max=2000"`
	Fields      []models.Field         `json:"fields"`
	Ending      models.Ending          `json:"ending"`
	Theme       models.Theme           `json:"theme"`
	Welcome     models.Welcome         `json:"welcome"`
	Settings    models.Settings        `json:"settings"`
	Endings     []models.EndingVariant `json:"endings"`
}

// bindForm parses the body, writing 400/422 on failure. Only hard limits are
// enforced here: drafts may be incomplete, and Publish runs the full validation.
func bindForm(c *gin.Context) (*formRequest, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxFormBodyBytes)

	var req formRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return nil, false
	}
	if req.Fields == nil {
		req.Fields = []models.Field{}
	}
	if req.Endings == nil {
		req.Endings = []models.EndingVariant{}
	}
	if len(req.Endings) > models.MaxEndingVariants {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid form definition",
			"details": []string{fmt.Sprintf("endings: at most %d endings allowed", models.MaxEndingVariants)}})
		return nil, false
	}
	if len(req.Fields) > models.MaxFields {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid form definition",
			"details": []string{fmt.Sprintf("fields: at most %d fields allowed", models.MaxFields)}})
		return nil, false
	}
	return &req, true
}

func CreateForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindForm(c)
		if !ok {
			return
		}

		uid := middleware.UserID(c)
		form := &models.Form{
			OwnerID:     &uid,
			CompanyID:   middleware.CompanyID(c),
			Title:       req.Title,
			Description: req.Description,
			Fields:      req.Fields,
			Ending:      req.Ending,
			Theme:       req.Theme,
			Welcome:     req.Welcome,
			Settings:    req.Settings,
			Endings:     req.Endings,
		}
		if err := repo.Create(c.Request.Context(), form); err != nil {
			respondFormError(c, "create form", err)
			return
		}
		form.CheckProblems()
		c.JSON(http.StatusCreated, form)
	}
}

func ListForms(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}

		forms, err := repo.ListByCompany(c.Request.Context(), middleware.CompanyID(c), limit, offset)
		if err != nil {
			respondFormError(c, "list forms", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": forms, "limit": limit, "offset": offset})
	}
}

func GetForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := repo.Get(c.Request.Context(), c.Param("id"), middleware.CompanyID(c))
		if err != nil {
			respondFormError(c, "get form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

// UpdateForm saves the working copy. Respondents keep seeing the published
// version until the owner publishes again.
func UpdateForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindForm(c)
		if !ok {
			return
		}

		form, err := repo.Update(c.Request.Context(), &models.Form{
			ID:          c.Param("id"),
			CompanyID:   middleware.CompanyID(c),
			Title:       req.Title,
			Description: req.Description,
			Fields:      req.Fields,
			Ending:      req.Ending,
			Theme:       req.Theme,
			Welcome:     req.Welcome,
			Settings:    req.Settings,
			Endings:     req.Endings,
		})
		if err != nil {
			respondFormError(c, "update form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

// PublishForm freezes the working copy as a new version (when it changed) and
// makes the form accept responses.
func PublishForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := repo.Publish(c.Request.Context(), c.Param("id"), middleware.CompanyID(c))
		if err != nil {
			respondFormError(c, "publish form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

func CloseForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := repo.Close(c.Request.Context(), c.Param("id"), middleware.CompanyID(c))
		if err != nil {
			respondFormError(c, "close form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

// ListFormVersions returns every published version with its fields and response count.
func ListFormVersions(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		if _, err := repo.Get(ctx, c.Param("id"), middleware.CompanyID(c)); err != nil {
			respondFormError(c, "list versions", err)
			return
		}
		versions, err := repo.ListVersions(ctx, c.Param("id"))
		if err != nil {
			respondFormError(c, "list versions", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": versions})
	}
}

// GetPublicForm serves the latest published version without authentication.
func GetPublicForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		v, experiment, err := repo.GetPublicVersion(c.Request.Context(), c.Param("id"), c.Query("ab"), nil)
		if err != nil {
			respondFormError(c, "get public form", err)
			return
		}
		pixelID, eventName := repo.MetaPixel(c.Request.Context(), v.FormID)
		c.JSON(http.StatusOK, models.PublicForm{
			MetaPixelID:   pixelID,
			MetaEventName: eventName,
			ID:            v.FormID,
			Version:       v.Version,
			Title:         v.Title,
			Description:   v.Description,
			Fields:        v.Fields,
			Ending:        v.Ending,
			Theme:         v.Theme,
			Welcome:       v.Welcome,
			Settings:      v.Settings,
			Endings:       v.Endings,
			Experiment:    experiment,
		})
	}
}

// DuplicateForm copies the working copy of an owned form into a new draft.
func DuplicateForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := repo.Duplicate(c.Request.Context(), c.Param("id"), middleware.CompanyID(c), middleware.UserID(c))
		if err != nil {
			respondFormError(c, "duplicate form", err)
			return
		}
		c.JSON(http.StatusCreated, form)
	}
}

func DeleteForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := repo.Delete(c.Request.Context(), c.Param("id"), middleware.CompanyID(c)); err != nil {
			respondFormError(c, "delete form", err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// respondFormError maps repository errors. Forms owned by someone else are
// reported as 404 so their existence is not revealed.
func respondFormError(c *gin.Context, op string, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "form not found"})
		return
	}
	var invalid *models.ValidationError
	if errors.As(err, &invalid) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid form definition", "details": invalid.Details})
		return
	}
	switch {
	case errors.Is(err, repository.ErrFormEmpty):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "form has no fields"})
		return
	case errors.Is(err, repository.ErrNothingToPublish):
		c.JSON(http.StatusConflict, gin.H{"error": "form is already published with no changes"})
		return
	case errors.Is(err, repository.ErrInvalidState):
		c.JSON(http.StatusConflict, gin.H{"error": "only published forms can be closed"})
		return
	case errors.Is(err, repository.ErrVariantForm):
		c.JSON(http.StatusConflict, gin.H{"error": "variant_form"})
		return
	case errors.Is(err, repository.ErrExperimentRunning):
		c.JSON(http.StatusConflict, gin.H{"error": "experiment_running"})
		return
	}
	log.Printf("%s: %v", op, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
}
