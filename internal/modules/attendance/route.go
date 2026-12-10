package attendance

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterStudentRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	att := router.Group("/attendance")
	{
		att.POST("/scan", handler.ScanQR)
		att.GET("/my", handler.GetMyAttendance)
		att.GET("/my/classes/:classId", handler.GetMyClassAttendance)
		att.POST("/leave-requests", handler.CreateLeaveRequest)
	}
}

func RegisterTeacherRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	router.GET("/classes/:id/attendance/sessions", handler.GetClassSessions)
	router.POST("/classes/:id/attendance/sessions", handler.CreateSession)
	router.GET("/classes/:id/attendance/matrix", handler.GetClassMatrix)
	router.GET("/classes/:id/attendance/leave-requests", handler.GetClassLeaveRequests)

	router.PATCH("/attendance/sessions/:sessionId/toggle", handler.ToggleSession)
	router.PUT("/attendance/sessions/:sessionId/records", handler.UpdateSessionRecords)
	router.PATCH("/attendance/leave-requests/:id/review", handler.ReviewLeaveRequest)
}
