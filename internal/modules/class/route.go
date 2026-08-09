package class

import (
	"database/sql"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(adminRouter *gin.RouterGroup, authRouter *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	adminClasses := adminRouter.Group("/classes")
	{
		adminClasses.GET("/student-counts", handler.GetStudentCounts)
		adminClasses.GET("", handler.GetAll)
		adminClasses.GET("/:id", handler.GetByID)
		adminClasses.POST("", handler.Create)
		adminClasses.POST("/batch", handler.CreateBatch)
		adminClasses.PUT("/:id", handler.Update)
		adminClasses.DELETE("/:id", handler.Delete)

		// Teacher Subject Class (TSC) endpoints
		adminClasses.GET("/:id/teacher-subjects", handler.GetTeacherSubjectsInClass)
		adminClasses.POST("/:id/teacher-subjects", handler.AssignTeacherSubject)
		adminClasses.DELETE("/:id/teacher-subjects/:tscId", handler.RemoveTeacherSubject)

		// Student Class mutation endpoints
		adminClasses.POST("/:id/students", handler.AddStudentToClass)
		adminClasses.DELETE("/:id/students/:studentId", handler.RemoveStudentFromClass)
	}

	// Shared Authenticated endpoints (Teachers & Admins)
	authClasses := authRouter.Group("/classes")
	{
		authClasses.GET("/:id/students", handler.GetStudentsInClass)
	}
}
