package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"form/internal/auth"

	"github.com/gin-gonic/gin"
)

func TestRequireAuthSessions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tm := auth.NewTokenManager("0123456789abcdef0123456789abcdef", time.Hour)
	token, _, err := tm.Issue("user-1")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		validAfter time.Time
		exists     bool
		header     string
		want       int
	}{
		{"valid session", time.Time{}, true, "Bearer " + token, 200},
		{"issued same second as password change", time.Now().Truncate(time.Second), true, "Bearer " + token, 200},
		{"issued before password change", time.Now().Add(time.Minute), true, "Bearer " + token, 401},
		{"deleted user", time.Time{}, false, "Bearer " + token, 401},
		{"no token", time.Time{}, true, "", 401},
		{"garbage", time.Time{}, true, "Bearer nope", 401},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			check := func(context.Context, string) (Session, error) {
				return Session{Exists: tc.exists, ValidAfter: tc.validAfter, CompanyID: "co-1", Role: "member"}, nil
			}
			r := gin.New()
			r.GET("/", RequireAuth(tm, check), func(c *gin.Context) { c.String(200, UserID(c)+"|"+CompanyID(c)) })
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}
