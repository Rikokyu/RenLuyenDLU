package routes

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/config"
	"renluyen-dlu-backend/internal/handler"
	"renluyen-dlu-backend/internal/middleware"
	"renluyen-dlu-backend/internal/repository"
	"renluyen-dlu-backend/internal/service"
	"renluyen-dlu-backend/internal/storage"
)

// SetupRoutes khởi tạo toàn bộ router, middleware và đăng ký các module routes
func SetupRoutes(
	r *gin.Engine,
	db *gorm.DB,
	cfg *config.Config,
	objectStorage storage.Storage,
	activityImages storage.ActivityImages,
) {
	// 1. Cấu hình Middleware toàn cục (Logger, Recovery, CORS, ...)
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Cấu hình CORS cơ bản cho phép Frontend kết nối
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-API-KEY, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 2. Kiểm tra trạng thái Server (Health Check)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server đang hoạt động bình thường",
		})
	})

	// 3. Gom nhóm Router Phiên bản 1 (/api/v1)
	v1 := r.Group("/api/v1")
	{
		authService := service.NewAuthService(db, cfg.JWTSecret, cfg.JWTExpireHours, cfg.GoogleClientID)
		authMiddleware := middleware.RequireAuth(authService, db)
		MapAuthRoutes(v1, authService, authMiddleware)
		MapActivityRoutes(v1, db, authMiddleware, activityImages, objectStorage)
		integrationRoutes := v1.Group("/integration")
		if cfg.ActivityIntegrationAPIKey != "" {
			integrationRoutes.Use(middleware.RequireAPIKey(cfg.ActivityIntegrationAPIKey))
		} else {
			integrationRoutes.Use(authMiddleware, middleware.AllowRoles("ADMIN", "STUDENT_AFFAIRS_ASSISTANT"))
		}
		integrationHandler := handler.NewActivityIntegrationHandler(db)
		integrationRoutes.GET("/activities", integrationHandler.Activities)
		integrationRoutes.GET("/activity-periods", integrationHandler.ActivityPeriods)
		integrationRoutes.GET("/activity-registrations", integrationHandler.ActivityRegistrations)
		integrationRoutes.GET("/participations", integrationHandler.Participations)
		integrationRoutes.GET("/evidences", integrationHandler.Evidences)
		integrationRoutes.GET("/activity-attachments", integrationHandler.ActivityAttachments)
		integrationRoutes.GET("/students", integrationHandler.Students)
		integrationRoutes.GET("/students/:studentCode/class-history", integrationHandler.StudentClassHistory)
		notificationRoutes := v1.Group("/notifications")
		notificationRoutes.Use(authMiddleware)
		notificationRoutes.GET("", listNotifications(db))
		notificationRoutes.PUT("/read-all", markAllNotificationsRead(db))
		notificationRoutes.PUT("/:id/read", markNotificationRead(db))
		v1.GET("/student-evidences", authMiddleware, handler.StudentEvidenceList(db))
		v1.GET("/student-evidences/activities", authMiddleware, handler.StudentEvidenceActivities(db))
		v1.POST("/student-evidences", authMiddleware, handler.StudentEvidenceCreate(db, objectStorage))
		v1.GET("/student-evidences/:id", authMiddleware, handler.StudentEvidenceDetail(db))
		v1.PUT("/student-evidences/:id", authMiddleware, handler.StudentEvidenceResubmit(db, objectStorage))
		v1.DELETE("/student-evidences/:id", authMiddleware, handler.StudentEvidenceCancel(db, objectStorage))
		v1.GET("/student-evidences/:id/file", authMiddleware, handler.StudentEvidenceFile(db, objectStorage))

		dashboardRoutes := v1.Group("")
		dashboardRoutes.Use(
			authMiddleware,
			middleware.AllowRoles("ADMIN", "STUDENT_AFFAIRS_ASSISTANT", "HOMEROOM_TEACHER"),
		)
		dashboardHandler := handler.NewDashboardHandler(repository.NewDashboardRepository(db))
		dashboardRoutes.GET("/dashboard/overview", dashboardHandler.GetOverview)

		managerRoutes := v1.Group("")
		managerRoutes.Use(authMiddleware, middleware.AllowRoles("ADMIN", "STUDENT_AFFAIRS_ASSISTANT"))
		MapManagerRoutes(managerRoutes, db)
		MapReportRoutes(managerRoutes, db)

		reportRoutes := v1.Group("")
		reportRoutes.Use(authMiddleware, middleware.AllowRoles("ADMIN", "STUDENT_AFFAIRS_ASSISTANT", "HOMEROOM_TEACHER"))
		MapScopedReportRoutes(reportRoutes, db)

		evidenceRoutes := v1.Group("")
		evidenceRoutes.Use(
			authMiddleware,
			middleware.ScopeEvidenceReview(db),
		)
		evidenceRoutes.GET("/evidences/review-access", func(c *gin.Context) { c.Status(204) })
		MapEvidenceRoutes(evidenceRoutes, db)
		evidenceRoutes.GET("/evidences/:id/file", handler.ManagerEvidenceFile(db, objectStorage))
	}
	MapSwaggerRoutes(r)
}

type notificationResponse struct {
	ID                int64      `json:"id" gorm:"column:id"`
	RelatedActivityID int64      `json:"relatedActivityId" gorm:"column:related_activity_id"`
	Title             string     `json:"title" gorm:"column:title"`
	Message           string     `json:"message" gorm:"column:message"`
	TargetURL         string     `json:"targetUrl" gorm:"column:target_url"`
	CreatedAt         time.Time  `json:"createdAt" gorm:"column:created_at"`
	ReadAt            *time.Time `json:"readAt" gorm:"column:read_at"`
}

func listNotifications(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		items := make([]notificationResponse, 0)
		if err := db.WithContext(c.Request.Context()).
			Table("user_notification").
			Select("id, related_activity_id, title, message, target_url, created_at, read_at").
			Where("user_id = ?", c.GetInt64("userID")).
			Order("created_at DESC, id DESC").
			Limit(30).
			Find(&items).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Không thể tải thông báo."})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": items})
	}
}

func markNotificationRead(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Mã thông báo không hợp lệ."})
			return
		}
		result := db.WithContext(c.Request.Context()).Exec(`
			UPDATE user_notification
			SET read_at = COALESCE(read_at, CURRENT_TIMESTAMP)
			WHERE id = ? AND user_id = ?
		`, id, c.GetInt64("userID"))
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Không thể cập nhật trạng thái thông báo."})
			return
		}
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"message": "Không tìm thấy thông báo."})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func markAllNotificationsRead(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := db.WithContext(c.Request.Context()).Exec(`
			UPDATE user_notification
			SET read_at = CURRENT_TIMESTAMP
			WHERE user_id = ? AND read_at IS NULL
		`, c.GetInt64("userID")).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Không thể cập nhật trạng thái thông báo."})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
