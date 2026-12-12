package assignment

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Service interface {
	GetClassAssignments(ctx context.Context, classID, userID string, userRole UserRole, page, limit int, subjectID ...string) (*PaginatedAssignmentsResponse, error)
	GetAssignmentByID(ctx context.Context, assignmentID, userID string, userRole UserRole) (*AssignmentResponse, error)
	CreateAssignment(ctx context.Context, classID, userID string, userRole UserRole, req CreateAssignmentRequest) (*AssignmentResponse, error)
	UpdateAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole, req UpdateAssignmentRequest) (*AssignmentResponse, error)
	UpdateAssignmentStatus(ctx context.Context, assignmentID, userID string, userRole UserRole, status string) (*AssignmentResponse, error)
	DeleteAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole) error

	GetAssignmentComments(ctx context.Context, assignmentID, userID string, userRole UserRole, page, limit int) (*PaginatedCommentsResponse, error)
	AddComment(ctx context.Context, assignmentID, userID string, userRole UserRole, req CreateCommentRequest) (*CommentDTO, error)
	UpdateComment(ctx context.Context, commentID, userID string, userRole UserRole, content string) (*CommentDTO, error)
	DeleteComment(ctx context.Context, commentID, userID string, userRole UserRole) error
}

type service struct {
	repo Repository
	loc  *time.Location
}

func NewService(repo Repository) Service {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.UTC
	}
	return &service{repo: repo, loc: loc}
}

func (s *service) GetClassAssignments(ctx context.Context, classID, userID string, userRole UserRole, page, limit int, subjectID ...string) (*PaginatedAssignmentsResponse, error) {
	pagination := NormalizePagination(page, limit)

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	data, total, err := s.repo.GetAssignmentsByClassID(ctx, classID, userID, userRole, pagination, subjectID...)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + pagination.Limit - 1) / pagination.Limit
	}

	return &PaginatedAssignmentsResponse{
		Data:       data,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *service) GetAssignmentByID(ctx context.Context, assignmentID, userID string, userRole UserRole) (*AssignmentResponse, error) {
	// Single Clean Authorization Boundary: GetAssignmentByID performs built-in SQL authorization based on role & class membership
	return s.repo.GetAssignmentByID(ctx, assignmentID, userID, userRole)
}

func (s *service) CreateAssignment(ctx context.Context, classID, userID string, userRole UserRole, req CreateAssignmentRequest) (*AssignmentResponse, error) {
	if userRole != RoleTeacher {
		return nil, ErrAssignmentCreateForbidden
	}

	// Class Access Verification: Guarantee Teacher A cannot create assignments in Class B
	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	normalizedReq, err := s.normalizeCreateAssignmentRequest(req)
	if err != nil {
		return nil, err
	}

	return s.repo.CreateAssignment(ctx, classID, userID, normalizedReq)
}

func (s *service) UpdateAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole, req UpdateAssignmentRequest) (*AssignmentResponse, error) {
	existing, err := s.repo.GetAssignmentByID(ctx, assignmentID, userID, userRole)
	if err != nil {
		return nil, err
	}

	if userRole != RoleAdmin && existing.Author.ID != userID {
		return nil, ErrAssignmentForbidden
	}

	normalizedReq, err := s.normalizeUpdateAssignmentRequest(req, existing.Status)
	if err != nil {
		return nil, err
	}

	return s.repo.UpdateAssignment(ctx, assignmentID, userID, userRole, normalizedReq)
}

func (s *service) DeleteAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole) error {
	existing, err := s.repo.GetAssignmentByID(ctx, assignmentID, userID, userRole)
	if err != nil {
		return err
	}

	if userRole != RoleAdmin && existing.Author.ID != userID {
		return ErrAssignmentForbidden
	}

	return s.repo.DeleteAssignment(ctx, assignmentID, userID, userRole)
}

// Modularized Request Normalizers & Domain Validation Engine

type normalizedAssignment struct {
	Title          string
	Description    string
	Type           string
	QuestionMode   string
	SubmissionType string
	DeadlineMode   string
	MaxScore       int
	PassingScore   int
	Status         string
	ParsedDeadline *time.Time
	Questions      []QuestionInput
}

func (s *service) normalizeCreateAssignmentRequest(req CreateAssignmentRequest) (CreateAssignmentRequest, error) {
	norm, err := s.normalizeAssignmentFields(
		req.Title, req.Description, req.Type, req.QuestionMode, req.SubmissionType, req.DeadlineMode,
		req.MaxScore, req.PassingScore, req.Status, req.DeadlineAt, req.Questions, true, "",
	)
	if err != nil {
		return req, err
	}

	req.Title = norm.Title
	req.Description = norm.Description
	req.Type = norm.Type
	req.QuestionMode = norm.QuestionMode
	req.SubmissionType = norm.SubmissionType
	req.DeadlineMode = norm.DeadlineMode
	req.MaxScore = norm.MaxScore
	req.PassingScore = norm.PassingScore
	req.Status = norm.Status
	req.ParsedDeadlineAt = norm.ParsedDeadline
	req.Questions = norm.Questions

	return req, nil
}

func (s *service) normalizeUpdateAssignmentRequest(req UpdateAssignmentRequest, fallbackStatus string) (UpdateAssignmentRequest, error) {
	norm, err := s.normalizeAssignmentFields(
		req.Title, req.Description, req.Type, req.QuestionMode, req.SubmissionType, req.DeadlineMode,
		req.MaxScore, req.PassingScore, req.Status, req.DeadlineAt, req.Questions, false, fallbackStatus,
	)
	if err != nil {
		return req, err
	}

	req.Title = norm.Title
	req.Description = norm.Description
	req.Type = norm.Type
	req.QuestionMode = norm.QuestionMode
	req.SubmissionType = norm.SubmissionType
	req.DeadlineMode = norm.DeadlineMode
	req.MaxScore = norm.MaxScore
	req.PassingScore = norm.PassingScore
	req.Status = norm.Status
	req.ParsedDeadlineAt = norm.ParsedDeadline
	req.Questions = norm.Questions

	return req, nil
}

func (s *service) normalizeAssignmentFields(
	title, description, typ, qMode, subType, dlMode string,
	maxScore, passingScore int, status, deadlineAt string,
	questions []QuestionInput, isCreate bool, fallbackStatus string,
) (*normalizedAssignment, error) {
	normTitle := strings.TrimSpace(title)
	normDesc := strings.TrimSpace(description)

	if normTitle == "" {
		return nil, ErrInvalidAssignmentTitle
	}

	normType := typ
	if normType == "" {
		normType = AssignmentTypeWeekly
	}
	normQMode := qMode
	if normQMode == "" {
		normQMode = QuestionModeStatic
	}
	normSubType := subType
	if normSubType == "" {
		normSubType = SubmissionTypeQuiz
	}
	normDlMode := dlMode
	if normDlMode == "" {
		normDlMode = DeadlineModeSoft
	}

	normMaxScore := maxScore
	if normMaxScore <= 0 {
		normMaxScore = 100
	}
	normPassingScore := passingScore
	if normPassingScore <= 0 {
		normPassingScore = 75
	}
	if normPassingScore > normMaxScore {
		return nil, ErrInvalidPassingScore
	}

	normStatus := status
	if normStatus == "" {
		if isCreate {
			normStatus = AssignmentStatusDraft
		} else if fallbackStatus != "" {
			normStatus = fallbackStatus
		} else {
			normStatus = AssignmentStatusPublished
		}
	}

	var normDlParsed *time.Time
	if strings.TrimSpace(deadlineAt) != "" {
		parsedTime, parseErr := s.parseDeadlineString(strings.TrimSpace(deadlineAt))
		if parseErr != nil {
			return nil, ErrInvalidDeadline
		}
		normDlParsed = parsedTime
	}

	// Validate Question Contents, Options, and Points
	var normQuestions []QuestionInput
	if len(questions) > 0 {
		totalPoints := 0
		normQuestions = make([]QuestionInput, len(questions))

		for i, q := range questions {
			normQ, qErr := validateAndNormalizeQuestion(q)
			if qErr != nil {
				return nil, qErr
			}
			totalPoints += normQ.Points
			normQuestions[i] = normQ
		}

		if totalPoints != normMaxScore {
			return nil, ErrInvalidQuestionPoints
		}
	}

	return &normalizedAssignment{
		Title:          normTitle,
		Description:    normDesc,
		Type:           normType,
		QuestionMode:   normQMode,
		SubmissionType: normSubType,
		DeadlineMode:   normDlMode,
		MaxScore:       normMaxScore,
		PassingScore:   normPassingScore,
		Status:         normStatus,
		ParsedDeadline: normDlParsed,
		Questions:      normQuestions,
	}, nil
}

func validateAndNormalizeQuestion(q QuestionInput) (QuestionInput, error) {
	qText := strings.TrimSpace(q.Text)
	if qText == "" {
		return q, ErrInvalidQuestionText
	}

	qType := q.Type
	if qType == "" {
		qType = QuestionTypeMultipleChoice
	}

	switch qType {
	case QuestionTypeMultipleChoice, QuestionTypeEssay, QuestionTypeTrueFalse, QuestionTypeShortAnswer:
	default:
		return q, ErrInvalidQuestionType
	}

	qPoints := q.Points
	if qPoints <= 0 {
		qPoints = 10
	}

	normOpts := make([]QuestionOptionDTO, len(q.Options))
	seenKeys := make(map[string]bool)
	hasCorrectOption := false

	for j, opt := range q.Options {
		k := strings.TrimSpace(opt.Key)
		v := strings.TrimSpace(opt.Text)

		if k == "" || v == "" {
			return q, ErrInvalidQuestionOptions
		}

		upperKey := strings.ToUpper(k)
		if seenKeys[upperKey] {
			return q, ErrInvalidQuestionOptions
		}
		seenKeys[upperKey] = true

		normOpts[j] = QuestionOptionDTO{Key: k, Text: v}
		if strings.EqualFold(k, strings.TrimSpace(q.CorrectAnswer)) {
			hasCorrectOption = true
		}
	}

	if qType == QuestionTypeMultipleChoice {
		if len(normOpts) < 2 || len(normOpts) > 5 {
			return q, ErrInvalidQuestionOptions
		}
		if !hasCorrectOption {
			return q, ErrInvalidCorrectAnswer
		}
	} else if qType == QuestionTypeTrueFalse {
		correctUpper := strings.ToUpper(strings.TrimSpace(q.CorrectAnswer))
		if correctUpper != "TRUE" && correctUpper != "FALSE" {
			return q, ErrInvalidCorrectAnswer
		}
	} else if qType == QuestionTypeEssay {
		if len(normOpts) > 0 {
			normOpts = []QuestionOptionDTO{}
		}
	}

	return QuestionInput{
		ID:            q.ID,
		Type:          qType,
		Text:          qText,
		Image:         strings.TrimSpace(q.Image),
		Options:       normOpts,
		CorrectAnswer: strings.TrimSpace(q.CorrectAnswer),
		AnswerGuide:   strings.TrimSpace(q.AnswerGuide),
		Points:        qPoints,
	}, nil
}

func (s *service) parseDeadlineString(deadlineStr string) (*time.Time, error) {
	if t, err := time.Parse(time.RFC3339, deadlineStr); err == nil {
		return &t, nil
	}

	loc := s.loc
	if loc == nil {
		var err error
		loc, err = time.LoadLocation("Asia/Jakarta")
		if err != nil {
			return nil, fmt.Errorf("gagal memuat konfigurasi zona waktu aplikasi: %w", err)
		}
	}

	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, f := range formats {
		t, err := time.ParseInLocation(f, deadlineStr, loc)
		if err == nil {
			return &t, nil
		}
	}
	return nil, ErrInvalidDeadline
}

func (s *service) UpdateAssignmentStatus(ctx context.Context, assignmentID, userID string, userRole UserRole, status string) (*AssignmentResponse, error) {
	norm := strings.ToUpper(strings.TrimSpace(status))
	switch norm {
	case AssignmentStatusDraft, AssignmentStatusPublished, AssignmentStatusClosed, AssignmentStatusArchived:
	default:
		return nil, ErrInvalidStatus
	}
	return s.repo.UpdateAssignmentStatus(ctx, assignmentID, userID, userRole, norm)
}

func (s *service) GetAssignmentComments(ctx context.Context, assignmentID, userID string, userRole UserRole, page, limit int) (*PaginatedCommentsResponse, error) {
	classID, err := s.repo.GetAssignmentClassID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	pagination := NormalizePagination(page, limit)
	data, total, err := s.repo.GetPaginatedCommentsByAssignmentID(ctx, assignmentID, pagination)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + pagination.Limit - 1) / pagination.Limit
	}

	return &PaginatedCommentsResponse{
		Data:       data,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *service) AddComment(ctx context.Context, assignmentID, userID string, userRole UserRole, req CreateCommentRequest) (*CommentDTO, error) {
	classID, err := s.repo.GetAssignmentClassID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	cleanContent := strings.TrimSpace(req.Content)
	if cleanContent == "" {
		return nil, ErrInvalidCommentContent
	}
	req.Content = cleanContent

	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		parentID := strings.TrimSpace(*req.ParentID)
		valid, err := s.repo.ValidateCommentParent(ctx, assignmentID, parentID)
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, ErrInvalidParentComment
		}
		req.ParentID = &parentID
	} else {
		req.ParentID = nil
	}

	return s.repo.AddComment(ctx, assignmentID, userID, req)
}

func (s *service) UpdateComment(ctx context.Context, commentID, userID string, userRole UserRole, content string) (*CommentDTO, error) {
	cleanContent := strings.TrimSpace(content)
	if cleanContent == "" {
		return nil, ErrInvalidCommentContent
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

func (s *service) DeleteComment(ctx context.Context, commentID, userID string, userRole UserRole) error {
	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}

	if userRole == RoleAdmin || comment.Author.ID == userID {
		return s.repo.DeleteComment(ctx, commentID)
	}

	if userRole == RoleTeacher {
		classID, err := s.repo.GetAssignmentClassID(ctx, comment.AssignmentID)
		if err != nil {
			return err
		}
		hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
		if err != nil {
			return err
		}
		if hasAccess {
			return s.repo.DeleteComment(ctx, commentID)
		}
	}

	return ErrCommentForbidden
}
