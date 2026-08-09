package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"backend-lingualoop/config"
	"backend-lingualoop/database"
)

func main() {
	config.LoadConfig()

	db, err := database.ConnectDB()
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Tentukan path folder migrations
	migrationsDir := filepath.Join("database", "migrations")

	isFresh := false
	for _, arg := range os.Args[1:] {
		if arg == "fresh" || arg == "--fresh" {
			isFresh = true
		} else if arg != "" && !strings.HasPrefix(arg, "-") {
			migrationsDir = arg
		}
	}

	slog.Info("LinguaLoop - Database Migration Runner")

	if isFresh {
		slog.Warn("FRESH RESET: Menghapus semua tabel dari database...")
		if err := database.DropAllTables(context.Background(), db); err != nil {
			slog.Error("Gagal drop all tables", "error", err)
			os.Exit(1)
		}
	}

	slog.Info(fmt.Sprintf("Folder migrasi: %s", migrationsDir))

	// Jalankan semua migrasi yang pending
	if err := database.RunMigrations(context.Background(), db, migrationsDir); err != nil {
		slog.Error("Migration gagal", "error", err)
		os.Exit(1)
	}
	slog.Info("Migration selesai!")
}
