package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"path/filepath"

	"backend-lingualoop/config"
	"backend-lingualoop/database"
)

func main() {
	withDemo := flag.Bool("demo", false, "Suntikkan data simulasi Biologi untuk @teacher dan siswa")
	skipWilayah := flag.Bool("skip-wilayah", false, "Lewati seeding CSV wilayah Indonesia")
	flag.Parse()

	// Load configuration
	config.LoadConfig()

	// Connect ke database
	db, err := database.ConnectDB()
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("LinguaLoop - Database Seeder")

	// Jalankan seeder admin, teacher, student default
	if err := database.SeedUsers(context.Background(), db); err != nil {
		slog.Error("Gagal seeding user accounts", "error", err)
		os.Exit(1)
	}

	// Jalankan seeder wilayah Indonesia
	if !*skipWilayah {
		csvDir := filepath.Join("Wilayah-Indonesia-Beserta-Kode-Pos", "CSV")
		if err := database.SeedWilayah(context.Background(), db, csvDir); err != nil {
			slog.Error("Gagal seeding wilayah Indonesia", "error", err)
			os.Exit(1)
		}
	}

	// Jalankan seeder data simulasi uji coba (Biologi untuk @teacher)
	if *withDemo {
		if err := database.SeedDemoData(context.Background(), db); err != nil {
			slog.Error("Gagal seeding data simulasi", "error", err)
			os.Exit(1)
		}
	}

	slog.Info("Proses seeding selesai!")
}
