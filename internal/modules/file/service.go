package file

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"backend-lingualoop/pkg/storage"
	"github.com/google/uuid"
)

type Service interface {
	UploadImage(ctx context.Context, file multipart.File, header *multipart.FileHeader, resourceType string, uploadedBy *string) (*FileResponse, error)
	UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader, resourceType string, uploadedBy *string) (*FileResponse, error)
	GetFile(ctx context.Context, id string) (*FileResponse, error)
}

type service struct {
	repo    Repository
	storage storage.Storage
}

func NewService(repo Repository, store storage.Storage) Service {
	return &service{
		repo:    repo,
		storage: store,
	}
}

// 2MB limit for UploadImage; 20MB limit for general UploadFile
const (
	MaxImageSize = 2 * 1024 * 1024
	MaxFileSize  = 20 * 1024 * 1024
)

var safeResourceTypeRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,50}$`)

var allowedUploadExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".ppt":  true,
	".pptx": true,
	".txt":  true,
	".csv":  true,
	".zip":  true,
	".mp3":  true,
	".mp4":  true,
	".webm": true,
}

func sanitizeResourceType(resourceType string) string {
	trimmed := strings.TrimSpace(resourceType)
	if !safeResourceTypeRegex.MatchString(trimmed) {
		return "general"
	}
	return trimmed
}

func (s *service) UploadImage(ctx context.Context, file multipart.File, header *multipart.FileHeader, resourceType string, uploadedBy *string) (*FileResponse, error) {
	if header.Size > MaxImageSize {
		return nil, ErrFileTooLarge
	}

	// Read first 512 bytes for MIME detection
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return nil, ErrSystemFail
	}

	mimeType := http.DetectContentType(buffer[:n])
	allowedImageExts := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
	}
	ext := strings.ToLower(filepath.Ext(filepath.Base(header.Filename)))
	expectedMime, extAllowed := allowedImageExts[ext]
	if !extAllowed || (mimeType != "image/jpeg" && mimeType != "image/png" && mimeType != "image/webp") || mimeType != expectedMime {
		return nil, ErrInvalidFileType
	}

	// Reset file pointer to beginning for DecodeConfig (now supports JPEG, PNG, and WebP)
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, ErrSystemFail
	}
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		slog.Warn("Failed to decode image config (possible malicious file)", "error", err)
		return nil, ErrInvalidFileType
	}
	if config.Width < 200 || config.Height < 200 {
		return nil, ErrInvalidFileType
	}
	if config.Width > 4000 || config.Height > 4000 {
		return nil, ErrFileTooLarge
	}

	// Reset pointer again, resize & compress to WebP before saving
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, ErrSystemFail
	}

	webpBytes, _, _, err := compressImageToWebP(file, DefaultAvatarMaxDim, DefaultWebPQuality)
	if err != nil {
		slog.Warn("Failed to compress image to WebP", "error", err)
		return nil, ErrInvalidFileType
	}

	safeResource := sanitizeResourceType(resourceType)
	folder := "public/" + safeResource // e.g. "public/majors"
	storedName := replaceExtWithWebP(header.Filename)

	// Save compressed WebP via storage interface
	info, err := s.storage.Save(ctx, bytes.NewReader(webpBytes), folder, storedName, "image/webp")
	if err != nil {
		slog.Error("Failed to save file to storage", "error", err)
		return nil, ErrSystemFail
	}

	now := time.Now()
	f := &File{
		ID:           uuid.New().String(),
		ResourceType: safeResource,
		StoragePath:  info.Path,
		OriginalName: header.Filename,
		MimeType:     info.MimeType,
		SizeBytes:    info.Size,
		UploadedBy:   uploadedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(ctx, f); err != nil {
		slog.Error("Failed to save file to DB", "error", err)
		// Rollback storage if DB fails
		_ = s.storage.Delete(ctx, info.Path)
		return nil, ErrSystemFail
	}

	return &FileResponse{
		ID:           f.ID,
		URL:          s.storage.GetURL(f.StoragePath),
		OriginalName: f.OriginalName,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		CreatedAt:    f.CreatedAt,
	}, nil
}

func (s *service) UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader, resourceType string, uploadedBy *string) (*FileResponse, error) {
	if header.Size > MaxFileSize {
		return nil, ErrFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedUploadExtensions[ext] {
		return nil, ErrInvalidFileType
	}

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return nil, ErrSystemFail
	}

	mimeType := http.DetectContentType(buffer[:n])
	// Reject active web content disguised behind allowed extensions
	if strings.HasPrefix(mimeType, "text/html") ||
		strings.Contains(mimeType, "javascript") ||
		strings.Contains(mimeType, "svg+xml") {
		return nil, ErrInvalidFileType
	}
	if (ext == ".jpg" || ext == ".jpeg") && mimeType != "image/jpeg" {
		return nil, ErrInvalidFileType
	}
	if ext == ".png" && mimeType != "image/png" {
		return nil, ErrInvalidFileType
	}
	if ext == ".webp" && mimeType != "image/webp" {
		return nil, ErrInvalidFileType
	}
	if ext == ".gif" && mimeType != "image/gif" {
		return nil, ErrInvalidFileType
	}
	if ext == ".pdf" && mimeType != "application/pdf" {
		return nil, ErrInvalidFileType
	}
	if headerMime := header.Header.Get("Content-Type"); headerMime != "" && mimeType == "application/octet-stream" {
		mimeType = headerMime
	}

	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, ErrSystemFail
	}

	folder := "public/" + sanitizeResourceType(resourceType)
	var uploadReader io.Reader = file
	storedFilename := header.Filename

	// Compress JPEG/PNG/WebP images to WebP to reduce server storage usage
	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp" {
		webpBytes, _, _, err := compressImageToWebP(file, DefaultImageMaxDim, DefaultWebPQuality)
		if err != nil {
			slog.Warn("Failed to compress uploaded image to WebP", "filename", header.Filename, "error", err)
			return nil, ErrInvalidFileType
		}
		uploadReader = bytes.NewReader(webpBytes)
		storedFilename = replaceExtWithWebP(header.Filename)
		mimeType = "image/webp"
	}

	info, err := s.storage.Save(ctx, uploadReader, folder, storedFilename, mimeType)
	if err != nil {
		slog.Error("Failed to save uploaded file to storage", "error", err)
		return nil, ErrSystemFail
	}

	now := time.Now()
	f := &File{
		ID:           uuid.New().String(),
		ResourceType: sanitizeResourceType(resourceType),
		StoragePath:  info.Path,
		OriginalName: header.Filename,
		MimeType:     info.MimeType,
		SizeBytes:    info.Size,
		UploadedBy:   uploadedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(ctx, f); err != nil {
		slog.Error("Failed to save uploaded file metadata to DB", "error", err)
		_ = s.storage.Delete(ctx, info.Path)
		return nil, ErrSystemFail
	}

	return &FileResponse{
		ID:           f.ID,
		URL:          s.storage.GetURL(f.StoragePath),
		OriginalName: f.OriginalName,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		CreatedAt:    f.CreatedAt,
	}, nil
}

func (s *service) GetFile(ctx context.Context, id string) (*FileResponse, error) {
	f, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &FileResponse{
		ID:           f.ID,
		URL:          s.storage.GetURL(f.StoragePath),
		OriginalName: f.OriginalName,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		CreatedAt:    f.CreatedAt,
	}, nil
}
