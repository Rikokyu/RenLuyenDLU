package routes

import (
	"net/http"
	"renluyen-dlu-backend/internal/handler"
	"renluyen-dlu-backend/internal/middleware"
	"renluyen-dlu-backend/internal/repository"
	"renluyen-dlu-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func MapManagerRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
) {

	managerRepo := repository.NewManagerRepository(db)

	managerService := service.NewManagerService(
		managerRepo,
	)

	managerHandler := handler.NewManagerHandler(
		managerService,
	)

	manager := rg.Group("/manager")
	{
		manager.GET("/students", managerHandler.GetStudents)
		manager.POST("/students", managerHandler.SaveStudent)
		manager.PUT("/students/:id/status", managerHandler.UpdateStudentStatus)
		manager.PUT("/students/:id", managerHandler.SaveStudent)
		manager.DELETE("/students/:id", managerHandler.DeleteStudent)
		manager.GET("/classes", managerHandler.GetClasses)
		manager.POST("/classes", managerHandler.SaveClass)
		manager.PUT("/classes/:code", managerHandler.SaveClass)
		manager.DELETE("/classes/:code", managerHandler.DeleteClass)

		admin := manager.Group("")
		admin.Use(middleware.AllowRoles("ADMIN"))
		admin.GET("/accounts", managerHandler.GetAccounts)
		admin.POST("/accounts", managerHandler.SaveAccount)
		admin.PUT("/accounts/:id", managerHandler.SaveAccount)
		admin.DELETE("/accounts/:id", managerHandler.DeleteAccount)
		admin.POST("/accounts/:id/reset-password", managerHandler.ResetAccountPassword)
		admin.GET("/roles", managerHandler.GetRoles)
		admin.GET("/faculties", managerHandler.GetFaculties)
		admin.GET("/permissions", func(c *gin.Context) {
			type permissionRow struct {
				ID       int64  `json:"id"`
				Code     string `json:"code"`
				Resource string `json:"resource"`
				Action   string `json:"action"`
				Name     string `json:"name"`
				Status   string `json:"status"`
			}
			var rows []permissionRow
			if err := db.WithContext(c.Request.Context()).Table("permissions").
				Select("id,code,resource,action,name,status").
				Order("resource,action").Find(&rows).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Không thể tải danh sách quyền."})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "success", "data": rows})
		})
		admin.GET("/role-permissions", func(c *gin.Context) {
			type rolePermissionRow struct {
				RoleCode   string `json:"roleCode" gorm:"column:role_code"`
				Permission string `json:"permission" gorm:"column:permission"`
				Resource   string `json:"resource" gorm:"column:resource"`
				Action     string `json:"action" gorm:"column:action"`
				DataScope  string `json:"dataScope" gorm:"column:data_scope"`
			}
			var rows []rolePermissionRow
			if err := db.WithContext(c.Request.Context()).Table("role_permissions rp").
				Select("r.code AS role_code,p.code AS permission,p.resource,p.action,rp.data_scope").
				Joins("JOIN roles r ON r.id=rp.role_id").
				Joins("JOIN permissions p ON p.id=rp.permission_id").
				Order("r.code,p.resource,p.action").Scan(&rows).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Không thể tải ma trận phân quyền."})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "success", "data": rows})
		})
	}
}
