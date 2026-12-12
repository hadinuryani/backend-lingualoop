package announcement

import (
	"context"
	"database/sql"
	"errors"
)

type Repository interface {
	CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error)
	
	// Announcements
	GetAnnouncementsByClassID(ctx context.Context, classID, currentUserID string, pagination Pagination, subjectID ...string) ([]AnnouncementResponse, int, error)
	GetAnnouncementByID(ctx context.Context, announcementID, currentUserID string) (*AnnouncementResponse, error)
	CreateAnnouncement(ctx context.Context, classID, userID string, req CreateAnnouncementRequest) (*AnnouncementResponse, error)
	UpdateAnnouncement(ctx context.Context, announcementID, currentUserID string, req UpdateAnnouncementRequest) (*AnnouncementResponse, error)
	DeleteAnnouncement(ctx context.Context, announcementID string) error
	
	// Comments
	AddComment(ctx context.Context, announcementID, userID string, req CreateCommentRequest) (*CommentDTO, error)
	UpdateComment(ctx context.Context, commentID, content string) (*CommentDTO, error)
	DeleteComment(ctx context.Context, commentID string) error
	GetCommentByID(ctx context.Context, commentID string) (*CommentDTO, error)
	GetPaginatedCommentsByAnnouncementID(ctx context.Context, announcementID string, pagination Pagination) ([]CommentDTO, int, error)
	ValidateCommentParent(ctx context.Context, announcementID, parentID string) (bool, error)

	// Polls
	GetAnnouncementIDByPollID(ctx context.Context, pollID string) (string, error)
	VotePoll(ctx context.Context, pollID, optionID, userID string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	if userRole == RoleAdmin {
		return true, nil
	}

	if userRole == RoleTeacher {
		query := `
			SELECT 1 FROM classes c 
			WHERE c.id = ? AND c.deleted_at IS NULL AND (
				EXISTS (
					SELECT 1 FROM teachers t
					WHERE t.id = c.homeroom_teacher_id AND t.user_id = ? AND t.deleted_at IS NULL
				)
				OR EXISTS (
					SELECT 1 FROM teacher_subject_classes tsc
					JOIN teachers t2 ON t2.id = tsc.teacher_id
					WHERE tsc.class_id = c.id AND t2.user_id = ? AND tsc.deleted_at IS NULL AND t2.deleted_at IS NULL
				)
			)
			LIMIT 1
		`
		var exists int
		err := r.db.QueryRowContext(ctx, query, classID, userID, userID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	if userRole == RoleStudent {
		query := `
			SELECT 1 FROM student_classes sc
			JOIN students s ON s.id = sc.student_id
			WHERE s.user_id = ? AND sc.class_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
			LIMIT 1
		`
		var exists int
		err := r.db.QueryRowContext(ctx, query, userID, classID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	return false, nil
}
