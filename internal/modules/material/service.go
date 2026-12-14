package material

import (
	"context"
	"strings"

	pkgpagination "backend-lingualoop/pkg/pagination"
)

type Service interface {
	GetClassMaterials(ctx context.Context, classID, userID string, userRole UserRole, page, limit int, subjectID ...string) (*PaginatedMaterialsResponse, error)
	GetMaterialByID(ctx context.Context, materialID, userID string, userRole UserRole) (*MaterialResponse, error)
	CreateMaterial(ctx context.Context, classID, userID string, userRole UserRole, req CreateMaterialRequest) (*MaterialResponse, error)
	UpdateMaterial(ctx context.Context, materialID, userID string, userRole UserRole, req UpdateMaterialRequest) (*MaterialResponse, error)
	DeleteMaterial(ctx context.Context, materialID, userID string, userRole UserRole) error

	CreateTopic(ctx context.Context, classID, userID string, userRole UserRole, req CreateTopicRequest) (*TopicResponse, error)
	RenameTopic(ctx context.Context, classID, userID string, userRole UserRole, req RenameTopicRequest) error
	DeleteTopic(ctx context.Context, classID, topic, userID string, userRole UserRole) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetClassMaterials(ctx context.Context, classID, userID string, userRole UserRole, page, limit int, subjectID ...string) (*PaginatedMaterialsResponse, error) {
	pagination := pkgpagination.Normalize(page, limit, 20, 50)

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	data, total, err := s.repo.GetMaterialsByClassID(ctx, classID, pagination, subjectID...)
	if err != nil {
		return nil, err
	}

	topics, err := s.repo.GetClassTopics(ctx, classID, subjectID...)
	if err != nil {
		return nil, err
	}

	totalPages := pkgpagination.TotalPages(total, pagination.Limit)

	return &PaginatedMaterialsResponse{
		Data:       data,
		Topics:     topics,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *service) GetMaterialByID(ctx context.Context, materialID, userID string, userRole UserRole) (*MaterialResponse, error) {
	mat, err := s.repo.GetMaterialByID(ctx, materialID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, mat.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	return mat, nil
}

func (s *service) CreateMaterial(ctx context.Context, classID, userID string, userRole UserRole, req CreateMaterialRequest) (*MaterialResponse, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrMaterialCreateForbidden
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	normalizedReq := normalizeCreateMaterialRequest(req)
	if normalizedReq.Title == "" {
		return nil, ErrInvalidMaterialTitle
	}

	return s.repo.CreateMaterial(ctx, classID, userID, normalizedReq)
}

func (s *service) UpdateMaterial(ctx context.Context, materialID, userID string, userRole UserRole, req UpdateMaterialRequest) (*MaterialResponse, error) {
	existing, err := s.repo.GetMaterialByID(ctx, materialID)
	if err != nil {
		return nil, err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, existing.ClassID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	if userRole != RoleAdmin && existing.Author.ID != userID {
		return nil, ErrMaterialForbidden
	}

	normalizedReq := normalizeUpdateMaterialRequest(req)
	if normalizedReq.Title == "" {
		return nil, ErrInvalidMaterialTitle
	}

	return s.repo.UpdateMaterial(ctx, materialID, normalizedReq)
}

func (s *service) DeleteMaterial(ctx context.Context, materialID, userID string, userRole UserRole) error {
	existing, err := s.repo.GetMaterialByID(ctx, materialID)
	if err != nil {
		return err
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, existing.ClassID)
	if err != nil {
		return err
	}
	if !hasAccess {
		return ErrUnauthorizedAccess
	}

	if userRole != RoleAdmin && existing.Author.ID != userID {
		return ErrMaterialForbidden
	}

	return s.repo.DeleteMaterial(ctx, materialID)
}

func (s *service) CreateTopic(ctx context.Context, classID, userID string, userRole UserRole, req CreateTopicRequest) (*TopicResponse, error) {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return nil, ErrMaterialCreateForbidden
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, ErrUnauthorizedAccess
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalidTopicName
	}

	if name == "Tidak ada topik" {
		return nil, ErrDefaultTopicProtected
	}

	exists, err := s.repo.TopicExists(ctx, classID, name, req.SubjectID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrTopicAlreadyExists
	}

	return s.repo.CreateTopic(ctx, classID, name, req.SubjectID)
}

func (s *service) RenameTopic(ctx context.Context, classID, userID string, userRole UserRole, req RenameTopicRequest) error {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return ErrMaterialForbidden
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return err
	}
	if !hasAccess {
		return ErrUnauthorizedAccess
	}

	oldTopic := strings.TrimSpace(req.OldTopic)
	newTopic := strings.TrimSpace(req.NewTopic)

	if oldTopic == "Tidak ada topik" || newTopic == "Tidak ada topik" {
		return ErrDefaultTopicProtected
	}

	// Check if new name already exists
	exists, err := s.repo.TopicExists(ctx, classID, newTopic, req.SubjectID)
	if err != nil {
		return err
	}
	if exists {
		return ErrTopicAlreadyExists
	}

	return s.repo.RenameTopic(ctx, classID, oldTopic, newTopic)
}

func (s *service) DeleteTopic(ctx context.Context, classID, topic, userID string, userRole UserRole) error {
	if userRole != RoleTeacher && userRole != RoleAdmin {
		return ErrMaterialForbidden
	}

	hasAccess, err := s.repo.CheckClassAccess(ctx, userID, userRole, classID)
	if err != nil {
		return err
	}
	if !hasAccess {
		return ErrUnauthorizedAccess
	}

	cleanTopic := strings.TrimSpace(topic)
	if cleanTopic == "Tidak ada topik" {
		return ErrDefaultTopicProtected
	}

	return s.repo.DeleteTopic(ctx, classID, cleanTopic)
}

// Request Normalizers

func normalizeCreateMaterialRequest(req CreateMaterialRequest) CreateMaterialRequest {
	req.Title = strings.TrimSpace(req.Title)
	req.Topic = strings.TrimSpace(req.Topic)
	if req.Topic == "" {
		req.Topic = "Tidak ada topik"
	}
	req.Description = strings.TrimSpace(req.Description)

	// Canonicalize Attachment URL / FilePath
	for i := range req.Attachments {
		req.Attachments[i].Name = strings.TrimSpace(req.Attachments[i].Name)
		if req.Attachments[i].URL == "" {
			req.Attachments[i].URL = req.Attachments[i].FilePath
		}
	}

	return req
}

func normalizeUpdateMaterialRequest(req UpdateMaterialRequest) UpdateMaterialRequest {
	req.Title = strings.TrimSpace(req.Title)
	req.Topic = strings.TrimSpace(req.Topic)
	if req.Topic == "" {
		req.Topic = "Tidak ada topik"
	}
	req.Description = strings.TrimSpace(req.Description)

	for i := range req.Attachments {
		req.Attachments[i].Name = strings.TrimSpace(req.Attachments[i].Name)
		if req.Attachments[i].URL == "" {
			req.Attachments[i].URL = req.Attachments[i].FilePath
		}
	}

	return req
}
