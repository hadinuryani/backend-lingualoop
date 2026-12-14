package gradebook

import (
	"context"

	pkgpagination "backend-lingualoop/pkg/pagination"
)

type Service interface {
	GetClassGradebook(ctx context.Context, classID, userID string, userRole UserRole, subjectID ...string) (*ClassGradebookResponse, error)
	GetAssignmentSubmissions(ctx context.Context, assignmentID, userID string, userRole UserRole, page, limit int, statusFilter string) (*PaginatedSubmissionsResponse, error)
	GetSubmissionByID(ctx context.Context, submissionID, userID string, userRole UserRole) (*SubmissionDetailResponse, error)
	GradeSubmission(ctx context.Context, submissionID, teacherUserID string, userRole UserRole, req GradeSubmissionRequest) (*SubmissionDetailResponse, error)
	SubmitAssignment(ctx context.Context, assignmentID, studentUserID string, userRole UserRole, req SubmitAssignmentRequest) (*SubmissionDetailResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetClassGradebook(ctx context.Context, classID, userID string, userRole UserRole, subjectID ...string) (*ClassGradebookResponse, error) {
	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	return s.repo.GetClassGradebook(ctx, classID, userID, userRole, subjectID...)
}

func (s *service) GetAssignmentSubmissions(ctx context.Context, assignmentID, userID string, userRole UserRole, page, limit int, statusFilter string) (*PaginatedSubmissionsResponse, error) {
	pagination := pkgpagination.Normalize(page, limit, 10, 100)

	// Assignment Access Verification: Prevents IDOR & Broken Access Control
	hasAccess, err := s.repo.CheckAssignmentAccess(ctx, userID, userRole, assignmentID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	data, total, err := s.repo.GetAssignmentSubmissions(ctx, assignmentID, userID, userRole, pagination, statusFilter)
	if err != nil {
		return nil, err
	}

	totalPages := pkgpagination.TotalPages(total, pagination.Limit)

	return &PaginatedSubmissionsResponse{
		Data:       data,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *service) GetSubmissionByID(ctx context.Context, submissionID, userID string, userRole UserRole) (*SubmissionDetailResponse, error) {
	sub, err := s.repo.GetSubmissionByID(ctx, submissionID, userID, userRole)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, sub.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	return sub, nil
}

func (s *service) GradeSubmission(ctx context.Context, submissionID, teacherUserID string, userRole UserRole, req GradeSubmissionRequest) (*SubmissionDetailResponse, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrGradeForbidden
	}

	sub, err := s.repo.GetSubmissionByID(ctx, submissionID, teacherUserID, userRole)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, teacherUserID, userRole, sub.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	if req.TotalScore < 0 || req.TotalScore > float64(sub.MaxScore) {
		return nil, ErrInvalidGradeScore
	}

	return s.repo.GradeSubmission(ctx, submissionID, teacherUserID, userRole, req)
}

func (s *service) SubmitAssignment(ctx context.Context, assignmentID, studentUserID string, userRole UserRole, req SubmitAssignmentRequest) (*SubmissionDetailResponse, error) {
	if userRole != RoleStudent {
		return nil, ErrUnauthorizedAccess
	}

	if req.SubmittedFileURL == "" && req.SubmittedFileName == "" && len(req.Answers) == 0 {
		return nil, ErrEmptySubmission
	}

	return s.repo.SubmitAssignment(ctx, assignmentID, studentUserID, req)
}
