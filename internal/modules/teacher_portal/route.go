package teacher_portal

import (
	"database/sql"

	"backend-lingualoop/pkg/storage"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB, store storage.Storage) {
	repo := NewRepository(db)
	service := NewService(repo, store)
	handler := NewHandler(service)

	router.GET("/classes", handler.GetMyClasses)
	router.GET("/archived-classes", handler.GetArchivedClasses)
	router.GET("/schedules", handler.GetMySchedules)
	router.GET("/profile", handler.GetProfile)
	router.PUT("/profile", handler.UpdateProfile)
	router.POST("/change-password", handler.ChangePassword)
	router.GET("/homeroom", handler.GetHomeroomDashboard)
	router.POST("/homeroom/:classId/feedback", handler.CreateHomeroomFeedback)
	router.GET("/notifications", handler.GetNotificationPreferences)
	router.PUT("/notifications", handler.UpdateNotificationPreferences)
}
