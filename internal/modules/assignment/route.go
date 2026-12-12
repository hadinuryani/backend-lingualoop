package assignment

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Class Assignment Routes
	router.GET("/classes/:id/assignments", handler.GetClassAssignments)
	router.POST("/classes/:id/assignments", handler.CreateAssignment)

	// Single Assignment Routes
	router.GET("/assignments/:id", handler.GetAssignmentByID)
	router.PUT("/assignments/:id", handler.UpdateAssignment)
	router.PATCH("/assignments/:id/status", handler.UpdateAssignmentStatus)
	router.DELETE("/assignments/:id", handler.DeleteAssignment)

	// Assignment Comments
	router.GET("/assignments/:id/comments", handler.GetAssignmentComments)
	router.POST("/assignments/:id/comments", handler.AddComment)
	router.PUT("/assignments/comments/:commentId", handler.UpdateComment)
	router.DELETE("/assignments/comments/:commentId", handler.DeleteComment)
}
