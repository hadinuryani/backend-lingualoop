package notification

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	notif := router.Group("/notifications")
	{
		notif.GET("", handler.GetMyNotifications)
		notif.PATCH("/:id/read", handler.MarkAsRead)
		notif.POST("/read-all", handler.MarkAllAsRead)
	}
}
