package handlers

import (
	"errors"
	"form/internal/auth"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type createUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type updateUserRequest struct {
	Name     *string `json:"name" binding:"omitempty,min=1"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Password *string `json:"password" binding:"omitempty,min=8"`
	// Required when changing email or password.
	CurrentPassword *string `json:"current_password"`
}

// SignupDisabled answers POST /users while public signup is turned off.
func SignupDisabled(c *gin.Context) {
	c.JSON(http.StatusForbidden, gin.H{"error": "signup is disabled"})
}

func CreateUser(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}

		hash, ok := hashPassword(c, req.Password)
		if !ok {
			return
		}

		user := &models.User{
			Name:         req.Name,
			Email:        req.Email,
			PasswordHash: hash,
		}

		if err := repo.CreateWithCompany(c.Request.Context(), user, user.Name); err != nil {
			respondRepoError(c, "create user", err)
			return
		}
		c.JSON(http.StatusCreated, user)
	}
}

func GetUser(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireSelf(c) {
			return
		}
		user, err := repo.Get(c.Request.Context(), c.Param("id"))
		if err != nil {
			respondRepoError(c, "get user", err)
			return
		}
		c.JSON(http.StatusOK, user)
	}
}

// UpdateUser edits the caller's account. A password change ends every other session;
// this one gets a fresh token in the response (access_token, expires_at).
func UpdateUser(repo *repository.UserRepository, tm *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireSelf(c) {
			return
		}
		var req updateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		if req.Name == nil && req.Email == nil && req.Password == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
			return
		}

		if req.Email != nil || req.Password != nil {
			if req.CurrentPassword == nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "current_password is required to change email or password"})
				return
			}
			current, err := repo.Get(c.Request.Context(), c.Param("id"))
			if err != nil {
				respondRepoError(c, "update user", err)
				return
			}
			if bcrypt.CompareHashAndPassword([]byte(current.PasswordHash), []byte(*req.CurrentPassword)) != nil {
				c.JSON(http.StatusForbidden, gin.H{"error": "current password is incorrect"})
				return
			}
		}

		upd := repository.UserUpdate{Name: req.Name, Email: req.Email}
		if req.Password != nil {
			hash, ok := hashPassword(c, *req.Password)
			if !ok {
				return
			}
			upd.PasswordHash = &hash
		}

		user, err := repo.Update(c.Request.Context(), c.Param("id"), upd)
		if err != nil {
			respondRepoError(c, "update user", err)
			return
		}
		if req.Password == nil {
			c.JSON(http.StatusOK, user)
			return
		}
		token, exp, err := tm.Issue(user.ID)
		if err != nil {
			log.Printf("update user: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id": user.ID, "name": user.Name, "email": user.Email, "created_at": user.CreatedAt,
			"access_token": token, "expires_at": exp,
		})
	}
}

func DeleteUser(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireSelf(c) {
			return
		}
		if err := repo.Remove(c.Request.Context(), middleware.CompanyID(c), c.Param("id")); err != nil {
			respondRepoError(c, "delete user", err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// requireSelf allows the request only when the :id param is the authenticated user.
func requireSelf(c *gin.Context) bool {
	if c.Param("id") != middleware.UserID(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return false
	}
	return true
}

// hashPassword writes the error response itself and returns ok=false on failure.
func hashPassword(c *gin.Context, password string) (string, bool) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password too long"})
		return "", false
	}
	if err != nil {
		log.Printf("hash password: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return "", false
	}
	return string(hash), true
}

func respondRepoError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
	case errors.Is(err, repository.ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
	default:
		log.Printf("%s: %v", op, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
