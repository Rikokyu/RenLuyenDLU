package handler

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/repository"
	"renluyen-dlu-backend/internal/service"
)

func ITReport(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, role, ok := reportDetailsIdentity(c, true)
		if !ok {
			return
		}
		period, _, err := service.ResolveReportPeriods(c.Query("from_date"), c.Query("to_date"), time.Now())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		result, err := repository.GetITReport(c.Request.Context(), db, userID, role, period)
		if errors.Is(err, repository.ErrReportForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"message": "Không có quyền truy cập phạm vi báo cáo"})
			return
		}
		if err != nil {
			log.Printf("IT report: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Không thể tải báo cáo. Vui lòng thử lại."})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": result})
	}
}
