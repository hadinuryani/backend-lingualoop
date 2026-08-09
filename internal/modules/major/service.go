package major

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"backend-lingualoop/internal/modules/file"
	"backend-lingualoop/pkg/storage"
	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context) ([]*MajorResponse, error)
	Create(ctx context.Context, req MajorRequest) (*MajorResponse, error)
	Update(ctx context.Context, id string, req MajorRequest) (*MajorResponse, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo     Repository
	fileRepo file.Repository
	storage  storage.Storage
}

func NewService(repo Repository, fileRepo file.Repository, store storage.Storage) Service {
	return &service{
		repo:     repo,
		fileRepo: fileRepo,
		storage:  store,
	}
}

func (s *service) processBase64Logo(ctx context.Context, base64Data string) (*string, error) {
	if base64Data == "" {
		return nil, nil
	}

	if !strings.HasPrefix(base64Data, "data:image/") {
		return nil, nil
	}

	parts := strings.SplitN(base64Data, ",", 2)
	if len(parts) != 2 {
		return nil, nil
	}

	header := parts[0]
	dataStr := parts[1]

	var mimeType string
	var ext string
	if strings.Contains(header, "image/png") {
		mimeType = "image/png"
		ext = ".png"
	} else if strings.Contains(header, "image/jpeg") || strings.Contains(header, "image/jpg") {
		mimeType = "image/jpeg"
		ext = ".jpg"
	} else if strings.Contains(header, "image/webp") {
		mimeType = "image/webp"
		ext = ".webp"
	} else {
		mimeType = "image/png"
		ext = ".png"
	}

	decoded, err := base64.StdEncoding.DecodeString(dataStr)
	if err != nil {
		return nil, fmt.Errorf("gagal decode logo base64: %w", err)
	}

	reader := bytes.NewReader(decoded)
	info, err := s.storage.Save(ctx, reader, "public/majors", "logo"+ext, mimeType)
	if err != nil {
		return nil, fmt.Errorf("gagal simpan logo ke storage: %w", err)
	}

	now := time.Now()
	fileObj := &file.File{
		ID:           uuid.New().String(),
		ResourceType: "major_logo",
		StoragePath:  info.Path,
		OriginalName: "logo" + ext,
		MimeType:     mimeType,
		SizeBytes:    info.Size,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if s.fileRepo != nil {
		if err := s.fileRepo.Create(ctx, fileObj); err != nil {
			return nil, fmt.Errorf("gagal simpan file metadata: %w", err)
		}
	}

	return &fileObj.ID, nil
}

func (s *service) GetAll(ctx context.Context) ([]*MajorResponse, error) {
	majors, err := s.repo.FindAll(ctx)
	if err != nil {
		slog.Error("Failed to query majors", "error", err)
		return nil, ErrSystemFail
	}

	var responses []*MajorResponse
	for _, m := range majors {
		responses = append(responses, s.mapEntityToDTO(m))
	}

	if responses == nil {
		responses = []*MajorResponse{}
	}

	return responses, nil
}

func (s *service) Create(ctx context.Context, req MajorRequest) (*MajorResponse, error) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)

	existingCode, err := s.repo.FindByCode(ctx, req.Code)
	if err != nil && !errors.Is(err, ErrMajorNotFound) {
		slog.Error("Failed to query major by code", "error", err, "code", req.Code)
		return nil, ErrSystemFail
	}
	if existingCode != nil {
		return nil, ErrCodeExists
	}

	existingName, err := s.repo.FindByName(ctx, req.Name)
	if err != nil && !errors.Is(err, ErrMajorNotFound) {
		slog.Error("Failed to query major by name", "error", err, "name", req.Name)
		return nil, ErrSystemFail
	}
	if existingName != nil {
		return nil, ErrNameExists
	}

	var logoFileID *string
	if req.LogoFileID != "" {
		logoFileID = &req.LogoFileID
	} else if req.Logo != "" {
		savedID, err := s.processBase64Logo(ctx, req.Logo)
		if err != nil {
			slog.Error("Failed to process base64 major logo", "error", err)
		} else if savedID != nil {
			logoFileID = savedID
		}
	}

	now := time.Now()
	newMajor := &Major{
		ID:          uuid.New().String(),
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		LogoFileID:  logoFileID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, newMajor); err != nil {
		slog.Error("Failed to insert major", "error", err, "code", req.Code)
		return nil, ErrSystemFail
	}

	// Refetch to get LogoPath joined
	createdMajor, err := s.repo.FindByID(ctx, newMajor.ID)
	if err == nil && createdMajor != nil {
		return s.mapEntityToDTO(createdMajor), nil
	}

	return s.mapEntityToDTO(newMajor), nil
}

func (s *service) Update(ctx context.Context, id string, req MajorRequest) (*MajorResponse, error) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)

	existingMajor, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrMajorNotFound) {
			return nil, ErrMajorNotFound
		}
		slog.Error("Failed to find major by ID", "error", err, "id", id)
		return nil, ErrSystemFail
	}

	if req.Code != existingMajor.Code {
		checkCode, err := s.repo.FindByCode(ctx, req.Code)
		if err != nil && !errors.Is(err, ErrMajorNotFound) {
			slog.Error("Failed to check code unique on update", "error", err, "code", req.Code)
			return nil, ErrSystemFail
		}
		if checkCode != nil && checkCode.ID != id {
			return nil, ErrCodeExists
		}
	}

	if req.Name != existingMajor.Name {
		checkName, err := s.repo.FindByName(ctx, req.Name)
		if err != nil && !errors.Is(err, ErrMajorNotFound) {
			slog.Error("Failed to check name unique on update", "error", err, "name", req.Name)
			return nil, ErrSystemFail
		}
		if checkName != nil && checkName.ID != id {
			return nil, ErrNameExists
		}
	}

	var logoFileID *string = existingMajor.LogoFileID
	if req.LogoFileID != "" {
		logoFileID = &req.LogoFileID
	} else if req.Logo != "" {
		if strings.HasPrefix(req.Logo, "data:image/") {
			savedID, err := s.processBase64Logo(ctx, req.Logo)
			if err != nil {
				slog.Error("Failed to process base64 major logo on update", "error", err)
			} else if savedID != nil {
				logoFileID = savedID
			}
		}
	} else if req.Logo == "" && req.LogoFileID == "" {
		logoFileID = nil
	}

	existingMajor.Code = strings.ToUpper(req.Code)
	existingMajor.Name = req.Name
	existingMajor.Description = req.Description
	existingMajor.LogoFileID = logoFileID
	existingMajor.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, existingMajor); err != nil {
		if errors.Is(err, ErrMajorNotFound) {
			return nil, ErrMajorNotFound
		}
		slog.Error("Failed to update major", "error", err, "id", id)
		return nil, ErrSystemFail
	}

	updatedMajor, err := s.repo.FindByID(ctx, id)
	if err == nil && updatedMajor != nil {
		return s.mapEntityToDTO(updatedMajor), nil
	}

	return s.mapEntityToDTO(existingMajor), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, ErrMajorNotFound) {
			return ErrMajorNotFound
		}
		slog.Error("Failed to delete major", "error", err, "id", id)
		return ErrSystemFail
	}

	return nil
}

func (s *service) mapEntityToDTO(m *Major) *MajorResponse {
	resp := &MajorResponse{
		ID:          m.ID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}

	if m.LogoPath != nil && *m.LogoPath != "" && s.storage != nil {
		resp.LogoURL = s.storage.GetURL(*m.LogoPath)
		resp.Logo = resp.LogoURL
	}

	return resp
}
