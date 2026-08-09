package question_bank

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(rg *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	bankSoal := rg.Group("/bank-soal")
	{
		bankSoal.GET("", handler.GetBankSoalData)

		bankSoal.POST("/topics", handler.CreateTopic)
		bankSoal.PUT("/topics/:id", handler.UpdateTopic)
		bankSoal.DELETE("/topics/:id", handler.DeleteTopic)

		bankSoal.POST("/questions", handler.CreateQuestion)
		bankSoal.PUT("/questions/:id", handler.UpdateQuestion)
		bankSoal.DELETE("/questions/:id", handler.DeleteQuestion)
	}
}
