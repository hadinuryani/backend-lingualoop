package auth

import (
	"database/sql"
	"time"

	"backend-lingualoop/internal/middleware"
	"backend-lingualoop/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.RouterGroup, db *sql.DB, jwtManager jwt.Manager) {
	repo := NewRepository(db)
	service := NewService(repo, jwtManager)
	handler := NewHandler(service)
	loginLimiter := middleware.NewRateLimiter(10, time.Minute)

	// 2. Daftarkan routes
	authRoute := router.Group("/auth")
	{
		authRoute.POST("/login", loginLimiter.Middleware(), handler.Login)
		// authRoute.GET("/me", middleware.Auth(), handler.Me) -> contoh nanti
	}
}
