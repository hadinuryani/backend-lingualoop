package announcement

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"backend-lingualoop/pkg/dbutil"
	"github.com/google/uuid"
)

func (r *repository) GetAnnouncementsByClassID(ctx context.Context, classID, currentUserID string, pagination Pagination, subjectID ...string) ([]AnnouncementResponse, int, error) {
	subjFilter := ""
	if len(subjectID) > 0 {
		subjFilter = subjectID[0]
	}

	whereClause := "WHERE a.class_id = ? AND a.deleted_at IS NULL"
	args := []any{classID}
	if subjFilter != "" {
		whereClause += " AND a.subject_id = ?"
		args = append(args, subjFilter)
	}
	args = append(args, pagination.Limit, pagination.Offset)

	// 1. Single query snapshot with COUNT(*) OVER() to avoid race conditions
	annQuery := fmt.Sprintf(`
		SELECT 
			%s,
			COUNT(*) OVER() AS total_count
		FROM class_announcements a
		JOIN users u ON a.author_user_id = u.id
		LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
		LEFT JOIN students s ON s.user_id = u.id AND s.deleted_at IS NULL
		%s
		ORDER BY a.is_pinned DESC, a.created_at DESC
		LIMIT ? OFFSET ?
	`, announcementSelectColumns, whereClause)

	rows, err := r.db.QueryContext(ctx, annQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data pengumuman: %w", err)
	}
	defer rows.Close()

	var list []AnnouncementResponse
	var annIDs []string
	total := 0

	for rows.Next() {
		var ann AnnouncementResponse
		var authorID, authorName, authorRole, authorPhoto string
		var isPinned int
		var createdAt time.Time

		err := rows.Scan(
			&ann.ID, &ann.ClassID, &ann.SubjectID, &authorID, &authorName, &authorRole, &authorPhoto,
			&ann.Content, &isPinned, &createdAt, &total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal scan pengumuman: %w", err)
		}

		ann.IsPinned = isPinned == 1
		ann.Author = newAuthorDTO(authorID, authorName, authorRole, authorPhoto)
		ann.CreatedAt = createdAt
		ann.Date = createdAt.Format("02 Jan 2006 15:04")
		ann.Attachments = []AttachmentDTO{}
		ann.Comments = []CommentDTO{}

		list = append(list, ann)
		annIDs = append(annIDs, ann.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal iterasi pengumuman: %w", err)
	}

	if len(annIDs) == 0 {
		return []AnnouncementResponse{}, 0, nil
	}

	// 2. BATCH QUERY ATTACHMENTS
	attachmentsMap, err := r.batchGetAttachments(ctx, annIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal batch attachments: %w", err)
	}

	// 3. BATCH QUERY POLLS & OPTIONS
	pollsMap, err := r.batchGetPolls(ctx, annIDs, currentUserID)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal batch polls: %w", err)
	}

	// 4. BATCH AGGREGATE COMMENTS COUNT (Fast batch query, 0 comment rows fetched!)
	commentCountsMap, err := r.batchGetCommentsCount(ctx, annIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal batch comments count: %w", err)
	}

	// 5. Merge data in memory
	for i := range list {
		annID := list[i].ID
		if atts, ok := attachmentsMap[annID]; ok {
			list[i].Attachments = atts
		}
		if poll, ok := pollsMap[annID]; ok {
			list[i].Poll = poll
		}
		if cnt, ok := commentCountsMap[annID]; ok {
			list[i].CommentsCount = cnt
		}
	}

	return list, total, nil
}

func (r *repository) GetAnnouncementByID(ctx context.Context, announcementID, currentUserID string) (*AnnouncementResponse, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM class_announcements a
		JOIN users u ON a.author_user_id = u.id
		LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
		LEFT JOIN students s ON s.user_id = u.id AND s.deleted_at IS NULL
		WHERE a.id = ? AND a.deleted_at IS NULL
	`, announcementSelectColumns)

	var ann AnnouncementResponse
	var authorID, authorName, authorRole, authorPhoto string
	var isPinned int
	var createdAt time.Time

	err := r.db.QueryRowContext(ctx, query, announcementID).Scan(
		&ann.ID, &ann.ClassID, &ann.SubjectID, &authorID, &authorName, &authorRole, &authorPhoto,
		&ann.Content, &isPinned, &createdAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAnnouncementNotFound
		}
		return nil, fmt.Errorf("gagal mengambil pengumuman by ID: %w", err)
	}

	ann.IsPinned = isPinned == 1
	ann.Author = newAuthorDTO(authorID, authorName, authorRole, authorPhoto)
	ann.CreatedAt = createdAt
	ann.Date = createdAt.Format("02 Jan 2006 15:04")

	attachmentsMap, err := r.batchGetAttachments(ctx, []string{ann.ID})
	if err != nil {
		return nil, err
	}
	ann.Attachments = attachmentsMap[ann.ID]
	if ann.Attachments == nil {
		ann.Attachments = []AttachmentDTO{}
	}

	pollsMap, err := r.batchGetPolls(ctx, []string{ann.ID}, currentUserID)
	if err != nil {
		return nil, err
	}
	ann.Poll = pollsMap[ann.ID]

	commentCountsMap, err := r.batchGetCommentsCount(ctx, []string{ann.ID})
	if err != nil {
		return nil, err
	}
	ann.CommentsCount = commentCountsMap[ann.ID]
	ann.Comments = []CommentDTO{}

	return &ann, nil
}

func (r *repository) CreateAnnouncement(ctx context.Context, classID, userID string, req CreateAnnouncementRequest) (*AnnouncementResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	var subjectID sql.NullString
	if req.SubjectID != "" {
		subjectID = sql.NullString{String: req.SubjectID, Valid: true}
	} else {
		var autoSubj string
		errSubj := tx.QueryRowContext(ctx, `
			SELECT tsc.subject_id
			FROM teacher_subject_classes tsc
			JOIN teachers t ON t.id = tsc.teacher_id
			WHERE tsc.class_id = ? AND t.user_id = ? AND tsc.deleted_at IS NULL AND t.deleted_at IS NULL
			LIMIT 1
		`, classID, userID).Scan(&autoSubj)
		if errSubj == nil && autoSubj != "" {
			subjectID = sql.NullString{String: autoSubj, Valid: true}
		}
	}

	annID := uuid.New().String()
	queryAnn := `
		INSERT INTO class_announcements (id, class_id, subject_id, author_user_id, content, is_pinned, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 0, NOW(), NOW())
	`
	if _, err := tx.ExecContext(ctx, queryAnn, annID, classID, subjectID, userID, req.Content); err != nil {
		return nil, fmt.Errorf("gagal menyimpan pengumuman: %w", err)
	}

	for _, att := range req.Attachments {
		attID := uuid.New().String()
		attType := att.Type
		if attType == "" {
			attType = "document"
		}
		if len(attType) > 50 {
			attType = attType[:50]
		}
		attName := att.Name
		if attName == "" {
			attName = "File"
		}
		if len(attName) > 255 {
			attName = attName[:255]
		}
		attFilePath := att.FilePath
		if len(attFilePath) > 255 {
			attFilePath = attFilePath[:255]
		}
		attSize := att.Size
		if len(attSize) > 50 {
			attSize = attSize[:50]
		}
		queryAtt := `
			INSERT INTO announcement_attachments (id, announcement_id, type, name, url, file_path, size)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`
		if _, err := tx.ExecContext(ctx, queryAtt, attID, annID, attType, attName, att.URL, attFilePath, attSize); err != nil {
			return nil, fmt.Errorf("gagal menyimpan lampiran: %w", err)
		}
	}

	if req.Poll != nil && len(req.Poll.Options) >= 2 {
		pollID := uuid.New().String()
		pollQuestion := req.Poll.Question
		if len(pollQuestion) > 255 {
			pollQuestion = pollQuestion[:255]
		}
		queryPoll := `INSERT INTO announcement_polls (id, announcement_id, question) VALUES (?, ?, ?)`
		if _, err := tx.ExecContext(ctx, queryPoll, pollID, annID, pollQuestion); err != nil {
			return nil, fmt.Errorf("gagal menyimpan polling: %w", err)
		}

		for idx, optText := range req.Poll.Options {
			optID := uuid.New().String()
			cleanOptText := optText
			if len(cleanOptText) > 255 {
				cleanOptText = cleanOptText[:255]
			}
			queryOpt := `INSERT INTO announcement_poll_options (id, poll_id, option_text, option_order) VALUES (?, ?, ?, ?)`
			if _, err := tx.ExecContext(ctx, queryOpt, optID, pollID, cleanOptText, idx+1); err != nil {
				return nil, fmt.Errorf("gagal menyimpan opsi polling: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return r.GetAnnouncementByID(ctx, annID, userID)
}

func (r *repository) UpdateAnnouncement(ctx context.Context, announcementID, currentUserID string, req UpdateAnnouncementRequest) (*AnnouncementResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	queryAnn := `UPDATE class_announcements SET content = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	res, err := tx.ExecContext(ctx, queryAnn, req.Content, announcementID)
	if err != nil {
		return nil, fmt.Errorf("gagal update pengumuman: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return nil, ErrAnnouncementNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM announcement_attachments WHERE announcement_id = ?`, announcementID); err != nil {
		return nil, fmt.Errorf("gagal mereset lampiran lama: %w", err)
	}

	for _, att := range req.Attachments {
		attID := uuid.New().String()
		attType := att.Type
		if attType == "" {
			attType = "document"
		}
		if len(attType) > 50 {
			attType = attType[:50]
		}
		attName := att.Name
		if attName == "" {
			attName = "File"
		}
		if len(attName) > 255 {
			attName = attName[:255]
		}
		attFilePath := att.FilePath
		if len(attFilePath) > 255 {
			attFilePath = attFilePath[:255]
		}
		attSize := att.Size
		if len(attSize) > 50 {
			attSize = attSize[:50]
		}
		queryAtt := `
			INSERT INTO announcement_attachments (id, announcement_id, type, name, url, file_path, size)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`
		if _, err := tx.ExecContext(ctx, queryAtt, attID, announcementID, attType, attName, att.URL, attFilePath, attSize); err != nil {
			return nil, fmt.Errorf("gagal menyimpan lampiran baru: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM announcement_polls WHERE announcement_id = ?`, announcementID); err != nil {
		return nil, fmt.Errorf("gagal mereset polling lama: %w", err)
	}

	if req.Poll != nil && len(req.Poll.Options) >= 2 {
		pollID := uuid.New().String()
		pollQuestion := req.Poll.Question
		if len(pollQuestion) > 255 {
			pollQuestion = pollQuestion[:255]
		}
		queryPoll := `INSERT INTO announcement_polls (id, announcement_id, question) VALUES (?, ?, ?)`
		if _, err := tx.ExecContext(ctx, queryPoll, pollID, announcementID, pollQuestion); err != nil {
			return nil, fmt.Errorf("gagal menyimpan polling baru: %w", err)
		}

		for idx, optText := range req.Poll.Options {
			optID := uuid.New().String()
			cleanOptText := optText
			if len(cleanOptText) > 255 {
				cleanOptText = cleanOptText[:255]
			}
			queryOpt := `INSERT INTO announcement_poll_options (id, poll_id, option_text, option_order) VALUES (?, ?, ?, ?)`
			if _, err := tx.ExecContext(ctx, queryOpt, optID, pollID, cleanOptText, idx+1); err != nil {
				return nil, fmt.Errorf("gagal menyimpan opsi polling baru: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return r.GetAnnouncementByID(ctx, announcementID, currentUserID)
}

func (r *repository) DeleteAnnouncement(ctx context.Context, announcementID string) error {
	query := `UPDATE class_announcements SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	res, err := r.db.ExecContext(ctx, query, announcementID)
	if err != nil {
		return fmt.Errorf("gagal hapus pengumuman: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrAnnouncementNotFound
	}
	return nil
}

// BATCH HELPERS

func (r *repository) batchGetAttachments(ctx context.Context, annIDs []string) (map[string][]AttachmentDTO, error) {
	result := make(map[string][]AttachmentDTO)
	if len(annIDs) == 0 {
		return result, nil
	}

	inClause, args := dbutil.BuildInClause(annIDs)
	query := fmt.Sprintf(`
		SELECT id, announcement_id, type, name, url, file_path, size 
		FROM announcement_attachments 
		WHERE announcement_id IN (%s)
	`, inClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query batch attachments: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var a AttachmentDTO
		var annID string
		var urlStr, pathStr, sizeStr sql.NullString

		if err := rows.Scan(&a.ID, &annID, &a.Type, &a.Name, &urlStr, &pathStr, &sizeStr); err != nil {
			return nil, fmt.Errorf("gagal scan attachment: %w", err)
		}

		if urlStr.Valid {
			a.URL = urlStr.String
		}
		if pathStr.Valid {
			a.FilePath = pathStr.String
		}
		if sizeStr.Valid {
			a.Size = sizeStr.String
		}

		result[annID] = append(result[annID], a)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi attachments: %w", err)
	}

	return result, nil
}

func (r *repository) batchGetPolls(ctx context.Context, annIDs []string, currentUserID string) (map[string]*PollDTO, error) {
	result := make(map[string]*PollDTO)
	if len(annIDs) == 0 {
		return result, nil
	}

	inClausePolls, argsPolls := dbutil.BuildInClause(annIDs)
	queryPolls := fmt.Sprintf(`
		SELECT id, announcement_id, question 
		FROM announcement_polls 
		WHERE announcement_id IN (%s)
	`, inClausePolls)

	rowsPolls, err := r.db.QueryContext(ctx, queryPolls, argsPolls...)
	if err != nil {
		return nil, fmt.Errorf("gagal query batch polls: %w", err)
	}
	defer rowsPolls.Close()

	pollMapByPollID := make(map[string]*PollDTO)
	var pollIDs []string

	for rowsPolls.Next() {
		var poll PollDTO
		var annID string
		if err := rowsPolls.Scan(&poll.ID, &annID, &poll.Question); err != nil {
			return nil, fmt.Errorf("gagal scan poll: %w", err)
		}

		poll.Options = []PollOptionDTO{}
		pollMapByPollID[poll.ID] = &poll
		result[annID] = &poll
		pollIDs = append(pollIDs, poll.ID)
	}
	if err := rowsPolls.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi polls: %w", err)
	}

	if len(pollIDs) == 0 {
		return result, nil
	}

	inClauseOpts, argsOpts := dbutil.BuildInClause(pollIDs)
	queryOpts := fmt.Sprintf(`
		SELECT 
			o.id, o.poll_id, o.option_text,
			COUNT(v.id) AS votes
		FROM announcement_poll_options o
		LEFT JOIN announcement_poll_votes v ON v.option_id = o.id
		WHERE o.poll_id IN (%s)
		GROUP BY o.id, o.poll_id, o.option_text, o.option_order
		ORDER BY o.option_order ASC
	`, inClauseOpts)

	rowsOpts, err := r.db.QueryContext(ctx, queryOpts, argsOpts...)
	if err != nil {
		return nil, fmt.Errorf("gagal query batch poll options: %w", err)
	}
	defer rowsOpts.Close()

	for rowsOpts.Next() {
		var opt PollOptionDTO
		var pollID string
		if err := rowsOpts.Scan(&opt.ID, &pollID, &opt.Text, &opt.Votes); err != nil {
			return nil, fmt.Errorf("gagal scan poll option: %w", err)
		}

		if poll, ok := pollMapByPollID[pollID]; ok {
			poll.Options = append(poll.Options, opt)
			poll.TotalVotes += opt.Votes
		}
	}
	if err := rowsOpts.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi poll options: %w", err)
	}

	if currentUserID != "" {
		inClauseUserVotes, argsUserVotes := dbutil.BuildInClause(pollIDs)
		queryUserVotes := fmt.Sprintf(`
			SELECT poll_id, option_id 
			FROM announcement_poll_votes 
			WHERE poll_id IN (%s) AND user_id = ?
		`, inClauseUserVotes)
		argsUserVotes = append(argsUserVotes, currentUserID)

		rowsUserVotes, err := r.db.QueryContext(ctx, queryUserVotes, argsUserVotes...)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil vote user: %w", err)
		}
		defer rowsUserVotes.Close()

		for rowsUserVotes.Next() {
			var pollID, optID string
			if err := rowsUserVotes.Scan(&pollID, &optID); err != nil {
				return nil, fmt.Errorf("gagal scan vote user: %w", err)
			}

			if poll, ok := pollMapByPollID[pollID]; ok {
				val := optID
				poll.UserVotedOptionID = &val
			}
		}
		if err := rowsUserVotes.Err(); err != nil {
			return nil, fmt.Errorf("gagal membaca vote user: %w", err)
		}
	}

	return result, nil
}

func (r *repository) batchGetCommentsCount(ctx context.Context, annIDs []string) (map[string]int, error) {
	result := make(map[string]int)
	if len(annIDs) == 0 {
		return result, nil
	}

	inClause, args := dbutil.BuildInClause(annIDs)
	query := fmt.Sprintf(`
		SELECT announcement_id, COUNT(*) AS comments_count
		FROM announcement_comments
		WHERE announcement_id IN (%s) AND deleted_at IS NULL
		GROUP BY announcement_id
	`, inClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query batch comments count: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var annID string
		var count int
		if err := rows.Scan(&annID, &count); err != nil {
			return nil, fmt.Errorf("gagal scan comment count: %w", err)
		}
		result[annID] = count
	}

	return result, rows.Err()
}
