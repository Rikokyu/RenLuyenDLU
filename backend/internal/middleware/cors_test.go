package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORSMiddlewareRestrictsOriginsAndSupportsPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORSMiddleware([]string{" http://localhost:5173 ", "*"}))
	router.Any("/resource", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	tests := []struct {
		name            string
		method          string
		origin          string
		wantStatus      int
		wantAllowOrigin string
	}{
		{
			name:            "configured origin preflight",
			method:          http.MethodOptions,
			origin:          "http://localhost:5173",
			wantStatus:      http.StatusNoContent,
			wantAllowOrigin: "http://localhost:5173",
		},
		{
			name:       "unconfigured origin preflight",
			method:     http.MethodOptions,
			origin:     "https://untrusted.example",
			wantStatus: http.StatusForbidden,
		},
		{
			name:            "wildcard is not treated as an origin",
			method:          http.MethodGet,
			origin:          "https://untrusted.example",
			wantStatus:      http.StatusOK,
			wantAllowOrigin: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/resource", nil)
			request.Header.Set("Origin", test.origin)
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if got := response.Header().Get("Access-Control-Allow-Origin"); got != test.wantAllowOrigin {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, test.wantAllowOrigin)
			}
			if test.wantAllowOrigin != "" {
				if got := response.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
					t.Fatalf("Access-Control-Allow-Credentials = %q, want true", got)
				}
				if got := response.Header().Get("Vary"); got != "Origin" {
					t.Fatalf("Vary = %q, want Origin", got)
				}
			}
		})
	}
}
