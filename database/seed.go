package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"backend-lingualoop/pkg/security"
	"github.com/google/uuid"
)

// AdminSeedOptions mengatur kredensial akun admin yang akan dibuat oleh SeedAdmin.
type AdminSeedOptions struct {
	Username string
	Email    string
	Password string
	FullName string
}

func (o AdminSeedOptions) withDefaults() AdminSeedOptions {
	o.Username = strings.TrimSpace(o.Username)
	o.Email = strings.TrimSpace(o.Email)
	o.FullName = strings.TrimSpace(o.FullName)

	if o.Username == "" {
		o.Username = "admin"
	}
	if o.Email == "" {
		if o.Username == "admin" {
			o.Email = "admin@lingualoop.com"
		} else {
			o.Email = o.Username + "@lingualoop.com"
		}
	}
	if o.Password == "" {
		o.Password = "admin123"
	}
	if o.FullName == "" {
		o.FullName = "Administrator LinguaLoop"
	}
	return o
}

// SeedAdmin hanya membuat akun admin (tanpa akun demo teacher/student ataupun data testing).
func SeedAdmin(ctx context.Context, db *sql.DB, opts AdminSeedOptions) error {
	cfg := opts.withDefaults()
	slog.Info("Memeriksa dan menyiapkan akun admin...", "username", cfg.Username, "email", cfg.Email)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi seeder admin: %w", err)
	}
	defer tx.Rollback()

	var exists bool
	if cfg.Username == "admin" && cfg.Email == "admin@lingualoop.com" {
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE role = 'admin' AND deleted_at IS NULL LIMIT 1)").Scan(&exists); err != nil {
			return fmt.Errorf("gagal memeriksa akun admin: %w", err)
		}
	} else {
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE (username = ? OR email = ?) AND deleted_at IS NULL LIMIT 1)", cfg.Username, cfg.Email).Scan(&exists); err != nil {
			return fmt.Errorf("gagal memeriksa akun admin '%s': %w", cfg.Username, err)
		}
	}

	if exists {
		slog.Info("Akun admin sudah ada, seeding admin dilewati.", "username", cfg.Username)
		return nil
	}

	hashedPassword, err := security.HashPassword(cfg.Password)
	if err != nil {
		return fmt.Errorf("gagal hash password admin: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO users (id, email, username, password_hash, full_name, role, is_active)
		VALUES (?, ?, ?, ?, ?, 'admin', true)
	`, uuid.New().String(), cfg.Email, cfg.Username, hashedPassword, cfg.FullName)
	if err != nil {
		return fmt.Errorf("gagal insert admin: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal commit transaksi seeder admin: %w", err)
	}

	slog.Info("Admin Created", "username", cfg.Username, "email", cfg.Email)
	return nil
}

// SeedDefaultTestUsers menyiapkan akun @teacher dan @student bawaan untuk kebutuhan testing.
func SeedDefaultTestUsers(ctx context.Context, db *sql.DB) error {
	slog.Info("Memeriksa dan membuat akun testing default (@teacher & @student)...")

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi seeder akun testing: %w", err)
	}
	defer tx.Rollback()

	var exists bool
	_ = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM teachers LIMIT 1)").Scan(&exists)
	if !exists {
		_, _ = tx.ExecContext(ctx, "DELETE FROM users WHERE email = 'teacher@lingualoop.com'")
	}

	_ = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM students LIMIT 1)").Scan(&exists)
	if !exists {
		_, _ = tx.ExecContext(ctx, "DELETE FROM users WHERE email = 'student@lingualoop.com'")
	}

	insertUserQuery := `
		INSERT INTO users (id, email, username, password_hash, full_name, role, is_active)
		VALUES (?, ?, ?, ?, ?, ?, true)
	`

	_ = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE role = 'teacher' AND deleted_at IS NULL LIMIT 1)").Scan(&exists)
	if !exists {
		teacherUserID := uuid.New().String()
		tEmail := "teacher@lingualoop.com"
		tUsername := "teacher"
		tFullName := "Guru LinguaLoop"
		tPassword := "teacher123"
		tHashedPassword, err := security.HashPassword(tPassword)
		if err != nil {
			return fmt.Errorf("gagal hash password teacher: %w", err)
		}

		if _, err := tx.ExecContext(ctx, insertUserQuery, teacherUserID, tEmail, tUsername, tHashedPassword, tFullName, "teacher"); err != nil {
			return fmt.Errorf("gagal insert teacher ke users: %w", err)
		}

		teacherID := uuid.New().String()
		if _, err := tx.ExecContext(ctx, "INSERT INTO teachers (id, user_id, nip, full_name, gender, status) VALUES (?, ?, ?, ?, ?, ?)",
			teacherID, teacherUserID, "T-10001", tFullName, "L", "ACTIVE"); err != nil {
			return fmt.Errorf("gagal insert teacher profile: %w", err)
		}

		slog.Info("Default Teacher Created", "email", tEmail, "username", tUsername)
	}

	_ = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE role = 'student' AND deleted_at IS NULL LIMIT 1)").Scan(&exists)
	if !exists {
		studentUserID := uuid.New().String()
		sEmail := "student@lingualoop.com"
		sUsername := "student"
		sFullName := "Siswa LinguaLoop"
		sPassword := "student123"
		sHashedPassword, err := security.HashPassword(sPassword)
		if err != nil {
			return fmt.Errorf("gagal hash password student: %w", err)
		}

		if _, err := tx.ExecContext(ctx, insertUserQuery, studentUserID, sEmail, sUsername, sHashedPassword, sFullName, "student"); err != nil {
			return fmt.Errorf("gagal insert student ke users: %w", err)
		}

		studentID := uuid.New().String()
		if _, err := tx.ExecContext(ctx, "INSERT INTO students (id, user_id, nis, full_name, gender, status) VALUES (?, ?, ?, ?, ?, ?)",
			studentID, studentUserID, "S-20001", sFullName, "P", "ACTIVE"); err != nil {
			return fmt.Errorf("gagal insert student profile: %w", err)
		}

		slog.Info("Default Student Created", "email", sEmail, "username", sUsername)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal commit transaksi seeder akun testing: %w", err)
	}
	return nil
}

// SeedUsers menyiapkan admin + akun testing default (backward-compatible wrapper).
func SeedUsers(ctx context.Context, db *sql.DB) error {
	if err := SeedAdmin(ctx, db, AdminSeedOptions{}); err != nil {
		return err
	}
	return SeedDefaultTestUsers(ctx, db)
}
