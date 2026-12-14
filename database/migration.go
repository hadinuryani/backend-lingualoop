package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Migration struct {
	Version      int
	Name         string
	Checksum     string
	FilePath     string
	DownFilePath string
}

type MigrationStatus struct {
	Version   int
	Name      string
	Applied   bool
	HasDown   bool
	AppliedAt *time.Time
}

var migrationFileRegex = regexp.MustCompile(`^([0-9]{3})_(.+?)(?:\.(up|down))?\.sql$`)

// RunMigrations menjalankan semua migrasi pending (backward-compatible wrapper untuk RunMigrationsUp).
func RunMigrations(ctx context.Context, db *sql.DB, migrationsDir string) error {
	return RunMigrationsUp(ctx, db, migrationsDir, 0)
}

// RunMigrationsUp menjalankan migrasi pending secara berurutan (steps <= 0 berarti semua pending).
func RunMigrationsUp(ctx context.Context, db *sql.DB, migrationsDir string, steps int) error {
	return withMigrationLock(ctx, db, func(conn *sql.Conn) error {
		applied, migrations, err := loadAndVerifyMigrations(conn, ctx, migrationsDir)
		if err != nil {
			return err
		}
		if len(migrations) == 0 {
			slog.Info("Tidak ada file migrasi ditemukan di: " + migrationsDir)
			return nil
		}

		pending := filterPending(migrations, applied)
		if len(pending) == 0 {
			slog.Info("Database sudah up-to-date. Tidak ada migrasi baru.")
			return nil
		}
		if steps > 0 && steps < len(pending) {
			pending = pending[:steps]
		}

		slog.Info(fmt.Sprintf("Ditemukan %d migrasi yang akan dijalankan (UP)...", len(pending)))
		for _, m := range pending {
			slog.Info(fmt.Sprintf("Menjalankan migrasi UP: %03d (%s)", m.Version, m.Name))
			if err := executeUpMigration(conn, ctx, m); err != nil {
				return fmt.Errorf("gagal menjalankan migrasi %03d: %w", m.Version, err)
			}
			slog.Info(fmt.Sprintf("Berhasil UP: %03d", m.Version))
		}

		slog.Info(fmt.Sprintf("Semua %d migrasi UP berhasil dijalankan!", len(pending)))
		return nil
	})
}

// RunMigrationsDown melakukan rollback migrasi yang sudah diterapkan secara terbalik (steps <= 0 berarti semua).
func RunMigrationsDown(ctx context.Context, db *sql.DB, migrationsDir string, steps int) error {
	return withMigrationLock(ctx, db, func(conn *sql.Conn) error {
		applied, migrations, err := loadAndVerifyMigrations(conn, ctx, migrationsDir)
		if err != nil {
			return err
		}

		var toRollback []Migration
		for i := len(migrations) - 1; i >= 0; i-- {
			m := migrations[i]
			if _, ok := applied[m.Version]; ok {
				toRollback = append(toRollback, m)
			}
		}

		if len(toRollback) == 0 {
			slog.Info("Tidak ada migrasi yang perlu di-rollback.")
			return nil
		}
		if steps > 0 && steps < len(toRollback) {
			toRollback = toRollback[:steps]
		}

		// Validasi pre-flight: pastikan semua migrasi target memiliki file .down.sql sebelum eksekusi.
		for _, m := range toRollback {
			if m.DownFilePath == "" {
				return fmt.Errorf("migrasi %03d (%s) tidak memiliki file rollback '%03d_%s.down.sql'", m.Version, m.Name, m.Version, m.Name)
			}
		}

		slog.Info(fmt.Sprintf("Menjalankan rollback (DOWN) untuk %d migrasi...", len(toRollback)))
		for _, m := range toRollback {
			slog.Info(fmt.Sprintf("Rollback migrasi DOWN: %03d (%s)", m.Version, m.Name))
			if err := executeDownMigration(conn, ctx, m); err != nil {
				return fmt.Errorf("gagal rollback migrasi %03d: %w", m.Version, err)
			}
			slog.Info(fmt.Sprintf("Berhasil DOWN: %03d", m.Version))
		}

		slog.Info(fmt.Sprintf("Semua %d migrasi DOWN berhasil di-rollback!", len(toRollback)))
		return nil
	})
}

// GetMigrationStatus mengembalikan status setiap file migrasi (applied/pending dan ketersediaan .down.sql).
func GetMigrationStatus(ctx context.Context, db *sql.DB, migrationsDir string) ([]MigrationStatus, error) {
	var statuses []MigrationStatus
	err := withMigrationLock(ctx, db, func(conn *sql.Conn) error {
		applied, migrations, err := loadAndVerifyMigrations(conn, ctx, migrationsDir)
		if err != nil {
			return err
		}
		appliedAtMap, err := getAppliedTimestamps(conn, ctx)
		if err != nil {
			return err
		}

		statuses = make([]MigrationStatus, 0, len(migrations))
		for _, m := range migrations {
			_, isApplied := applied[m.Version]
			var ts *time.Time
			if t, ok := appliedAtMap[m.Version]; ok {
				tCopy := t
				ts = &tCopy
			}
			statuses = append(statuses, MigrationStatus{
				Version:   m.Version,
				Name:      m.Name,
				Applied:   isApplied,
				HasDown:   m.DownFilePath != "",
				AppliedAt: ts,
			})
		}
		return nil
	})
	return statuses, err
}

func withMigrationLock(ctx context.Context, db *sql.DB, fn func(conn *sql.Conn) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("gagal mendapatkan koneksi db: %w", err)
	}
	defer conn.Close()

	var lockAcquired int
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(CONCAT('lingualoop_migration_', DATABASE()), 10)").Scan(&lockAcquired); err != nil {
		return fmt.Errorf("gagal mencoba acquire lock: %w", err)
	}
	if lockAcquired != 1 {
		return fmt.Errorf("migration lock sedang digunakan oleh proses lain, harap tunggu")
	}
	defer func() {
		_, _ = conn.ExecContext(ctx, "SELECT RELEASE_LOCK(CONCAT('lingualoop_migration_', DATABASE()))")
	}()

	slog.Info("Migration lock acquired")

	if err := createMigrationsTable(conn, ctx); err != nil {
		return fmt.Errorf("gagal membuat tabel schema_migrations: %w", err)
	}

	return fn(conn)
}

func loadAndVerifyMigrations(conn *sql.Conn, ctx context.Context, migrationsDir string) (map[int]Migration, []Migration, error) {
	applied, err := getAppliedMigrations(conn, ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("gagal mengambil daftar migrasi: %w", err)
	}

	migrations, err := scanMigrationFiles(migrationsDir)
	if err != nil {
		return nil, nil, fmt.Errorf("gagal scan file migrasi: %w", err)
	}

	if len(migrations) > 0 {
		if err := verifyMigrations(migrations, applied); err != nil {
			return nil, nil, fmt.Errorf("verifikasi migrasi gagal: %w", err)
		}
	}

	return applied, migrations, nil
}

func createMigrationsTable(conn *sql.Conn, ctx context.Context) error {
	var columnType string
	err := conn.QueryRowContext(ctx, "SELECT DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME = 'schema_migrations' AND COLUMN_NAME = 'version' AND TABLE_SCHEMA = DATABASE()").Scan(&columnType)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if err == nil && !strings.Contains(strings.ToLower(columnType), "int") {
		slog.Warn("Tabel schema_migrations lama terdeteksi (tipe varchar). Akan dilakukan ALTER TABLE untuk mengupgrade skema migration runner.")
		alterQuery := `
			ALTER TABLE schema_migrations 
			DROP PRIMARY KEY,
			MODIFY COLUMN version INT,
			ADD PRIMARY KEY (version),
			ADD COLUMN checksum CHAR(64) NOT NULL DEFAULT '' AFTER name;
		`
		if _, err := conn.ExecContext(ctx, alterQuery); err != nil {
			return fmt.Errorf("gagal melakukan ALTER TABLE pada schema_migrations: %w", err)
		}
	}

	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INT PRIMARY KEY,
			name       VARCHAR(255) NOT NULL,
			checksum   CHAR(64) NOT NULL,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	_, err = conn.ExecContext(ctx, query)
	return err
}

func getAppliedMigrations(conn *sql.Conn, ctx context.Context) (map[int]Migration, error) {
	applied := make(map[int]Migration)

	rows, err := conn.QueryContext(ctx, "SELECT version, name, checksum FROM schema_migrations ORDER BY version")
	if err != nil {
		return applied, err
	}
	defer rows.Close()

	for rows.Next() {
		var m Migration
		if err := rows.Scan(&m.Version, &m.Name, &m.Checksum); err != nil {
			return applied, err
		}
		applied[m.Version] = m
	}

	return applied, rows.Err()
}

func getAppliedTimestamps(conn *sql.Conn, ctx context.Context) (map[int]time.Time, error) {
	result := make(map[int]time.Time)
	rows, err := conn.QueryContext(ctx, "SELECT version, applied_at FROM schema_migrations")
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var v int
		var t time.Time
		if err := rows.Scan(&v, &t); err != nil {
			return result, err
		}
		result[v] = t
	}
	return result, rows.Err()
}

func scanMigrationFiles(dir string) ([]Migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("tidak dapat membaca folder %s: %w", dir, err)
	}

	byVersion := make(map[int]*Migration)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		filename := entry.Name()
		matches := migrationFileRegex.FindStringSubmatch(filename)
		if len(matches) != 4 {
			return nil, fmt.Errorf("format nama file migrasi tidak valid: %s (Harus sesuai format NNN_nama.sql, NNN_nama.up.sql, atau NNN_nama.down.sql)", filename)
		}

		version, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("gagal parsing versi migrasi dari file %s", filename)
		}
		name := matches[2]
		direction := matches[3]
		if direction == "" {
			direction = "up"
		}

		m, exists := byVersion[version]
		if !exists {
			m = &Migration{Version: version, Name: name}
			byVersion[version] = m
		}

		filePath := filepath.Join(dir, filename)
		if direction == "down" {
			if m.DownFilePath != "" {
				return nil, fmt.Errorf("DUPLICATE DOWN MIGRATION: Versi %03d dipakai oleh '%s' dan '%s'", version, filepath.Base(m.DownFilePath), filename)
			}
			m.DownFilePath = filePath
			continue
		}

		if m.FilePath != "" {
			return nil, fmt.Errorf("DUPLICATE MIGRATION VERSION TERDETEKSI: Versi %03d dipakai oleh '%s' dan '%s'", version, filepath.Base(m.FilePath), filename)
		}
		checksum, err := calculateChecksum(filePath)
		if err != nil {
			return nil, fmt.Errorf("gagal menghitung checksum file %s: %w", filename, err)
		}
		m.Name = name
		m.FilePath = filePath
		m.Checksum = checksum
	}

	migrations := make([]Migration, 0, len(byVersion))
	for _, m := range byVersion {
		if m.FilePath == "" {
			return nil, fmt.Errorf("file rollback '%s' ditemukan tanpa file migrasi UP untuk versi %03d", filepath.Base(m.DownFilePath), m.Version)
		}
		migrations = append(migrations, *m)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

func calculateChecksum(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:]), nil
}

func verifyMigrations(migrations []Migration, applied map[int]Migration) error {
	var maxAppliedVersion int
	for v := range applied {
		if v > maxAppliedVersion {
			maxAppliedVersion = v
		}
	}

	for _, m := range migrations {
		if appliedM, exists := applied[m.Version]; exists {
			if appliedM.Checksum != "" && appliedM.Checksum != m.Checksum {
				return fmt.Errorf("MODIFIED MIGRATION TERDETEKSI: File '%s' (Versi %d) telah diubah setelah dijalankan. Checksum DB: %s, File: %s", m.FilePath, m.Version, appliedM.Checksum, m.Checksum)
			}
		} else if m.Version < maxAppliedVersion {
			return fmt.Errorf("MISSING MIGRATION TERDETEKSI: Versi %d ('%s') terlewat dan ada versi lebih baru yang sudah berjalan di database", m.Version, m.FilePath)
		}
	}

	fileMap := make(map[int]Migration, len(migrations))
	for _, m := range migrations {
		fileMap[m.Version] = m
	}
	for v, appliedM := range applied {
		if _, exists := fileMap[v]; !exists {
			return fmt.Errorf("MISSING FILE TERDETEKSI: Migrasi versi %03d ('%s') tercatat di database tapi file fisiknya tidak ditemukan", v, appliedM.Name)
		}
	}

	return nil
}

func filterPending(all []Migration, applied map[int]Migration) []Migration {
	var pending []Migration
	for _, m := range all {
		if _, exists := applied[m.Version]; !exists {
			pending = append(pending, m)
		}
	}
	return pending
}

func executeUpMigration(conn *sql.Conn, ctx context.Context, m Migration) error {
	sqlContent, err := readNonEmptySQL(m.FilePath)
	if err != nil {
		return err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi migrasi: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, sqlContent); err != nil {
		return fmt.Errorf("gagal menjalankan query migrasi: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migrations (version, name, checksum, applied_at) VALUES (?, ?, ?, ?)",
		m.Version, m.Name, m.Checksum, time.Now(),
	); err != nil {
		return fmt.Errorf("gagal mencatat migrasi ke schema_migrations: %w", err)
	}

	return tx.Commit()
}

func DropAllTables(ctx context.Context, db *sql.DB) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("gagal koneksi database: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0;"); err != nil {
		return fmt.Errorf("gagal menonaktifkan foreign key checks: %w", err)
	}
	defer func() {
		_, _ = conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 1;")
	}()

	rows, err := conn.QueryContext(ctx, `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'
	`)
	if err != nil {
		return fmt.Errorf("gagal mengambil daftar tabel: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err == nil {
			tables = append(tables, tableName)
		}
	}

	for _, table := range tables {
		slog.Info("Dropping table", "table", table)
		if _, err := conn.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS `%s`;", table)); err != nil {
			return fmt.Errorf("gagal drop table %s: %w", table, err)
		}
	}

	slog.Info("Semua tabel di database berhasil di-drop.")
	return nil
}

func executeDownMigration(conn *sql.Conn, ctx context.Context, m Migration) error {
	sqlContent, err := readNonEmptySQL(m.DownFilePath)
	if err != nil {
		return err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi rollback: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, sqlContent); err != nil {
		return fmt.Errorf("gagal menjalankan query rollback: %w", err)
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version = ?", m.Version); err != nil {
		return fmt.Errorf("gagal menghapus catatan versi dari schema_migrations: %w", err)
	}

	return tx.Commit()
}

func readNonEmptySQL(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("gagal membaca file %s: %w", path, err)
	}
	sqlContent := string(content)
	if strings.TrimSpace(sqlContent) == "" {
		return "", fmt.Errorf("file migrasi kosong: %s", path)
	}
	return sqlContent, nil
}
