package handlers

import (
	"form/internal/auth"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"strings"

	"github.com/gin-gonic/gin"
)

func RegisterTeam(r *gin.Engine, requireAuth gin.HandlerFunc, repo *repository.UserRepository, tm *auth.TokenManager) {
	team := r.Group("/team", requireAuth)
	team.GET("", func(c *gin.Context) {
		t, err := repo.Team(c.Request.Context(), middleware.CompanyID(c), middleware.IsAdmin(c))
		if err != nil {
			respondRepoError(c, "team", err)
			return
		}
		c.JSON(200, t)
	})
	team.Use(middleware.RequireAdmin)
	team.PATCH("", func(c *gin.Context) {
		var in struct {
			Name string `json:"name" binding:"required,max=120"`
		}
		if c.ShouldBindJSON(&in) != nil || strings.TrimSpace(in.Name) == "" {
			c.AbortWithStatus(400)
			return
		}
		if err := repo.Rename(c.Request.Context(), middleware.CompanyID(c), strings.TrimSpace(in.Name)); err != nil {
			respondRepoError(c, "rename", err)
			return
		}
		c.Status(204)
	})
	team.POST("/invites", func(c *gin.Context) {
		var in struct {
			Role string `json:"role" binding:"required,oneof=admin member"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.AbortWithStatus(400)
			return
		}
		id, token, err := repo.Invite(c.Request.Context(), middleware.CompanyID(c), middleware.UserID(c), in.Role)
		if err != nil {
			respondRepoError(c, "invite", err)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(201, gin.H{"token": token, "id": id})
	})
	team.DELETE("/invites/:id", func(c *gin.Context) {
		if err := repo.Revoke(c.Request.Context(), middleware.CompanyID(c), c.Param("id")); err != nil {
			respondRepoError(c, "revoke", err)
			return
		}
		c.Status(204)
	})
	team.DELETE("/members/:id", func(c *gin.Context) {
		if strings.EqualFold(c.Param("id"), middleware.UserID(c)) {
			c.AbortWithStatus(403)
			return
		}
		if err := repo.Remove(c.Request.Context(), middleware.CompanyID(c), c.Param("id")); err != nil {
			respondRepoError(c, "remove", err)
			return
		}
		c.Status(204)
	})
	r.POST("/invites/preview", func(c *gin.Context) {
		var in struct {
			Token string `json:"token" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.AbortWithStatus(400)
			return
		}
		name, role, err := repo.PreviewInvite(c.Request.Context(), in.Token)
		if err != nil {
			respondRepoError(c, "preview invite", err)
			return
		}
		c.JSON(200, gin.H{"name": name, "role": role})
	})
	r.POST("/invites/accept", func(c *gin.Context) {
		var in struct {
			createUserRequest
			Token string `json:"token" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil || strings.TrimSpace(in.Name) == "" {
			c.AbortWithStatus(400)
			return
		}
		if _, _, err := repo.PreviewInvite(c.Request.Context(), in.Token); err != nil {
			respondRepoError(c, "invite", err)
			return
		}
		hash, ok := hashPassword(c, in.Password)
		if !ok {
			return
		}
		u := &models.User{Name: strings.TrimSpace(in.Name), Email: in.Email, PasswordHash: hash}
		if err := repo.Accept(c.Request.Context(), in.Token, u); err != nil {
			respondRepoError(c, "accept invite", err)
			return
		}
		respondSession(c, tm, u.ID, "accept invite")
	})
}
