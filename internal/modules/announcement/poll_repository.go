package announcement

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func (r *repository) GetAnnouncementIDByPollID(ctx context.Context, pollID string) (string, error) {
	query := `SELECT announcement_id FROM announcement_polls WHERE id = ?`
	var annID string
	err := r.db.QueryRowContext(ctx, query, pollID).Scan(&annID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrPollNotFound
		}
		return "", fmt.Errorf("gagal mengambil announcement ID dari poll: %w", err)
	}
	return annID, nil
}

func (r *repository) VotePoll(ctx context.Context, pollID, optionID, userID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi vote: %w", err)
	}
	defer tx.Rollback()

	// 1. Verify poll exists
	var annID string
	err = tx.QueryRowContext(ctx, `SELECT announcement_id FROM announcement_polls WHERE id = ?`, pollID).Scan(&annID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPollNotFound
		}
		return fmt.Errorf("gagal verifikasi polling: %w", err)
	}

	// 2. Verify option belongs to poll
	var optExists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM announcement_poll_options WHERE id = ? AND poll_id = ?`, optionID, pollID).Scan(&optExists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOptionNotFound
		}
		return fmt.Errorf("gagal verifikasi opsi polling: %w", err)
	}

	// 3. UPSERT vote
	voteID := uuid.New().String()
	queryVote := `
		INSERT INTO announcement_poll_votes (id, poll_id, option_id, user_id, created_at)
		VALUES (?, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE option_id = VALUES(option_id), created_at = NOW()
	`
	if _, err := tx.ExecContext(ctx, queryVote, voteID, pollID, optionID, userID); err != nil {
		return fmt.Errorf("gagal menyimpan suara: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal commit vote: %w", err)
	}

	return nil
}
