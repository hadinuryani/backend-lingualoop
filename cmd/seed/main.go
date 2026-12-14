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
	withAdmin := flag.Bool("admin", false, "Seed akun admin saja")
	adminUsername := flag.String("admin-username", "admin", "Username admin yang akan dibuat")
	adminEmail := flag.String("admin-email", "", "Email admin (default: admin@lingualoop.com atau <username>@lingualoop.com)")
	adminPassword := flag.String("admin-password", "admin123", "Password akun admin")
	adminName := flag.String("admin-name", "Administrator LinguaLoop", "Nama lengkap akun admin")

	withTest := flag.Bool("test", false, "Injek akun & data simulasi lengkap untuk kebutuhan testing")
	withDemoLegacy := flag.Bool("demo", false, "Alias untuk --test")

	withWilayah := flag.Bool("wilayah", false, "Seed data CSV wilayah Indonesia (provinsi, kota/kab, kecamatan, kelurahan, kode pos)")
	withLokasi := flag.Bool("lokasi", false, "Alias untuk --wilayah")
	wilayahDir := flag.String("wilayah-dir", filepath.Join("Wilayah-Indonesia-Beserta-Kode-Pos", "CSV"), "Folder CSV wilayah Indonesia")
	skipWilayahLegacy := flag.Bool("skip-wilayah", false, "Flag kompatibilitas lama (lokasi tidak dijalankan jika tidak memakai --wilayah/--lokasi)")

	seedAll := flag.Bool("all", false, "Jalankan semua seeder: admin + lokasi Indonesia + data testing")
	flag.Parse()

	runTest := *withTest || *withDemoLegacy || *seedAll
	runWilayah := (*withWilayah || *withLokasi || *seedAll) && !*skipWilayahLegacy
	runAdmin := *withAdmin || *seedAll || (!runTest && !runWilayah)

	config.LoadConfig()

	db, err := database.ConnectDB()
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("LinguaLoop - Database Seeder", "admin", runAdmin, "wilayah", runWilayah, "test_data", runTest)
	ctx := context.Background()

	if runAdmin {
		opts := database.AdminSeedOptions{
			Username: *adminUsername,
			Email:    *adminEmail,
			Password: *adminPassword,
			FullName: *adminName,
		}
		if err := database.SeedAdmin(ctx, db, opts); err != nil {
			slog.Error("Gagal seeding akun admin", "error", err)
			os.Exit(1)
		}
	}

	if runWilayah {
		if err := database.SeedWilayah(ctx, db, *wilayahDir); err != nil {
			slog.Error("Gagal seeding wilayah Indonesia", "error", err)
			os.Exit(1)
		}
	}

	if runTest {
		if !runAdmin {
			if err := database.SeedAdmin(ctx, db, database.AdminSeedOptions{}); err != nil {
				slog.Error("Gagal memastikan akun admin untuk testing", "error", err)
				os.Exit(1)
			}
		}
		if err := database.SeedDemoData(ctx, db); err != nil {
			slog.Error("Gagal seeding data testing", "error", err)
			os.Exit(1)
		}
	}

	slog.Info("Proses seeding selesai!")
}
