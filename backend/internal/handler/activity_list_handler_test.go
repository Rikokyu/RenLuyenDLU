package handler

import (
	"context"
	"net/http/httptest"
	"testing"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type activityListQueryStub struct {
	service.ActivityService
	query dto.ActivityQuery
}

func (s *activityListQueryStub) ListActivities(_ context.Context, query dto.ActivityQuery) ([]dto.ActivityListItem, int64, error) {
	s.query = query
	return []dto.ActivityListItem{}, 0, nil
}

func TestListActivitiesOnlyAdminsCanIncludeArchived(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		role string
		want bool
	}{
		{role: "ADMIN", want: true},
		{role: "STUDENT_AFFAIRS_ASSISTANT", want: true},
		{role: "HOMEROOM_TEACHER", want: false},
		{role: "CLASS_OFFICER", want: false},
		{role: "STUDENT", want: false},
	} {
		t.Run(test.role, func(t *testing.T) {
			repo := &activityListQueryStub{}
			router := gin.New()
			router.GET("/activities", func(c *gin.Context) {
				c.Set("role", test.role)
				c.Set("userID", int64(1))
				NewActivityHandler(repo, nil).ListActivities(c)
			})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest("GET", "/activities?include_archived=true", nil))
			if response.Code != 200 {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			if repo.query.IncludeArchived != test.want {
				t.Fatalf("IncludeArchived = %v, want %v", repo.query.IncludeArchived, test.want)
			}
		})
	}
}
