package major

import (
	"database/sql"

	"backend-lingualoop/internal/modules/file"
	"backend-lingualoop/pkg/storage"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB, store storage.Storage) {
	repo := NewRepository(db)
	fileRepo := file.NewRepository(db)
	service := NewService(repo, fileRepo, store)
	handler := NewHandler(service)

	majorRoute := router.Group("/majors")
	{
		majorRoute.GET("", handler.GetAll)
		majorRoute.POST("", handler.Create)
		majorRoute.PUT("/:id", handler.Update)
		majorRoute.DELETE("/:id", handler.Delete)
	}
}
