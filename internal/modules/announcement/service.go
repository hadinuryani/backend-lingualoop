package announcement

import (
	"context"
	"strings"

	pkgpagination "backend-lingualoop/pkg/pagination"
)

type Service interface {
	GetClassAnnouncements(ctx context.Context, classID, userID string, userRole UserRole, page, limit int, subjectID ...string) (*PaginatedAnnouncementsResponse, error)
	GetAnnouncementByID(ctx context.Context, announcementID, userID string, userRole UserRole) (*AnnouncementResponse, error)
	CreateAnnouncement(ctx context.Context, classID, userID string, userRole UserRole, req CreateAnnouncementRequest) (*AnnouncementResponse, error)
	UpdateAnnouncement(ctx context.Context, announcementID, userID string, userRole UserRole, req UpdateAnnouncementRequest) (*AnnouncementResponse, error)
	DeleteAnnouncement(ctx context.Context, announcementID, userID string, userRole UserRole) error

	AddComment(ctx context.Context, announcementID, userID string, userRole UserRole, req CreateCommentRequest) (*CommentDTO, error)
	GetAnnouncementComments(ctx context.Context, announcementID, userID string, userRole UserRole, page, limit int) (*PaginatedCommentsResponse, error)
	UpdateComment(ctx context.Context, commentID, userID string, userRole UserRole, content string) (*CommentDTO, error)
	DeleteComment(ctx context.Context, commentID, userID string, userRole UserRole) error

	VotePoll(ctx context.Context, pollID, optionID, userID string, userRole UserRole) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetClassAnnouncements(ctx context.Context, classID, userID string, userRole UserRole, page, limit int, subjectID ...string) (*PaginatedAnnouncementsResponse, error) {
	pagination := pkgpagination.Normalize(page, limit, 20, 50)

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	data, total, err := s.repo.GetAnnouncementsByClassID(ctx, classID, userID, pagination, subjectID...)
	if err != nil {
		return nil, err
	}

	totalPages := pkgpagination.TotalPages(total, pagination.Limit)

	return &PaginatedAnnouncementsResponse{
		Data:       data,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *service) GetAnnouncementByID(ctx context.Context, announcementID, userID string, userRole UserRole) (*AnnouncementResponse, error) {
	ann, err := s.repo.GetAnnouncementByID(ctx, announcementID, userID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, ann.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	return ann, nil
}

func (s *service) CreateAnnouncement(ctx context.Context, classID, userID string, userRole UserRole, req CreateAnnouncementRequest) (*AnnouncementResponse, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrAnnouncementCreateForbidden
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	normalizedReq := normalizeCreateAnnouncementRequest(req)
	isTextValid := normalizedReq.Content != ""
	isPollValid := normalizedReq.Poll != nil && normalizedReq.Poll.Question != "" && len(normalizedReq.Poll.Options) >= 2

	if !isTextValid && !isPollValid {
		return nil, ErrInvalidAnnouncementContent
	}

	return s.repo.CreateAnnouncement(ctx, classID, userID, normalizedReq)
}

func (s *service) UpdateAnnouncement(ctx context.Context, announcementID, userID string, userRole UserRole, req UpdateAnnouncementRequest) (*AnnouncementResponse, error) {
	existing, err := s.repo.GetAnnouncementByID(ctx, announcementID, userID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, existing.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess && existing.Author.ID != userID {
		return nil, ErrUnauthorizedAccess
	}

	if userRole != RoleAdmin && userRole != RoleTeacher && existing.Author.ID != userID {
		return nil, ErrAnnouncementForbidden
	}

	normalizedReq := normalizeUpdateAnnouncementRequest(req)

	// Strict Business Rule: If poll has existing votes (> 0 votes), poll structure cannot be edited or removed
	if existing.Poll != nil && existing.Poll.TotalVotes > 0 {
		if normalizedReq.Poll == nil || !isPollOptionsIdentical(existing.Poll, normalizedReq.Poll) {
			return nil, ErrPollHasVotes
		}
	}

	isTextValid := normalizedReq.Content != ""
	isPollValid := normalizedReq.Poll != nil && normalizedReq.Poll.Question != "" && len(normalizedReq.Poll.Options) >= 2

	if !isTextValid && !isPollValid {
		return nil, ErrInvalidAnnouncementContent
	}

	return s.repo.UpdateAnnouncement(ctx, announcementID, userID, normalizedReq)
}

func (s *service) DeleteAnnouncement(ctx context.Context, announcementID, userID string, userRole UserRole) error {
	existing, err := s.repo.GetAnnouncementByID(ctx, announcementID, userID)
	if err != nil {
		return err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, existing.ClassID)
	if err != nil {
		return err
	}
	if !hasAccess && existing.Author.ID != userID {
		return ErrUnauthorizedAccess
	}

	if userRole != RoleAdmin && userRole != RoleTeacher && existing.Author.ID != userID {
		return ErrAnnouncementForbidden
	}

	return s.repo.DeleteAnnouncement(ctx, announcementID)
}

func (s *service) AddComment(ctx context.Context, announcementID, userID string, userRole UserRole, req CreateCommentRequest) (*CommentDTO, error) {
	ann, err := s.repo.GetAnnouncementByID(ctx, announcementID, userID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, ann.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	cleanContent := strings.TrimSpace(req.Content)
	if cleanContent == "" {
		return nil, ErrInvalidAnnouncementContent
	}

	req.Content = cleanContent

	// Validate parent_id if replying to a comment
	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		parentID := strings.TrimSpace(*req.ParentID)
		validParent, err := s.repo.ValidateCommentParent(ctx, announcementID, parentID)
		if err != nil {
			return nil, err
		}
		if !validParent {
			return nil, ErrInvalidParentComment
		}
		req.ParentID = &parentID
	} else {
		req.ParentID = nil
	}

	return s.repo.AddComment(ctx, announcementID, userID, req)
}

func (s *service) GetAnnouncementComments(ctx context.Context, announcementID, userID string, userRole UserRole, page, limit int) (*PaginatedCommentsResponse, error) {
	ann, err := s.repo.GetAnnouncementByID(ctx, announcementID, userID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, ann.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	pagination := pkgpagination.Normalize(page, limit, 20, 50)

	data, total, err := s.repo.GetPaginatedCommentsByAnnouncementID(ctx, announcementID, pagination)
	if err != nil {
		return nil, err
	}

	totalPages := pkgpagination.TotalPages(total, pagination.Limit)

	return &PaginatedCommentsResponse{
		Data:       data,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *service) DeleteComment(ctx context.Context, commentID, userID string, userRole UserRole) error {
	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}

	ann, err := s.repo.GetAnnouncementByID(ctx, comment.AnnouncementID, userID)
	if err != nil {
		return err
	}

	// Permission Policy:
	// Admin -> Can delete any comment
	// Author of comment -> Can delete own comment
	// Teacher of the class -> Can delete comment in their class
	if userRole == RoleAdmin || comment.Author.ID == userID {
		return s.repo.DeleteComment(ctx, commentID)
	}

	if userRole == RoleTeacher {
		hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, ann.ClassID)
		if err != nil {
			return err
		}
		if hasAccess {
			return s.repo.DeleteComment(ctx, commentID)
		}
	}

	return ErrCommentForbidden
}

func (s *service) UpdateComment(ctx context.Context, commentID, userID string, userRole UserRole, content string) (*CommentDTO, error) {
	cleanContent := strings.TrimSpace(content)
	if cleanContent == "" {
		return nil, ErrInvalidAnnouncementContent
	}

	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return nil, err
	}

	if userRole != RoleAdmin && comment.Author.ID != userID {
		return nil, ErrCommentForbidden
	}

	return s.repo.UpdateComment(ctx, commentID, cleanContent)
}

func (s *service) VotePoll(ctx context.Context, pollID, optionID, userID string, userRole UserRole) error {
	cleanOptID := strings.TrimSpace(optionID)
	if cleanOptID == "" {
		return ErrOptionNotFound
	}

	annID, err := s.repo.GetAnnouncementIDByPollID(ctx, pollID)
	if err != nil {
		return err
	}

	ann, err := s.repo.GetAnnouncementByID(ctx, annID, userID)
	if err != nil {
		return err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, ann.ClassID)
	if err != nil {
		return err
	}
	if !hasAccess {
		return ErrUnauthorizedAccess
	}

	return s.repo.VotePoll(ctx, pollID, cleanOptID, userID)
}

// Request Normalizers & Helper Functions

func normalizeCreateAnnouncementRequest(req CreateAnnouncementRequest) CreateAnnouncementRequest {
	req.Content = strings.TrimSpace(req.Content)

	if req.Poll != nil {
		req.Poll.Question = strings.TrimSpace(req.Poll.Question)
		req.Poll.Options = filterValidOptions(req.Poll.Options)
	}

	return req
}

func normalizeUpdateAnnouncementRequest(req UpdateAnnouncementRequest) UpdateAnnouncementRequest {
	req.Content = strings.TrimSpace(req.Content)

	if req.Poll != nil {
		req.Poll.Question = strings.TrimSpace(req.Poll.Question)
		req.Poll.Options = filterValidOptions(req.Poll.Options)
	}

	return req
}

func filterValidOptions(options []string) []string {
	var valid []string
	for _, opt := range options {
		trimmed := strings.TrimSpace(opt)
		if trimmed != "" {
			valid = append(valid, trimmed)
		}
	}
	return valid
}

func isPollOptionsIdentical(oldPoll *PollDTO, newPoll *CreatePollRequest) bool {
	if oldPoll.Question != newPoll.Question {
		return false
	}
	if len(oldPoll.Options) != len(newPoll.Options) {
		return false
	}
	for i, opt := range oldPoll.Options {
		if opt.Text != newPoll.Options[i] {
			return false
		}
	}
	return true
}
