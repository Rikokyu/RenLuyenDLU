package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/service"
	"renluyen-dlu-backend/internal/storage"

	"github.com/gin-gonic/gin"
)

type missingActivityImageService struct {
	service.ActivityService
}

func (missingActivityImageService) GetActivity(context.Context, int64) (*dto.ActivityListItem, error) {
	return &dto.ActivityListItem{}, nil
}

func (missingActivityImageService) GetActivityImage(context.Context, int64) ([]byte, string, error) {
	return nil, "", storage.ErrImageNotFound
}

func TestGetActivityImageReturnsNoContentWhenImageIsAbsent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewActivityHandler(missingActivityImageService{}, nil)
	router.GET("/activities/:id/image", handler.GetActivityImage)

	request := httptest.NewRequest(http.MethodGet, "/activities/42/image", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if response.Body.Len() != 0 {
		t.Fatalf("response body = %q, want empty", response.Body.String())
	}
}
