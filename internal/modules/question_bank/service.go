package question_bank

import (
	"context"
	"strings"
)

type Service interface {
	GetBankSoalData(ctx context.Context, userID string, userRole UserRole, topicFilter, typeFilter, searchQuery string) (*QuestionBankListResponse, error)
	CreateTopic(ctx context.Context, userID string, userRole UserRole, req CreateTopicRequest) (*TopicDTO, error)
	UpdateTopic(ctx context.Context, userID string, userRole UserRole, topicID string, req CreateTopicRequest) (*TopicDTO, error)
	DeleteTopic(ctx context.Context, userID string, userRole UserRole, topicID string) error

	CreateQuestion(ctx context.Context, userID string, userRole UserRole, req CreateQuestionRequest) (*QuestionDTO, error)
	UpdateQuestion(ctx context.Context, userID string, userRole UserRole, questionID string, req UpdateQuestionRequest) (*QuestionDTO, error)
	DeleteQuestion(ctx context.Context, userID string, userRole UserRole, questionID string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetBankSoalData(ctx context.Context, userID string, userRole UserRole, topicFilter, typeFilter, searchQuery string) (*QuestionBankListResponse, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrUnauthorizedAccess
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	topics, err := s.repo.GetTopics(ctx, teacherID)
	if err != nil {
		return nil, err
	}

	normType := strings.ToLower(strings.TrimSpace(typeFilter))
	if normType == "pilihan_ganda" || normType == "multiple_choice" {
		normType = "pilihan_ganda"
	} else if normType == "essay" {
		normType = "essay"
	}

	questions, err := s.repo.GetQuestions(ctx, teacherID, topicFilter, normType, searchQuery)
	if err != nil {
		return nil, err
	}

	return &QuestionBankListResponse{
		Topics:    topics,
		Questions: questions,
		Total:     len(questions),
	}, nil
}

func (s *service) CreateTopic(ctx context.Context, userID string, userRole UserRole, req CreateTopicRequest) (*TopicDTO, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrUnauthorizedAccess
	}

	if strings.TrimSpace(req.Name) == "" {
		return nil, ErrInvalidQuestionData
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.repo.CreateTopic(ctx, teacherID, req.Name)
}

func (s *service) UpdateTopic(ctx context.Context, userID string, userRole UserRole, topicID string, req CreateTopicRequest) (*TopicDTO, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrUnauthorizedAccess
	}

	if strings.TrimSpace(req.Name) == "" {
		return nil, ErrInvalidQuestionData
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.repo.UpdateTopic(ctx, teacherID, topicID, req.Name)
}

func (s *service) DeleteTopic(ctx context.Context, userID string, userRole UserRole, topicID string) error {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return ErrUnauthorizedAccess
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return err
	}

	return s.repo.DeleteTopic(ctx, teacherID, topicID)
}

func (s *service) CreateQuestion(ctx context.Context, userID string, userRole UserRole, req CreateQuestionRequest) (*QuestionDTO, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrUnauthorizedAccess
	}

	if strings.TrimSpace(req.QuestionText) == "" {
		return nil, ErrInvalidQuestionData
	}

	if strings.TrimSpace(req.TopicID) == "" && strings.TrimSpace(req.TopicName) == "" {
		return nil, ErrInvalidQuestionData
	}

	normType := strings.ToLower(strings.TrimSpace(req.QuestionType))
	if normType == "pilihan_ganda" || normType == "multiple_choice" {
		req.QuestionType = "pilihan_ganda"
	} else if normType == "essay" {
		req.QuestionType = "essay"
	} else {
		return nil, ErrInvalidQuestionType
	}

	if req.Points <= 0 {
		req.Points = 10
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.repo.CreateQuestion(ctx, teacherID, req)
}

func (s *service) UpdateQuestion(ctx context.Context, userID string, userRole UserRole, questionID string, req UpdateQuestionRequest) (*QuestionDTO, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrUnauthorizedAccess
	}

	if strings.TrimSpace(req.QuestionText) == "" {
		return nil, ErrInvalidQuestionData
	}

	if strings.TrimSpace(req.TopicID) == "" && strings.TrimSpace(req.TopicName) == "" {
		return nil, ErrInvalidQuestionData
	}

	normType := strings.ToLower(strings.TrimSpace(req.QuestionType))
	if normType == "pilihan_ganda" || normType == "multiple_choice" {
		req.QuestionType = "pilihan_ganda"
	} else if normType == "essay" {
		req.QuestionType = "essay"
	} else {
		return nil, ErrInvalidQuestionType
	}

	if req.Points <= 0 {
		req.Points = 10
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.repo.UpdateQuestion(ctx, teacherID, questionID, req)
}

func (s *service) DeleteQuestion(ctx context.Context, userID string, userRole UserRole, questionID string) error {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return ErrUnauthorizedAccess
	}

	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return err
	}

	return s.repo.DeleteQuestion(ctx, teacherID, questionID)
}
