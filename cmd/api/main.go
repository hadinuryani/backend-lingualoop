package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend-lingualoop/config"
	"backend-lingualoop/database"
	"backend-lingualoop/internal/bootstrap"

	"github.com/gin-gonic/gin"
)

// @title           LinguaLoop API
// @version         1.0
// @description     API Documentation for LinguaLoop E-Learning Platform.
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
const banner = "\n" +
	"    ____             __                  __   ___                         __                \n" +
	"   / __ )____ ______/ /_____  ____  ____/ /  / (_)___  ____ ___  ______ _/ /___  ____  ____ \n" +
	"  / __  / __ `/ ___/ //_/ _ \\/ __ \\/ __  /  / / / __ \\/ __ `/ / / / __ `/ / __ \\/ __ \\/ __ \\\n" +
	" / /_/ / /_/ / /__/ ,< /  __/ / / / /_/ /  / / / / / / /_/ / /_/ / /_/ / / /_/ / /_/ / /_/ /\n" +
	"/_____/\\__,_/\\___/_/|_|\\___/_/ /_/\\__,_/  /_/_/_/ /_/\\__, /\\__,_/\\__,_/_/\\____/\\____/ .___/ \n" +
	"                                                    /____/                         /_/      \n"

func main() {
	fmt.Print(banner)

	// 1. Load Konfigurasi (.env)
	cfg := config.LoadConfig()

	// 2. Konek ke Database MySQL
	db, err := database.ConnectDB()
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Jalankan migrasi otomatis saat startup dengan koneksi migrasi khusus
	if migDB, migErr := database.ConnectMigrationDB(); migErr != nil {
		slog.Warn("Automatic migration connection error", "error", migErr)
	} else {
		if err := database.RunMigrations(context.Background(), migDB, "database/migrations"); err != nil {
			slog.Warn("Automatic database migration error", "error", err)
		}
		_ = migDB.Close()
	}
	// 3. Inisialisasi Aplikasi (Router & Semua Modul via Bootstrap)
	isProduction := cfg.App.Env == "production"
	app := bootstrap.SetupApp(db, isProduction)

	// 4. Endpoint Health Check (memverifikasi koneksi database)
	app.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"app":      cfg.App.Name,
				"database": "down",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"app":      cfg.App.Name,
			"database": "ok",
		})
	})

	// 5. Jalankan Server dengan Graceful Shutdown
	slog.Info(fmt.Sprintf("Starting %s on port %s", cfg.App.Name, cfg.App.Port))
	slog.Info(fmt.Sprintf("Environment: %s", cfg.App.Env))
	slog.Info(fmt.Sprintf("Database: %s@%s:%s", cfg.Database.User, cfg.Database.Host, cfg.Database.Port))

	srv := &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           app,
		ReadHeaderTimeout: 10 * time.Second,
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			slog.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	case <-signalCtx.Done():
		slog.Info("Menerima sinyal shutdown, menutup server dengan aman...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("Server forced to shutdown", "error", err)
			os.Exit(1)
		}
		slog.Info("Server berhasil dimatikan dengan aman")
	}
}
