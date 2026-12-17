package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireAPIKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		expected   string
		provided   string
		wantStatus int
	}{
		{name: "valid key", expected: "shared-secret", provided: "shared-secret", wantStatus: http.StatusNoContent},
		{name: "missing key", expected: "shared-secret", wantStatus: http.StatusUnauthorized},
		{name: "wrong key", expected: "shared-secret", provided: "other-secret", wantStatus: http.StatusUnauthorized},
		{name: "empty configured key", provided: "shared-secret", wantStatus: http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/", RequireAPIKey(test.expected), func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.provided != "" {
				request.Header.Set("X-API-KEY", test.provided)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}
