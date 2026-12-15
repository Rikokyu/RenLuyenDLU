package middleware

import (
	"net/http"

	"renluyen-dlu-backend/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ScopeEvidenceReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		switch role {
		case "ADMIN", "STUDENT_AFFAIRS_ASSISTANT":
			c.Next()
		case "CLASS_OFFICER", "HOMEROOM_TEACHER":
			ctx := c.Request.Context()
			classIDs, err := repository.EvidenceReviewClasses(ctx, db, c.GetInt64("userID"), role)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Không thể kiểm tra lớp được phân quyền."})
				return
			}
			if len(classIDs) == 0 {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Bạn chưa có quyền duyệt minh chứng của lớp nào."})
				return
			}
			stage := "FINAL"
			if role == "CLASS_OFFICER" {
				stage = "PRELIMINARY"
			}
			c.Request = c.Request.WithContext(repository.WithEvidenceReviewAssignmentScope(ctx, classIDs, c.GetInt64("userID"), stage))
			c.Next()
		default:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Bạn không có quyền duyệt minh chứng."})
		}
	}
}
