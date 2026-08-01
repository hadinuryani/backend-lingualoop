package file

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"testing"
	"time"

	"backend-lingualoop/pkg/storage"
)

// Mocks

type mockRepository struct {
	file      *File
	createErr error
	findErr   error
}

func (m *mockRepository) Create(ctx context.Context, f *File) error {
	return m.createErr
}
func (m *mockRepository) FindByID(ctx context.Context, id string) (*File, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	if m.file != nil && m.file.ID == id {
		return m.file, nil
	}
	return nil, ErrFileNotFound
}
func (m *mockRepository) FindByStoragePath(ctx context.Context, storagePath string) (*File, error) {
	return m.file, m.findErr
}
func (m *mockRepository) Delete(ctx context.Context, id string) error {
	return nil
}

type mockStorage struct {
	saveErr   error
	deleteErr error
}

func (m *mockStorage) Save(ctx context.Context, reader io.Reader, folder, originalFilename, mimeType string) (storage.Info, error) {
	if m.saveErr != nil {
		return storage.Info{}, m.saveErr
	}
	return storage.Info{
		Path:     folder + "/" + originalFilename,
		Size:     1024,
		MimeType: mimeType,
	}, nil
}
func (m *mockStorage) Delete(ctx context.Context, path string) error { return m.deleteErr }
func (m *mockStorage) GetURL(path string) string                      { return "http://localhost/uploads/" + path }

// Tests

func TestUploadImage_FileTooLarge(t *testing.T) {
	svc := NewService(&mockRepository{}, &mockStorage{})

	header := &multipart.FileHeader{
		Size: MaxImageSize + 1, // > 2MB
	}

	_, err := svc.UploadImage(context.Background(), nil, header, "majors", nil)
	if !errors.Is(err, ErrFileTooLarge) {
		t.Errorf("expected ErrFileTooLarge, got %v", err)
	}
}

func TestGetFile_Success(t *testing.T) {
	now := time.Now()
	f := &File{
		ID:           "file-1",
		StoragePath:  "public/majors/logo.png",
		OriginalName: "logo.png",
		MimeType:     "image/png",
		SizeBytes:    1024,
		CreatedAt:    now,
	}

	svc := NewService(&mockRepository{file: f}, &mockStorage{})

	res, err := svc.GetFile(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ID != "file-1" {
		t.Errorf("expected ID='file-1', got %q", res.ID)
	}
	if res.URL != "http://localhost/uploads/public/majors/logo.png" {
		t.Errorf("expected URL, got %q", res.URL)
	}
}

func TestGetFile_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findErr: ErrFileNotFound}, &mockStorage{})

	_, err := svc.GetFile(context.Background(), "nonexistent")
	if !errors.Is(err, ErrFileNotFound) {
		t.Errorf("expected ErrFileNotFound, got %v", err)
	}
}
