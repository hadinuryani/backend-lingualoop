package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SupabaseStorage menyimpan dan mengelola file melalui Supabase Storage REST API.
type SupabaseStorage struct {
	BaseURL    string
	SecretKey  string
	Bucket     string
	HTTPClient *http.Client
}

// NewSupabaseStorage menginisialisasi adapter storage untuk Supabase Storage.
func NewSupabaseStorage(baseURL, secretKey, bucket string) Storage {
	return &SupabaseStorage{
		BaseURL:   strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		SecretKey: strings.TrimSpace(secretKey),
		Bucket:    strings.Trim(strings.TrimSpace(bucket), "/"),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func sanitizeObjectPath(relativePath string) (string, error) {
	cleaned := path.Clean("/" + filepath.ToSlash(relativePath))
	trimmed := strings.TrimPrefix(cleaned, "/")
	if trimmed == "" || trimmed == "." {
		return "", fmt.Errorf("invalid empty storage path")
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == ".." {
			return "", fmt.Errorf("storage path escapes bucket root")
		}
	}
	return trimmed, nil
}

func escapeObjectPath(objectPath string) string {
	parts := strings.Split(objectPath, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func (s *SupabaseStorage) applyAuthHeaders(req *http.Request) {
	req.Header.Set("apikey", s.SecretKey)
	// Legacy service_role keys berbentuk JWT (3 segmen dipisah titik) juga membutuhkan Authorization Bearer.
	if strings.Count(s.SecretKey, ".") == 2 {
		req.Header.Set("Authorization", "Bearer "+s.SecretKey)
	}
}

func (s *SupabaseStorage) Save(ctx context.Context, reader io.Reader, folder, originalFilename, mimeType string) (Info, error) {
	if s.BaseURL == "" || s.SecretKey == "" || s.Bucket == "" {
		return Info{}, fmt.Errorf("konfigurasi supabase storage belum lengkap")
	}

	ext := strings.ToLower(filepath.Ext(filepath.Base(originalFilename)))
	newFilename := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	cleanFolder := strings.Trim(filepath.ToSlash(folder), "/")
	rawPath := newFilename
	if cleanFolder != "" && cleanFolder != "." {
		rawPath = cleanFolder + "/" + newFilename
	}

	objectPath, err := sanitizeObjectPath(rawPath)
	if err != nil {
		return Info{}, err
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return Info{}, fmt.Errorf("failed to read from source: %w", err)
	}

	if strings.TrimSpace(mimeType) == "" {
		mimeType = "application/octet-stream"
	}

	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.BaseURL, url.PathEscape(s.Bucket), escapeObjectPath(objectPath))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return Info{}, fmt.Errorf("failed to create supabase upload request: %w", err)
	}
	req.ContentLength = int64(len(data))
	s.applyAuthHeaders(req)
	req.Header.Set("Content-Type", mimeType)
	req.Header.Set("x-upsert", "true")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return Info{}, fmt.Errorf("failed to upload to supabase storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return Info{}, fmt.Errorf("supabase storage upload failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
	}

	return Info{
		Path:        objectPath,
		Size:        int64(len(data)),
		MimeType:    mimeType,
		OriginalExt: ext,
	}, nil
}

func (s *SupabaseStorage) Delete(ctx context.Context, objectPath string) error {
	if strings.TrimSpace(objectPath) == "" {
		return nil
	}
	if s.BaseURL == "" || s.SecretKey == "" || s.Bucket == "" {
		return fmt.Errorf("konfigurasi supabase storage belum lengkap")
	}

	cleanPath, err := sanitizeObjectPath(objectPath)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.BaseURL, url.PathEscape(s.Bucket), escapeObjectPath(cleanPath))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create supabase delete request: %w", err)
	}
	s.applyAuthHeaders(req)

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete from supabase storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("supabase storage delete failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
	}
	return nil
}

func (s *SupabaseStorage) GetURL(objectPath string) string {
	trimmed := strings.TrimSpace(objectPath)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return trimmed
	}
	cleanPath := strings.TrimLeft(filepath.ToSlash(trimmed), "/")
	return fmt.Sprintf("%s/storage/v1/object/public/%s/%s", s.BaseURL, url.PathEscape(s.Bucket), escapeObjectPath(cleanPath))
}
