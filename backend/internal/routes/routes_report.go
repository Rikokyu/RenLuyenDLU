package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/handler"
	"renluyen-dlu-backend/internal/repository"
)

func MapScopedReportRoutes(reportRoutes *gin.RouterGroup, db *gorm.DB) {
	details := repository.NewReportDetailsRepository(db)
	reportRoutes.GET("/reports/it/overview", handler.ITReport(db))
	reportRoutes.GET("/reports/it/details", handler.ITReportDetails(details, false))
	reportRoutes.GET("/reports/it/details/export", handler.ITReportDetails(details, true))
}

func MapReportRoutes(managerRoutes *gin.RouterGroup, db *gorm.DB) {
	h := handler.NewReportHandler(repository.NewReportRepository(db))
	managerRoutes.GET("/reports/overview", h.GetOverview)
	managerRoutes.GET("/reports/analytics", handler.ReportAnalytics(repository.NewReportAnalyticsRepository(db)))
	managerRoutes.GET("/reports/details", handler.ReportDetails(repository.NewReportDetailsRepository(db)))
	managerRoutes.GET("/reports/details/export", handler.ReportDetailsExport(repository.NewReportDetailsRepository(db)))
}
