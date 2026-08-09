package material

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Class Material Routes
	router.GET("/classes/:id/materials", handler.GetClassMaterials)
	router.POST("/classes/:id/materials", handler.CreateMaterial)

	// Topic Management Routes
	router.POST("/classes/:id/materials/topics", handler.CreateTopic)
	router.PUT("/classes/:id/materials/topics/rename", handler.RenameTopic)
	router.DELETE("/classes/:id/materials/topics", handler.DeleteTopic)

	// Single Material Routes
	router.GET("/materials/:id", handler.GetMaterialByID)
	router.PUT("/materials/:id", handler.UpdateMaterial)
	router.DELETE("/materials/:id", handler.DeleteMaterial)
}
