package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"renluyen-dlu-backend/internal/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestStudentEvidenceLegacyRoutesAreRegisteredAndRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRoutes(router, &gorm.DB{}, &config.Config{JWTSecret: "test-secret"}, nil, nil)

	requests := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/evidences"},
		{http.MethodGet, "/api/v1/evidences/activity/1"},
	}

	for _, request := range requests {
		t.Run(request.method+" "+request.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(request.method, request.path, nil))
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
			}
		})
	}
}
