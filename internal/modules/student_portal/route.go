package student_portal

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	// Fitur 1: Profil & Kata Sandi
	router.GET("/profile", handler.GetProfile)
	router.PUT("/profile", handler.UpdateProfile)
	router.POST("/change-password", handler.ChangePassword)

	// Fitur 2: Beranda / Dashboard
	router.GET("/dashboard", handler.GetDashboard)

	// Fitur 3: Jadwal Pelajaran
	router.GET("/schedules", handler.GetMySchedules)

	// Fitur 4: Kelas & Mata Pelajaran
	router.GET("/classes", handler.GetMyClasses)
	router.GET("/classes/:subjectClassId", handler.GetMyClassDetail)
	router.GET("/classes/:subjectClassId/members", handler.GetMyClassMembers)

	// Fitur 5: Nilai & Rapor
	router.GET("/grades", handler.GetMyGrades)
	router.GET("/report-card", handler.GetReportCard)
}
