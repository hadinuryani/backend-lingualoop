package gradebook

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(rg *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	// Class Gradebook Matrix (Tab Nilai Kelas) -> http://localhost:5173/teacher/classes/3?tab=nilai
	rg.GET("/classes/:id/gradebook", handler.GetClassGradebook)

	// Assignment Submissions (Daftar Pengumpulan Tugas)
	rg.GET("/assignments/:id/submissions", handler.GetAssignmentSubmissions)

	// Student Submit Assignment Response
	rg.POST("/assignments/:id/submit", handler.SubmitAssignment)

	// Single Submission Detail & Grading
	rg.GET("/submissions/:id", handler.GetSubmissionByID)
	rg.POST("/submissions/:id/grade", handler.GradeSubmission)
}
