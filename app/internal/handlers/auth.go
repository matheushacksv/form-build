package handlers

import (
	"errors"
	"form/internal/auth"
	"form/internal/middleware"
	"form/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// dummyHash is compared against when the email does not exist, so login takes
// about the same time either way and does not reveal which emails are registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)

func Login(repo *repository.UserRepository, tm *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}

		user, err := repo.GetByEmail(c.Request.Context(), req.Email)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			log.Printf("login: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		hash := dummyHash
		if user != nil {
			hash = []byte(user.PasswordHash)
		}
		if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		respondSession(c, tm, user.ID, "login")
	}
}

// Refresh trades a valid session for a fresh one, so an app in use never expires.
// RequireAuth has already rejected expired, revoked and deleted-user tokens.
func Refresh(tm *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		respondSession(c, tm, middleware.UserID(c), "refresh")
	}
}

func respondSession(c *gin.Context, tm *auth.TokenManager, userID, op string) {
	token, exp, err := tm.Issue(userID)
	if err != nil {
		log.Printf("%s: %v", op, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_at":   exp,
	})
}

func Me(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := repo.Get(c.Request.Context(), middleware.UserID(c))
		if err != nil {
			respondRepoError(c, "me", err)
			return
		}
		c.JSON(http.StatusOK, user)
	}
}
