package dbutil

import (
	"context"
	"database/sql"
	"math"
	"strings"
)

// QueryRower adalah antarmuka bersama untuk *sql.DB dan *sql.Tx pada operasi QueryRowContext.
type QueryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// RowScanner menyatukan *sql.Row dan *sql.Rows untuk helper pemetaan kolom SQL.
type RowScanner interface {
	Scan(dest ...any) error
}

// BuildInClause menyusun placeholder SQL (?, ?, ...) beserta slice argumennya.
func BuildInClause(ids []string) (string, []any) {
	if len(ids) == 0 {
		return "", []any{}
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	return strings.Join(placeholders, ", "), args
}

// GetStudentIDByUserID mengambil ID siswa aktif berdasarkan user_id.
func GetStudentIDByUserID(ctx context.Context, q QueryRower, userID string) (string, error) {
	var studentID string
	err := q.QueryRowContext(
		ctx,
		`SELECT id FROM students WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&studentID)
	return studentID, err
}

// GetTeacherIDByUserID mengambil ID guru aktif berdasarkan user_id.
func GetTeacherIDByUserID(ctx context.Context, q QueryRower, userID string) (string, error) {
	var teacherID string
	err := q.QueryRowContext(
		ctx,
		`SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&teacherID)
	return teacherID, err
}

// GetActiveAcademicYearSemester mengambil ID tahun ajaran aktif dan kode semester ('GANJIL'/'GENAP').
func GetActiveAcademicYearSemester(ctx context.Context, q QueryRower) (string, string, error) {
	var academicYearID, semesterVal string
	err := q.QueryRowContext(ctx, `
		SELECT id,
		       CASE WHEN sem_genap_status IN ('Aktif', 'Masa Penilaian', 'Siap Ditutup', 'Terkunci') THEN 'GENAP' ELSE 'GANJIL' END
		FROM academic_years
		WHERE status = 'Aktif' AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
	`).Scan(&academicYearID, &semesterVal)
	return academicYearID, semesterVal, err
}

// Round1 membulatkan nilai float ke 1 angka desimal.
func Round1(v float64) float64 {
	return math.Round(v*10) / 10
}
