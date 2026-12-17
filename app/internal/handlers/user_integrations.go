package handlers

import (
	"form/internal/integrations"
	"form/internal/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func PipedriveConnection(svc *integrations.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		out, err := svc.PipedriveConnection(c, middleware.CompanyID(c))
		if err != nil {
			c.JSON(500, gin.H{"error": "internal error"})
			return
		}
		c.JSON(200, out)
	}
}

func SavePipedriveConnection(svc *integrations.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			APIToken string `json:"api_token"`
		}
		if c.ShouldBindJSON(&in) != nil || in.APIToken == "" {
			c.JSON(400, gin.H{"error": "invalid_token"})
			return
		}
		status, company, name, err := svc.ValidatePipedriveToken(c, in.APIToken)
		if err != nil {
			if status == http.StatusUnauthorized || status == http.StatusForbidden {
				c.JSON(400, gin.H{"error": "invalid_token"})
				return
			}
			c.JSON(502, gin.H{"error": "pipedrive_unavailable"})
			return
		}
		if err := svc.SavePipedriveConnection(c, middleware.CompanyID(c), in.APIToken, company, name); err != nil {
			c.JSON(500, gin.H{"error": "internal error"})
			return
		}
		out, err := svc.PipedriveConnection(c, middleware.CompanyID(c))
		if err != nil {
			c.JSON(500, gin.H{"error": "internal error"})
			return
		}
		c.JSON(200, out)
	}
}

func DeletePipedriveConnection(svc *integrations.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := svc.DeletePipedriveConnection(c, middleware.CompanyID(c)); err != nil {
			c.JSON(500, gin.H{"error": "internal error"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
