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

func GetExperiment(repo *repository.ExperimentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		cur, past, err := repo.List(c.Request.Context(), c.Param("id"), middleware.CompanyID(c))
		if err != nil {
			experimentError(c, err)
			return
		}
		c.JSON(200, gin.H{"current": cur, "past": past})
	}
}
func CreateExperiment(repo *repository.ExperimentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		x, err := repo.Create(c.Request.Context(), c.Param("id"), middleware.CompanyID(c))
		if err != nil {
			experimentError(c, err)
			return
		}
		c.JSON(201, x)
	}
}
func StartExperiment(repo *repository.ExperimentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Split int `json:"split"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "invalid input"})
			return
		}
		if in.Split < 10 || in.Split > 90 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid experiment", "details": []string{"split: must be between 10 and 90"}})
			return
		}
		x, err := repo.Start(c.Request.Context(), c.Param("id"), middleware.CompanyID(c), in.Split)
		if err != nil {
			experimentError(c, err)
			return
		}
		c.JSON(200, x)
	}
}
func FinishExperiment(repo *repository.ExperimentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Winner string `json:"winner"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "invalid input"})
			return
		}
		if in.Winner != models.VariantA && in.Winner != models.VariantB {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid winner"})
			return
		}
		x, err := repo.Finish(c.Request.Context(), c.Param("id"), middleware.CompanyID(c), in.Winner)
		if err != nil {
			experimentError(c, err)
			return
		}
		c.JSON(200, x)
	}
}
func DiscardExperiment(repo *repository.ExperimentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := repo.Discard(c.Request.Context(), c.Param("id"), middleware.CompanyID(c)); err != nil {
			experimentError(c, err)
			return
		}
		c.Status(204)
	}
}
func experimentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(404, gin.H{"error": "experiment not found"})
	case errors.Is(err, repository.ErrNotPublished):
		c.JSON(409, gin.H{"error": "not_published"})
	case errors.Is(err, repository.ErrExperimentExists):
		c.JSON(409, gin.H{"error": "experiment_exists"})
	case errors.Is(err, repository.ErrNoChanges):
		c.JSON(409, gin.H{"error": "no_changes"})
	case errors.Is(err, repository.ErrVariantForm):
		c.JSON(409, gin.H{"error": "variant_form"})
	case errors.Is(err, repository.ErrExperimentRunning):
		c.JSON(409, gin.H{"error": "experiment_running"})
	default:
		var validation *models.ValidationError
		if errors.As(err, &validation) {
			c.JSON(422, gin.H{"error": "invalid form definition", "details": validation.Details})
			return
		}
		log.Printf("experiment: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
