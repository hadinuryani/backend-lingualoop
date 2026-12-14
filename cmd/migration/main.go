package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"backend-lingualoop/config"
	"backend-lingualoop/database"
)

func main() {
	doFresh := flag.Bool("fresh", false, "Hapus semua tabel lalu jalankan ulang migrasi dari awal")
	doUp := flag.Bool("up", false, "Jalankan migrasi pending (default)")
	doDown := flag.Bool("down", false, "Rollback migrasi yang sudah dijalankan (menggunakan file .down.sql)")
	doStatus := flag.Bool("status", false, "Tampilkan status setiap versi migrasi tanpa mengubah database")
	steps := flag.Int("steps", 0, "Jumlah langkah migrasi (up: 0=semua pending; down: default 1 jika tidak diisi)")
	all := flag.Bool("all", false, "Dengan --down: rollback seluruh migrasi yang tercatat secara berurutan")
	dirFlag := flag.String("dir", filepath.Join("database", "migrations"), "Folder file migrasi SQL")
	flag.Parse()

	if *doUp && *doDown {
		slog.Error("Flag --up dan --down tidak boleh dipakai bersamaan")
		os.Exit(1)
	}

	migrationsDir := *dirFlag
	isFresh := *doFresh
	for _, arg := range flag.Args() {
		if arg == "fresh" {
			isFresh = true
		} else if arg != "" {
			migrationsDir = arg
		}
	}

	config.LoadConfig()

	db, err := database.ConnectMigrationDB()
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("LinguaLoop - Database Migration Runner")

	if isFresh {
		slog.Warn("FRESH RESET: Menghapus semua tabel dari database...")
		if err := database.DropAllTables(context.Background(), db); err != nil {
			slog.Error("Gagal drop all tables", "error", err)
			os.Exit(1)
		}
	}

	slog.Info(fmt.Sprintf("Folder migrasi: %s", migrationsDir))

	ctx := context.Background()

	if *doStatus {
		statuses, err := database.GetMigrationStatus(ctx, db, migrationsDir)
		if err != nil {
			slog.Error("Gagal mengambil status migrasi", "error", err)
			os.Exit(1)
		}
		for _, s := range statuses {
			state := "PENDING"
			if s.Applied {
				state = "APPLIED"
			}
			downFlag := "no-down"
			if s.HasDown {
				downFlag = "has-down"
			}
			fmt.Printf("%03d  %-42s  [%-7s]  (%s)\n", s.Version, s.Name, state, downFlag)
		}
		return
	}

	if *doDown {
		downSteps := *steps
		if *all {
			downSteps = 0
		} else if downSteps <= 0 {
			downSteps = 1
		}
		if err := database.RunMigrationsDown(ctx, db, migrationsDir, downSteps); err != nil {
			slog.Error("Rollback migration gagal", "error", err)
			os.Exit(1)
		}
		slog.Info("Rollback migration selesai!")
		return
	}

	if err := database.RunMigrationsUp(ctx, db, migrationsDir, *steps); err != nil {
		slog.Error("Migration gagal", "error", err)
		os.Exit(1)
	}
	slog.Info("Migration selesai!")
}
