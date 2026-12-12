package major

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"backend-lingualoop/pkg/storage"
)

// Mock Repository & Storage

type mockRepository struct {
	majors      []*Major
	major       *Major
	majorByCode *Major
	majorByName *Major
	findAllErr  error
	findByIDErr error
	findByCodeErr error
	findByNameErr error
	createErr   error
	updateErr   error
	deleteErr   error
}

func (m *mockRepository) FindAll(ctx context.Context) ([]*Major, error) {
	return m.majors, m.findAllErr
}
func (m *mockRepository) FindByID(ctx context.Context, id string) (*Major, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	if m.major != nil && m.major.ID == id {
		return m.major, nil
	}
	return nil, ErrMajorNotFound
}
func (m *mockRepository) FindByCode(ctx context.Context, code string) (*Major, error) {
	if m.findByCodeErr != nil {
		return nil, m.findByCodeErr
	}
	return m.majorByCode, nil
}
func (m *mockRepository) FindByName(ctx context.Context, name string) (*Major, error) {
	if m.findByNameErr != nil {
		return nil, m.findByNameErr
	}
	return m.majorByName, nil
}
func (m *mockRepository) Create(ctx context.Context, major *Major) error {
	return m.createErr
}
func (m *mockRepository) Update(ctx context.Context, major *Major) error {
	return m.updateErr
}
func (m *mockRepository) Delete(ctx context.Context, id string) error {
	return m.deleteErr
}

type mockStorage struct{}

func (m *mockStorage) Save(ctx context.Context, reader io.Reader, folder, originalFilename, mimeType string) (storage.Info, error) {
	return storage.Info{Path: folder + "/" + originalFilename}, nil
}
func (m *mockStorage) Delete(ctx context.Context, path string) error { return nil }
func (m *mockStorage) GetURL(path string) string                      { return "http://localhost/uploads/" + path }

// Helper

func sampleMajor() *Major {
	now := time.Now()
	logoPath := "logos/ipa.png"
	return &Major{
		ID:          "major-1",
		Code:        "IPA",
		Name:        "Ilmu Pengetahuan Alam",
		Description: "Jurusan IPA",
		LogoPath:    &logoPath,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Tests: Service CRUD

func TestGetAll_Success(t *testing.T) {
	mj := sampleMajor()
	svc := NewService(&mockRepository{majors: []*Major{mj}}, nil, &mockStorage{})

	res, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 major, got %d", len(res))
	}
	if res[0].Code != "IPA" {
		t.Errorf("expected Code='IPA', got %q", res[0].Code)
	}
	if res[0].LogoURL != "http://localhost/uploads/logos/ipa.png" {
		t.Errorf("expected LogoURL, got %q", res[0].LogoURL)
	}
}

func TestGetAll_Empty(t *testing.T) {
	svc := NewService(&mockRepository{majors: nil}, nil, nil)

	res, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || len(res) != 0 {
		t.Errorf("expected empty non-nil slice, got %v", res)
	}
}

func TestGetAll_DatabaseError(t *testing.T) {
	svc := NewService(&mockRepository{findAllErr: errors.New("db error")}, nil, nil)

	_, err := svc.GetAll(context.Background())
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		majorByCode: nil,
		majorByName: nil,
	}, nil, nil)

	req := MajorRequest{
		Code:        " ipa ", // lowercase & padded
		Name:        "Ilmu Pengetahuan Alam",
		Description: "Jurusan sains",
	}

	res, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Code != "IPA" {
		t.Errorf("expected uppercase Code='IPA', got %q", res.Code)
	}
}

func TestCreate_DuplicateCode(t *testing.T) {
	svc := NewService(&mockRepository{
		majorByCode: sampleMajor(),
	}, nil, nil)

	req := MajorRequest{
		Code: "IPA",
		Name: "Ilmu Pengetahuan Alam Baru",
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrCodeExists) {
		t.Errorf("expected ErrCodeExists, got %v", err)
	}
}

func TestCreate_DuplicateName(t *testing.T) {
	svc := NewService(&mockRepository{
		majorByCode: nil,
		majorByName: sampleMajor(),
	}, nil, nil)

	req := MajorRequest{
		Code: "IPS",
		Name: "Ilmu Pengetahuan Alam", // duplicate name
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrNameExists) {
		t.Errorf("expected ErrNameExists, got %v", err)
	}
}

func TestUpdate_Success(t *testing.T) {
	mj := sampleMajor()
	svc := NewService(&mockRepository{
		major:       mj,
		majorByCode: nil,
		majorByName: nil,
	}, nil, nil)

	req := MajorRequest{
		Code: "IPA", // unchanged
		Name: "Ilmu Pengetahuan Alam Update",
	}

	res, err := svc.Update(context.Background(), "major-1", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Name != "Ilmu Pengetahuan Alam Update" {
		t.Errorf("expected updated name, got %q", res.Name)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrMajorNotFound}, nil, nil)

	_, err := svc.Update(context.Background(), "nonexistent", MajorRequest{Code: "IPA", Name: "IPA"})
	if !errors.Is(err, ErrMajorNotFound) {
		t.Errorf("expected ErrMajorNotFound, got %v", err)
	}
}

func TestDelete_Success(t *testing.T) {
	svc := NewService(&mockRepository{}, nil, nil)

	err := svc.Delete(context.Background(), "major-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{deleteErr: ErrMajorNotFound}, nil, nil)

	err := svc.Delete(context.Background(), "nonexistent")
	if !errors.Is(err, ErrMajorNotFound) {
		t.Errorf("expected ErrMajorNotFound, got %v", err)
	}
}
