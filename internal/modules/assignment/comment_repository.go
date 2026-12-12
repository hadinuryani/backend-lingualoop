package assignment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const commentSelectColumns = `
	c.id, c.assignment_id, c.author_user_id,
	COALESCE(t.full_name, s.full_name, u.full_name, '') AS author_name,
	COALESCE(u.role, '') AS author_role,
	COALESCE(t.photo, s.photo, '') AS author_photo,
	c.parent_id, c.content, c.created_at
`

func (r *repository) GetAssignmentClassID(ctx context.Context, assignmentID string) (string, error) {
	var classID string
	query := `
		SELECT ac.class_id
		FROM assignment_classes ac
		JOIN assignments a ON a.id = ac.assignment_id
		WHERE ac.assignment_id = ? AND a.deleted_at IS NULL
		LIMIT 1
	`
	err := r.db.QueryRowContext(ctx, query, assignmentID).Scan(&classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrAssignmentNotFound
		}
		return "", fmt.Errorf("gagal mengambil class_id tugas: %w", err)
	}
	return classID, nil
}

func (r *repository) ValidateCommentParent(ctx context.Context, assignmentID, parentID string) (bool, error) {
	query := `
		SELECT 1 FROM assignment_comments
		WHERE id = ? AND assignment_id = ? AND deleted_at IS NULL
		LIMIT 1
	`
	var exists int
	err := r.db.QueryRowContext(ctx, query, parentID, assignmentID).Scan(&exists)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("gagal validasi parent comment: %w", err)
	}
	return exists == 1, nil
}

func (r *repository) GetCommentByID(ctx context.Context, commentID string) (*CommentDTO, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM assignment_comments c
		JOIN users u ON c.author_user_id = u.id
		LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
		LEFT JOIN students s ON s.user_id = u.id AND s.deleted_at IS NULL
		WHERE c.id = ? AND c.deleted_at IS NULL
		LIMIT 1
	`, commentSelectColumns)

	var c CommentDTO
	var authorID, authorName, authorRole, authorPhoto string
	var parentIDStr sql.NullString
	var createdAt time.Time

	err := r.db.QueryRowContext(ctx, query, commentID).Scan(
		&c.ID, &c.AssignmentID, &authorID, &authorName, &authorRole, &authorPhoto,
		&parentIDStr, &c.Content, &createdAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCommentNotFound
		}
		return nil, fmt.Errorf("gagal mengambil komentar tugas: %w", err)
	}

	c.Author = newAuthorDTO(authorID, authorName, authorRole, authorPhoto)
	c.CreatedAt = createdAt
	c.Date = createdAt.Format("02 Jan 2006 15:04")
	if parentIDStr.Valid {
		val := parentIDStr.String
		c.ParentID = &val
	}
	return &c, nil
}

func (r *repository) GetPaginatedCommentsByAssignmentID(ctx context.Context, assignmentID string, pagination Pagination) ([]CommentDTO, int, error) {
	query := fmt.Sprintf(`
		SELECT %s, COUNT(*) OVER() as total_count
		FROM assignment_comments c
		JOIN users u ON c.author_user_id = u.id
		LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
		LEFT JOIN students s ON s.user_id = u.id AND s.deleted_at IS NULL
		WHERE c.assignment_id = ? AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC
		LIMIT ? OFFSET ?
	`, commentSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, assignmentID, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query komentar tugas: %w", err)
	}
	defer rows.Close()

	var list []CommentDTO
	total := 0
	for rows.Next() {
		var c CommentDTO
		var authorID, authorName, authorRole, authorPhoto string
		var parentIDStr sql.NullString
		var createdAt time.Time

		if err := rows.Scan(
			&c.ID, &c.AssignmentID, &authorID, &authorName, &authorRole, &authorPhoto,
			&parentIDStr, &c.Content, &createdAt, &total,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal scan komentar tugas: %w", err)
		}

		c.Author = newAuthorDTO(authorID, authorName, authorRole, authorPhoto)
		c.CreatedAt = createdAt
		c.Date = createdAt.Format("02 Jan 2006 15:04")
		if parentIDStr.Valid {
			val := parentIDStr.String
			c.ParentID = &val
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal iterasi komentar tugas: %w", err)
	}
	if list == nil {
		list = []CommentDTO{}
	}
	return list, total, nil
}

func (r *repository) AddComment(ctx context.Context, assignmentID, userID string, req CreateCommentRequest) (*CommentDTO, error) {
	commentID := uuid.New().String()
	query := `
		INSERT INTO assignment_comments (id, assignment_id, author_user_id, parent_id, content, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`
	if _, err := r.db.ExecContext(ctx, query, commentID, assignmentID, userID, req.ParentID, req.Content); err != nil {
		return nil, fmt.Errorf("gagal menambahkan komentar tugas: %w", err)
	}
	return r.GetCommentByID(ctx, commentID)
}

func (r *repository) UpdateComment(ctx context.Context, commentID, content string) (*CommentDTO, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE assignment_comments SET content = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`, content, commentID)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui komentar tugas: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return nil, ErrCommentNotFound
	}
	return r.GetCommentByID(ctx, commentID)
}

func (r *repository) DeleteComment(ctx context.Context, commentID string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE assignment_comments SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`, commentID)
	if err != nil {
		return fmt.Errorf("gagal menghapus komentar tugas: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrCommentNotFound
	}
	return nil
}

func (r *repository) UpdateAssignmentStatus(ctx context.Context, assignmentID, userID string, userRole UserRole, status string) (*AssignmentResponse, error) {
	if _, err := r.GetAssignmentByID(ctx, assignmentID, userID, userRole); err != nil {
		return nil, err
	}

	var teacherID string
	if userRole == RoleTeacher {
		if err := r.db.QueryRowContext(ctx, `SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, userID).Scan(&teacherID); err != nil {
			return nil, ErrAssignmentForbidden
		}
		var ownerID string
		if err := r.db.QueryRowContext(ctx, `SELECT teacher_id FROM assignments WHERE id = ? AND deleted_at IS NULL LIMIT 1`, assignmentID).Scan(&ownerID); err != nil {
			return nil, ErrAssignmentNotFound
		}
		if ownerID != teacherID {
			return nil, ErrAssignmentForbidden
		}
	} else if userRole != RoleAdmin {
		return nil, ErrAssignmentForbidden
	}

	if _, err := r.db.ExecContext(ctx, `UPDATE assignments SET status = ?, published_at = CASE WHEN ? = 'PUBLISHED' AND published_at IS NULL THEN NOW() ELSE published_at END, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`, status, status, assignmentID); err != nil {
		return nil, fmt.Errorf("gagal mengubah status tugas: %w", err)
	}

	return r.GetAssignmentByID(ctx, assignmentID, userID, userRole)
}
