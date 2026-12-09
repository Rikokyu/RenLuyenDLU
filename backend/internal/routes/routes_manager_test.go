package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestAssistantCannotAccessAccountManagementRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	managerRoutes := router.Group("")
	managerRoutes.Use(func(c *gin.Context) {
		c.Set("role", "STUDENT_AFFAIRS_ASSISTANT")
		c.Next()
	})
	MapManagerRoutes(managerRoutes, &gorm.DB{})

	requests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/manager/accounts"},
		{http.MethodPost, "/manager/accounts"},
		{http.MethodPut, "/manager/accounts/1"},
		{http.MethodDelete, "/manager/accounts/1"},
		{http.MethodPost, "/manager/accounts/1/reset-password"},
		{http.MethodGet, "/manager/roles"},
		{http.MethodGet, "/manager/faculties"},
	}

	for _, request := range requests {
		t.Run(request.method+" "+request.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(request.method, request.path, nil))
			if response.Code != http.StatusForbidden {
				t.Fatalf("expected status %d, got %d", http.StatusForbidden, response.Code)
			}
		})
	}
}
