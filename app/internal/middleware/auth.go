package middleware

import (
	"context"
	"form/internal/auth"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	userIDKey    = "userID"
	companyIDKey = "companyID"
	roleKey      = "role"
)

// Session is what RequireAuth learns about the token's user.
type Session struct {
	Exists     bool
	CompanyID  string
	Role       string
	ValidAfter time.Time // tokens issued before this are rejected (zero: none)
}

// SessionCheck looks the user up for every authenticated request.
type SessionCheck func(ctx context.Context, userID string) (Session, error)

// RequireAuth rejects requests without a valid "Authorization: Bearer <token>" header,
// tokens of deleted users and tokens issued before a password change, and stores the
// authenticated user ID in the gin context.
func RequireAuth(tm *auth.TokenManager, check SessionCheck) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		userID, issuedAt, err := tm.ParseClaims(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		if check != nil {
			s, err := check(c.Request.Context(), userID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
				return
			}
			// iat has second precision; ValidAfter is stored truncated to the second.
			if !s.Exists || issuedAt.Before(s.ValidAfter) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
				return
			}
			c.Set(companyIDKey, s.CompanyID)
			c.Set(roleKey, s.Role)
		}
		c.Set(userIDKey, userID)
		c.Next()
	}
}

// UserID returns the authenticated user ID set by RequireAuth.
func UserID(c *gin.Context) string {
	return c.GetString(userIDKey)
}

// CompanyID is the authenticated user's company: every form query is scoped to it.
func CompanyID(c *gin.Context) string {
	return c.GetString(companyIDKey)
}

// IsAdmin reports whether the authenticated user administers their company.
func IsAdmin(c *gin.Context) bool {
	return c.GetString(roleKey) == "admin"
}

// RequireAdmin lets only company admins through (after RequireAuth).
func RequireAdmin(c *gin.Context) {
	if !IsAdmin(c) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin_only"})
		return
	}
	c.Next()
}
