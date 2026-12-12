package class

import (
	"database/sql"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	classes := router.Group("/classes")
	{
		classes.GET("", handler.GetAll)
		classes.GET("/student-counts", handler.GetStudentCounts)
		classes.GET("/:id", handler.GetByID)
		classes.POST("", handler.Create)
		classes.POST("/batch", handler.CreateBatch)
		classes.PUT("/:id", handler.Update)
		classes.DELETE("/:id", handler.Delete)

		classes.POST("/:id/students", handler.AddStudentToClass)
		classes.POST("/:id/students/import", handler.ImportStudentsByNIS)
		classes.DELETE("/:id/students/:studentId", handler.RemoveStudentFromClass)

		classes.GET("/:id/teacher-subjects", handler.GetTeacherSubjectsInClass)
		classes.POST("/:id/teacher-subjects", handler.AddTeacherSubjectToClass)
		classes.DELETE("/:id/teacher-subjects/:assignmentId", handler.RemoveTeacherSubjectFromClass)
	}
}

func RegisterAuthenticatedRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	router.GET("/classes/:id/students", handler.GetStudentsInClass)
}
