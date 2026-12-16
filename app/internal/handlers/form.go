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

const maxFormBodyBytes = 1 << 20 // 1 MiB

// formRequest is the body for both create (POST) and full replace (PUT).
type formRequest struct {
	Title       string         `json:"title" binding:"required,max=200"`
	Description string         `json:"description" binding:"max=2000"`
	Fields      []models.Field `json:"fields"`
}

// bindForm parses and validates the body, writing 400/422 on failure.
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
	if errs := models.ValidateFields(req.Fields); len(errs) > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid form definition", "details": errs})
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

		form := &models.Form{
			OwnerID:     middleware.UserID(c),
			Title:       req.Title,
			Description: req.Description,
			Fields:      req.Fields,
		}
		if err := repo.Create(c.Request.Context(), form); err != nil {
			respondFormError(c, "create form", err)
			return
		}
		c.JSON(http.StatusCreated, form)
	}
}

func ListForms(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}

		forms, err := repo.ListByOwner(c.Request.Context(), middleware.UserID(c), limit, offset)
		if err != nil {
			respondFormError(c, "list forms", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": forms, "limit": limit, "offset": offset})
	}
}

func GetForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := repo.Get(c.Request.Context(), c.Param("id"), middleware.UserID(c))
		if err != nil {
			respondFormError(c, "get form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

func UpdateForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindForm(c)
		if !ok {
			return
		}

		form := &models.Form{
			ID:          c.Param("id"),
			OwnerID:     middleware.UserID(c),
			Title:       req.Title,
			Description: req.Description,
			Fields:      req.Fields,
		}
		if err := repo.Update(c.Request.Context(), form); err != nil {
			respondFormError(c, "update form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

func PublishForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, ownerID := c.Request.Context(), middleware.UserID(c)
		form, err := repo.Get(ctx, c.Param("id"), ownerID)
		if err != nil {
			respondFormError(c, "publish form", err)
			return
		}
		if form.Status == models.FormPublished {
			c.JSON(http.StatusConflict, gin.H{"error": "form is already published"})
			return
		}
		if len(form.Fields) == 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "form has no fields"})
			return
		}
		form, err = repo.SetStatus(ctx, form.ID, ownerID, models.FormPublished)
		if err != nil {
			respondFormError(c, "publish form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

func CloseForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, ownerID := c.Request.Context(), middleware.UserID(c)
		form, err := repo.Get(ctx, c.Param("id"), ownerID)
		if err != nil {
			respondFormError(c, "close form", err)
			return
		}
		if form.Status != models.FormPublished {
			c.JSON(http.StatusConflict, gin.H{"error": "only published forms can be closed"})
			return
		}
		form, err = repo.SetStatus(ctx, form.ID, ownerID, models.FormClosed)
		if err != nil {
			respondFormError(c, "close form", err)
			return
		}
		c.JSON(http.StatusOK, form)
	}
}

// GetPublicForm serves a published form without authentication.
func GetPublicForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := repo.GetPublished(c.Request.Context(), c.Param("id"))
		if err != nil {
			respondFormError(c, "get public form", err)
			return
		}
		c.JSON(http.StatusOK, models.PublicForm{
			ID:          form.ID,
			Title:       form.Title,
			Description: form.Description,
			Fields:      form.Fields,
		})
	}
}

func DeleteForm(repo *repository.FormRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := repo.Delete(c.Request.Context(), c.Param("id"), middleware.UserID(c)); err != nil {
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
	if errors.Is(err, repository.ErrFormNotEditable) {
		c.JSON(http.StatusConflict, gin.H{"error": "only draft forms can be edited"})
		return
	}
	log.Printf("%s: %v", op, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
}
