package announcement

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (r *repository) AddComment(ctx context.Context, announcementID, userID string, req CreateCommentRequest) (*CommentDTO, error) {
	commentID := uuid.New().String()
	query := `
		INSERT INTO announcement_comments (id, announcement_id, author_user_id, parent_id, content, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`
	if _, err := r.db.ExecContext(ctx, query, commentID, announcementID, userID, req.ParentID, req.Content); err != nil {
		return nil, fmt.Errorf("gagal menambahkan komentar: %w", err)
	}

	return r.GetCommentByID(ctx, commentID)
}

func (r *repository) ValidateCommentParent(ctx context.Context, announcementID, parentID string) (bool, error) {
	query := `
		SELECT 1 FROM announcement_comments 
		WHERE id = ? AND announcement_id = ? AND deleted_at IS NULL 
		LIMIT 1
	`
	var exists int
	err := r.db.QueryRowContext(ctx, query, parentID, announcementID).Scan(&exists)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("gagal validasi parent comment: %w", err)
	}
	return exists == 1, nil
}

func (r *repository) GetCommentByID(ctx context.Context, commentID string) (*CommentDTO, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM announcement_comments c
		JOIN users u ON c.author_user_id = u.id
		LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
		LEFT JOIN students s ON s.user_id = u.id AND s.deleted_at IS NULL
		WHERE c.id = ? AND c.deleted_at IS NULL
	`, commentSelectColumns)

	var c CommentDTO
	var annID, authorID, authorName, authorRole, authorPhoto string
	var parentIDStr sql.NullString
	var createdAt time.Time

	err := r.db.QueryRowContext(ctx, query, commentID).Scan(
		&c.ID, &annID, &authorID, &authorName, &authorRole, &authorPhoto,
		&parentIDStr, &c.Content, &createdAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCommentNotFound
		}
		return nil, fmt.Errorf("gagal mengambil komentar: %w", err)
	}

	c.AnnouncementID = annID
	c.Author = newAuthorDTO(authorID, authorName, authorRole, authorPhoto)
	c.CreatedAt = createdAt
	c.Date = createdAt.Format("02 Jan 2006 15:04")
	if parentIDStr.Valid {
		val := parentIDStr.String
		c.ParentID = &val
	}

	return &c, nil
}

func (r *repository) GetPaginatedCommentsByAnnouncementID(ctx context.Context, announcementID string, pagination Pagination) ([]CommentDTO, int, error) {
	query := fmt.Sprintf(`
		SELECT 
			%s,
			COUNT(*) OVER() as total_count
		FROM announcement_comments c
		JOIN users u ON c.author_user_id = u.id
		LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
		LEFT JOIN students s ON s.user_id = u.id AND s.deleted_at IS NULL
		WHERE c.announcement_id = ? AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC
		LIMIT ? OFFSET ?
	`, commentSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, announcementID, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query komentar: %w", err)
	}
	defer rows.Close()

	var list []CommentDTO
	total := 0

	for rows.Next() {
		var c CommentDTO
		var annID, authorID, authorName, authorRole, authorPhoto string
		var parentIDStr sql.NullString
		var createdAt time.Time

		err := rows.Scan(
			&c.ID, &annID, &authorID, &authorName, &authorRole, &authorPhoto,
			&parentIDStr, &c.Content, &createdAt, &total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal scan komentar: %w", err)
		}

		c.AnnouncementID = annID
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
		return nil, 0, fmt.Errorf("gagal iterasi komentar: %w", err)
	}

	if list == nil {
		list = []CommentDTO{}
	}

	return list, total, nil
}

func (r *repository) UpdateComment(ctx context.Context, commentID, content string) (*CommentDTO, error) {
	query := `UPDATE announcement_comments SET content = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	res, err := r.db.ExecContext(ctx, query, content, commentID)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui komentar: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return nil, ErrCommentNotFound
	}
	return r.GetCommentByID(ctx, commentID)
}

func (r *repository) DeleteComment(ctx context.Context, commentID string) error {
	query := `UPDATE announcement_comments SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	res, err := r.db.ExecContext(ctx, query, commentID)
	if err != nil {
		return fmt.Errorf("gagal menghapus komentar: %w", err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrCommentNotFound
	}

	return nil
}
