package announcement

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Class Announcement Routes
	router.GET("/classes/:id/announcements", handler.GetClassAnnouncements)
	router.POST("/classes/:id/announcements", handler.CreateAnnouncement)

	// Single Announcement Routes
	router.GET("/announcements/:id", handler.GetAnnouncementByID)
	router.PUT("/announcements/:id", handler.UpdateAnnouncement)
	router.DELETE("/announcements/:id", handler.DeleteAnnouncement)

	// Comment Routes
	router.GET("/announcements/:id/comments", handler.GetAnnouncementComments)
	router.POST("/announcements/:id/comments", handler.AddComment)
	router.PUT("/announcements/comments/:commentId", handler.UpdateComment)
	router.DELETE("/announcements/comments/:commentId", handler.DeleteComment)

	// Poll Vote Routes
	router.POST("/announcements/polls/:pollId/vote", handler.VotePoll)
}
