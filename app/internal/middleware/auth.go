package middleware

import (
	"context"
	"form/internal/auth"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const userIDKey = "userID"

// SessionCheck reports, for a user, the moment before which tokens are no longer
// accepted (zero when none) and whether the user still exists.
type SessionCheck func(ctx context.Context, userID string) (validAfter time.Time, exists bool, err error)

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
			validAfter, exists, err := check(c.Request.Context(), userID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
				return
			}
			// iat has second precision; validAfter is stored truncated to the second.
			if !exists || issuedAt.Before(validAfter) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
				return
			}
		}

		c.Set(userIDKey, userID)
		c.Next()
	}
}

// UserID returns the authenticated user ID set by RequireAuth.
func UserID(c *gin.Context) string {
	return c.GetString(userIDKey)
}
