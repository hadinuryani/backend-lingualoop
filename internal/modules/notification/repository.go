package notification

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Repository interface {
	GetStudentIDByUserID(ctx context.Context, userID string) (string, error)
	GetNotificationsByStudentID(ctx context.Context, studentID string) ([]StudentNotification, error)
	MarkAsRead(ctx context.Context, studentID, notificationID string) error
	MarkAllAsRead(ctx context.Context, studentID string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetStudentIDByUserID(ctx context.Context, userID string) (string, error) {
	var studentID string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM students WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&studentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrStudentNotFound
		}
		return "", fmt.Errorf("gagal mengambil ID siswa: %w", err)
	}
	return studentID, nil
}

func (r *repository) GetNotificationsByStudentID(ctx context.Context, studentID string) ([]StudentNotification, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id, student_id, type, category_label, subject_name, title, message,
			is_urgent, COALESCE(target_route, ''), COALESCE(target_id, ''), is_read, read_at, created_at
		FROM student_notifications
		WHERE student_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT 100
	`, studentID)
	if err != nil {
		return nil, fmt.Errorf("gagal query notifikasi siswa: %w", err)
	}
	defer rows.Close()

	list := []StudentNotification{}
	for rows.Next() {
		var n StudentNotification
		var readAt sql.NullTime
		if err := rows.Scan(
			&n.ID, &n.StudentID, &n.Type, &n.CategoryLabel, &n.SubjectName, &n.Title, &n.Message,
			&n.IsUrgent, &n.TargetRoute, &n.TargetID, &n.IsRead, &readAt, &n.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal scan notifikasi siswa: %w", err)
		}
		if readAt.Valid {
			t := readAt.Time
			n.ReadAt = &t
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *repository) MarkAsRead(ctx context.Context, studentID, notificationID string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE student_notifications
		SET is_read = TRUE, read_at = COALESCE(read_at, NOW()), updated_at = NOW()
		WHERE id = ? AND student_id = ? AND deleted_at IS NULL
	`, notificationID, studentID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui status baca notifikasi: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrNotificationNotFound
	}
	return nil
}

func (r *repository) MarkAllAsRead(ctx context.Context, studentID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE student_notifications
		SET is_read = TRUE, read_at = COALESCE(read_at, NOW()), updated_at = NOW()
		WHERE student_id = ? AND is_read = FALSE AND deleted_at IS NULL
	`, studentID)
	if err != nil {
		return fmt.Errorf("gagal menandai seluruh notifikasi terbaca: %w", err)
	}
	return nil
}
