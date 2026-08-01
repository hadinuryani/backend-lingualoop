package subject

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Mock Repository

type mockRepository struct {
	subjects    []*Subject
	subject     *Subject
	subjectID   string
	findAllErr  error
	findByIDErr error
	getByCodeErr error
	createErr   error
	updateErr   error
	deleteErr   error
}

func (m *mockRepository) FindAll(ctx context.Context) ([]*Subject, error) {
	return m.subjects, m.findAllErr
}
func (m *mockRepository) FindByID(ctx context.Context, id string) (*Subject, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	if m.subject != nil && m.subject.ID == id {
		return m.subject, nil
	}
	return nil, ErrSubjectNotFound
}
func (m *mockRepository) GetIDByCode(ctx context.Context, code string) (string, error) {
	return m.subjectID, m.getByCodeErr
}
func (m *mockRepository) Create(ctx context.Context, subject *Subject) error {
	return m.createErr
}
func (m *mockRepository) Update(ctx context.Context, subject *Subject) error {
	return m.updateErr
}
func (m *mockRepository) Delete(ctx context.Context, id string) error {
	return m.deleteErr
}

// Helper

func sampleSubject() *Subject {
	now := time.Now()
	desc := "Matematika Wajib Kelas X"
	return &Subject{
		ID:          "sub-1",
		Code:        "MTK10",
		Name:        "Matematika",
		Description: &desc,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Tests: optionalString

func TestOptionalString(t *testing.T) {
	if optionalString("") != nil {
		t.Error("expected nil for empty string")
	}
	res := optionalString("test")
	if res == nil || *res != "test" {
		t.Errorf("expected 'test', got %v", res)
	}
}

// Tests: Service CRUD

func TestGetAll_Success(t *testing.T) {
	sub := sampleSubject()
	svc := NewService(&mockRepository{subjects: []*Subject{sub}})

	res, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 subject, got %d", len(res))
	}
	if res[0].Code != "MTK10" {
		t.Errorf("expected Code='MTK10', got %q", res[0].Code)
	}
}

func TestGetAll_Empty(t *testing.T) {
	svc := NewService(&mockRepository{subjects: nil})

	res, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || len(res) != 0 {
		t.Errorf("expected empty non-nil slice, got %v", res)
	}
}

func TestGetAll_DatabaseError(t *testing.T) {
	svc := NewService(&mockRepository{findAllErr: errors.New("db error")})

	_, err := svc.GetAll(context.Background())
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestGetByID_Success(t *testing.T) {
	sub := sampleSubject()
	svc := NewService(&mockRepository{subject: sub})

	res, err := svc.GetByID(context.Background(), "sub-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ID != "sub-1" {
		t.Errorf("expected ID='sub-1', got %q", res.ID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrSubjectNotFound})

	_, err := svc.GetByID(context.Background(), "nonexistent")
	if !errors.Is(err, ErrSubjectNotFound) {
		t.Errorf("expected ErrSubjectNotFound, got %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := NewService(&mockRepository{subjectID: ""})

	req := SubjectRequest{
		Code: " mtk10 ", // Needs trimming and uppercase
		Name: "Matematika",
	}

	res, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Code != "MTK10" {
		t.Errorf("expected uppercase trimmed Code='MTK10', got %q", res.Code)
	}
}

func TestCreate_DuplicateCode(t *testing.T) {
	svc := NewService(&mockRepository{subjectID: "existing-sub-id"})

	req := SubjectRequest{
		Code: "MTK10",
		Name: "Matematika",
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrSubjectCodeExists) {
		t.Errorf("expected ErrSubjectCodeExists, got %v", err)
	}
}

func TestUpdate_Success(t *testing.T) {
	sub := sampleSubject()
	svc := NewService(&mockRepository{subject: sub})

	req := SubjectRequest{
		Code: "MTK10", // unchanged
		Name: "Matematika Lanjut",
	}

	res, err := svc.Update(context.Background(), "sub-1", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Name != "Matematika Lanjut" {
		t.Errorf("expected Name='Matematika Lanjut', got %q", res.Name)
	}
}

func TestUpdate_CodeChangeDuplicate(t *testing.T) {
	sub := sampleSubject()
	svc := NewService(&mockRepository{
		subject:   sub,
		subjectID: "other-sub-id",
	})

	req := SubjectRequest{
		Code: "BIN10",
		Name: "Bahasa Indonesia",
	}

	_, err := svc.Update(context.Background(), "sub-1", req)
	if !errors.Is(err, ErrSubjectCodeExists) {
		t.Errorf("expected ErrSubjectCodeExists, got %v", err)
	}
}

func TestDelete_Success(t *testing.T) {
	sub := sampleSubject()
	svc := NewService(&mockRepository{subject: sub})

	err := svc.Delete(context.Background(), "sub-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrSubjectNotFound})

	err := svc.Delete(context.Background(), "nonexistent")
	if !errors.Is(err, ErrSubjectNotFound) {
		t.Errorf("expected ErrSubjectNotFound, got %v", err)
	}
}
