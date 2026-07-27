package settings

import (
	"context"
	"errors"
	"io"
	"testing"

	"backend-lingualoop/pkg/storage"
)

// Mocks

type mockRepository struct {
	settings  *SchoolSettings
	getErr    error
	updateErr error
}

func (m *mockRepository) GetConfig(ctx context.Context) (*SchoolSettings, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.settings, nil
}
func (m *mockRepository) UpdateConfig(ctx context.Context, settings *SchoolSettings) error {
	return m.updateErr
}

type mockStorage struct{}

func (m *mockStorage) Save(ctx context.Context, reader io.Reader, folder, originalFilename, mimeType string) (storage.Info, error) {
	return storage.Info{}, nil
}
func (m *mockStorage) Delete(ctx context.Context, path string) error { return nil }
func (m *mockStorage) GetURL(path string) string                      { return "http://localhost/uploads/" + path }

// Tests

func TestGetConfig_Success(t *testing.T) {
	path := "logos/school.png"
	s := &SchoolSettings{
		ID:             1,
		SchoolName:     "SMA Lingualoop",
		SchoolLogoPath: &path,
	}
	svc := NewService(&mockRepository{settings: s}, &mockStorage{})

	res, err := svc.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.SchoolName != "SMA Lingualoop" {
		t.Errorf("expected SMA Lingualoop, got %q", res.SchoolName)
	}
	if res.SchoolLogoURL != "http://localhost/uploads/logos/school.png" {
		t.Errorf("expected LogoURL, got %q", res.SchoolLogoURL)
	}
}

func TestGetConfig_NotFoundFallback(t *testing.T) {
	svc := NewService(&mockRepository{getErr: ErrSettingsNotFound}, &mockStorage{})

	res, err := svc.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil {
		t.Fatal("expected dummy struct on ErrSettingsNotFound, got nil")
	}
}

func TestGetConfig_DatabaseError(t *testing.T) {
	svc := NewService(&mockRepository{getErr: errors.New("db error")}, &mockStorage{})

	_, err := svc.GetConfig(context.Background())
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestUpdateConfig_Success(t *testing.T) {
	s := &SchoolSettings{ID: 1, SchoolName: "Old Name"}
	updatedS := &SchoolSettings{ID: 1, SchoolName: "New Name"}

	mockRepo := &mockRepository{settings: s}
	svc := NewService(mockRepo, &mockStorage{})

	// On update, repo returns updatedS when refetched
	req := SchoolSettingsRequest{SchoolName: "New Name"}
	res, err := svc.UpdateConfig(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.SchoolName != "New Name" {
		t.Errorf("expected New Name, got %q", res.SchoolName)
	}
	_ = updatedS
}
