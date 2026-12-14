package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"backend-lingualoop/config"

	_ "github.com/go-sql-driver/mysql"
)

// ConnectDB membuka koneksi runtime API tanpa multiStatements untuk keamanan lebih baik.
func ConnectDB() (*sql.DB, error) {
	return connectMySQL(false, "30s")
}

// ConnectMigrationDB membuka koneksi khusus migration runner dengan multiStatements aktif.
func ConnectMigrationDB() (*sql.DB, error) {
	return connectMySQL(true, "120s")
}

func connectMySQL(multiStatements bool, rwTimeout string) (*sql.DB, error) {
	cfg := config.GetConfig()

	// Tentukan mode TLS: gunakan DB_TLS jika diatur, selain itu false untuk localhost dan true untuk host remote (cloud DB)
	tlsMode := strings.TrimSpace(cfg.Database.TLS)
	if tlsMode == "" {
		host := strings.ToLower(strings.TrimSpace(cfg.Database.Host))
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			tlsMode = "false"
		} else {
			tlsMode = "true"
		}
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=true&loc=Local&multiStatements=%t&timeout=15s&readTimeout=%s&writeTimeout=%s&tls=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
		multiStatements,
		rwTimeout,
		rwTimeout,
		tlsMode,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi sql: %w", err)
	}

	// Konfigurasi Connection Pool
	db.SetMaxOpenConns(cfg.Database.MaxConnections)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConnections)
	db.SetConnMaxLifetime(15 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Menggunakan PingContext dengan timeout selaras dengan dial timeout
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal terhubung ke database (Ping timeout): %w", err)
	}

	slog.Info("Koneksi ke database MySQL berhasil dibentuk")
	return db, nil
}
