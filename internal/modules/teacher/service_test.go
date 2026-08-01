package teacher

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Mock Repository

type mockRepository struct {
	teachers    []*Teacher
	teacher     *Teacher
	teacherID   string
	createErr   error
	updateErr   error
	findAllErr  error
	findByIDErr error
	getIDErr    error
	statusErr   error
	deleteErr   error
}

func (m *mockRepository) FindAll(ctx context.Context) ([]*Teacher, error) {
	return m.teachers, m.findAllErr
}

func (m *mockRepository) FindByID(ctx context.Context, id string) (*Teacher, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	if m.teacher != nil && m.teacher.ID == id {
		return m.teacher, nil
	}
	return nil, ErrTeacherNotFound
}

func (m *mockRepository) FindByNIP(ctx context.Context, nip string) (*Teacher, error) {
	return m.teacher, nil
}

func (m *mockRepository) GetIDByNIP(ctx context.Context, nip string) (string, error) {
	return m.teacherID, m.getIDErr
}

func (m *mockRepository) Create(ctx context.Context, teacher *Teacher, user *User) error {
	return m.createErr
}

func (m *mockRepository) Update(ctx context.Context, teacher *Teacher, user *User) error {
	return m.updateErr
}

func (m *mockRepository) UpdateStatus(ctx context.Context, teacherID string, userID string, status string) error {
	return m.statusErr
}

func (m *mockRepository) Delete(ctx context.Context, teacherID string, userID string) error {
	return m.deleteErr
}

// Helper

func sampleTeacher() *Teacher {
	now := time.Now()
	birthPlace := "Jakarta"
	phone := "08123456789"
	return &Teacher{
		ID:         "teacher-1",
		UserID:     "user-1",
		Username:   "budi123",
		Email:      "budi123@teacher.lingualoop.id",
		NIP:        "1234567890",
		FullName:   "Budi Santoso",
		Gender:     "L",
		BirthPlace: &birthPlace,
		Phone:      &phone,
		Status:     TeacherActive,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func sampleRequest() TeacherRequest {
	return TeacherRequest{
		NIP:       "1234567890",
		FullName:  "Budi Santoso",
		Gender:    "L",
		BirthDate: "1990-05-15",
	}
}

// Tests: Helper Functions

func TestGenerateTeacherUsername(t *testing.T) {
	tests := []struct {
		name     string
		fullName string
		nip      string
		want     string
	}{
		{"normal case", "Budi Santoso", "1234567890", "budi890"},
		{"single name", "Siti", "9876543210", "siti210"},
		{"short NIP", "Ali", "12", "ali12"},
		{"NIP exactly 3", "Adi", "123", "adi123"},
		{"name with special chars", "Dr. Ahmad", "5555", "dr555"},
		{"name with numbers", "User123", "1111111", "user111"},
		{"all special chars name", "!@#$%", "9999", "user999"},
		{"uppercase name", "BUDIMAN", "4567890", "budiman890"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateTeacherUsername(tt.fullName, tt.nip)
			if got != tt.want {
				t.Errorf("generateTeacherUsername(%q, %q) = %q, want %q",
					tt.fullName, tt.nip, got, tt.want)
			}
		})
	}
}

func TestGenerateTeacherEmail(t *testing.T) {
	tests := []struct {
		username string
		want     string
	}{
		{"budi890", "budi890@teacher.lingualoop.id"},
		{"siti210", "siti210@teacher.lingualoop.id"},
	}

	for _, tt := range tests {
		t.Run(tt.username, func(t *testing.T) {
			got := generateTeacherEmail(tt.username)
			if got != tt.want {
				t.Errorf("generateTeacherEmail(%q) = %q, want %q", tt.username, got, tt.want)
			}
		})
	}
}

func TestOptionalString(t *testing.T) {
	t.Run("empty string returns nil", func(t *testing.T) {
		got := optionalString("")
		if got != nil {
			t.Errorf("expected nil, got %q", *got)
		}
	})

	t.Run("non-empty string returns pointer", func(t *testing.T) {
		got := optionalString("hello")
		if got == nil {
			t.Fatal("expected non-nil pointer")
		}
		if *got != "hello" {
			t.Errorf("expected 'hello', got %q", *got)
		}
	})
}

func TestBuildTeacher_Success(t *testing.T) {
	req := sampleRequest()
	now := time.Now()

	teacher, err := buildTeacher("user-1", "budi890", "budi890@teacher.lingualoop.id", req, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if teacher.UserID != "user-1" {
		t.Errorf("expected UserID=user-1, got %s", teacher.UserID)
	}
	if teacher.NIP != "1234567890" {
		t.Errorf("expected NIP=1234567890, got %s", teacher.NIP)
	}
	if teacher.Status != TeacherActive {
		t.Errorf("expected Status=%s, got %s", TeacherActive, teacher.Status)
	}
	if teacher.BirthDate == nil {
		t.Fatal("expected BirthDate to be set")
	}
	if teacher.BirthDate.Format("2006-01-02") != "1990-05-15" {
		t.Errorf("expected BirthDate=1990-05-15, got %s", teacher.BirthDate.Format("2006-01-02"))
	}
}

func TestBuildTeacher_InvalidBirthDate(t *testing.T) {
	req := sampleRequest()
	req.BirthDate = "invalid-date"
	now := time.Now()

	_, err := buildTeacher("user-1", "budi890", "budi890@teacher.lingualoop.id", req, now)
	if !errors.Is(err, ErrInvalidBirthDate) {
		t.Errorf("expected ErrInvalidBirthDate, got %v", err)
	}
}

func TestBuildTeacher_EmptyBirthDate(t *testing.T) {
	req := sampleRequest()
	req.BirthDate = ""
	now := time.Now()

	teacher, err := buildTeacher("user-1", "budi890", "budi890@teacher.lingualoop.id", req, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if teacher.BirthDate != nil {
		t.Error("expected BirthDate to be nil for empty string")
	}
}

// Tests: Service CRUD

func TestGetAll_Success(t *testing.T) {
	teacher := sampleTeacher()
	svc := NewService(&mockRepository{teachers: []*Teacher{teacher}})

	result, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 teacher, got %d", len(result))
	}
	if result[0].NIP != teacher.NIP {
		t.Errorf("expected NIP=%s, got %s", teacher.NIP, result[0].NIP)
	}
}

func TestGetAll_EmptyList(t *testing.T) {
	svc := NewService(&mockRepository{teachers: nil})

	result, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil empty slice, got nil")
	}
	if len(result) != 0 {
		t.Errorf("expected 0 teachers, got %d", len(result))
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
	teacher := sampleTeacher()
	svc := NewService(&mockRepository{teacher: teacher})

	result, err := svc.GetByID(context.Background(), "teacher-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != "teacher-1" {
		t.Errorf("expected ID=teacher-1, got %s", result.ID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrTeacherNotFound})

	_, err := svc.GetByID(context.Background(), "nonexistent")
	if !errors.Is(err, ErrTeacherNotFound) {
		t.Errorf("expected ErrTeacherNotFound, got %v", err)
	}
}

func TestGetByID_DatabaseError(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: errors.New("db error")})

	_, err := svc.GetByID(context.Background(), "teacher-1")
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		teacherID: "", // NIP belum ada
	})

	result, err := svc.Create(context.Background(), sampleRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil response")
	}
	if result.NIP != "1234567890" {
		t.Errorf("expected NIP=1234567890, got %s", result.NIP)
	}
	if result.Status != TeacherActive {
		t.Errorf("expected Status=%s, got %s", TeacherActive, result.Status)
	}
}

func TestCreate_DuplicateNIP(t *testing.T) {
	svc := NewService(&mockRepository{
		teacherID: "existing-id", // NIP sudah ada
	})

	_, err := svc.Create(context.Background(), sampleRequest())
	if !errors.Is(err, ErrNipExists) {
		t.Errorf("expected ErrNipExists, got %v", err)
	}
}

func TestCreate_NIPCheckError(t *testing.T) {
	svc := NewService(&mockRepository{
		getIDErr: errors.New("db error"),
	})

	_, err := svc.Create(context.Background(), sampleRequest())
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestCreate_RepositoryError(t *testing.T) {
	svc := NewService(&mockRepository{
		teacherID: "",
		createErr: errors.New("db error"),
	})

	_, err := svc.Create(context.Background(), sampleRequest())
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestCreate_InvalidBirthDate(t *testing.T) {
	req := sampleRequest()
	req.BirthDate = "tanggal-salah"

	svc := NewService(&mockRepository{teacherID: ""})

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrInvalidBirthDate) {
		t.Errorf("expected ErrInvalidBirthDate, got %v", err)
	}
}

func TestToggleStatus_ActiveToInactive(t *testing.T) {
	teacher := sampleTeacher()
	teacher.Status = TeacherActive

	svc := NewService(&mockRepository{teacher: teacher})

	result, err := svc.ToggleStatus(context.Background(), "teacher-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != TeacherInactive {
		t.Errorf("expected Status=%s, got %s", TeacherInactive, result.Status)
	}
}

func TestToggleStatus_InactiveToActive(t *testing.T) {
	teacher := sampleTeacher()
	teacher.Status = TeacherInactive

	svc := NewService(&mockRepository{teacher: teacher})

	result, err := svc.ToggleStatus(context.Background(), "teacher-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != TeacherActive {
		t.Errorf("expected Status=%s, got %s", TeacherActive, result.Status)
	}
}

func TestToggleStatus_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrTeacherNotFound})

	_, err := svc.ToggleStatus(context.Background(), "nonexistent")
	if !errors.Is(err, ErrTeacherNotFound) {
		t.Errorf("expected ErrTeacherNotFound, got %v", err)
	}
}

func TestDelete_Success(t *testing.T) {
	teacher := sampleTeacher()
	svc := NewService(&mockRepository{teacher: teacher})

	err := svc.Delete(context.Background(), "teacher-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrTeacherNotFound})

	err := svc.Delete(context.Background(), "nonexistent")
	if !errors.Is(err, ErrTeacherNotFound) {
		t.Errorf("expected ErrTeacherNotFound, got %v", err)
	}
}

func TestDelete_RepositoryError(t *testing.T) {
	teacher := sampleTeacher()
	svc := NewService(&mockRepository{
		teacher:   teacher,
		deleteErr: errors.New("db error"),
	})

	err := svc.Delete(context.Background(), "teacher-1")
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

// Tests: mapEntityToDTO

func TestMapEntityToDTO_AllFields(t *testing.T) {
	birthDate := time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC)
	addressRegion := "DKI Jakarta"
	addressDetail := "Jl. Sudirman No. 1"
	photo := "https://example.com/photo.jpg"
	teacher := sampleTeacher()
	teacher.BirthDate = &birthDate
	teacher.AddressRegion = &addressRegion
	teacher.AddressDetail = &addressDetail
	teacher.Photo = &photo

	dto := mapEntityToDTO(teacher)

	if dto.BirthDate != "1990-05-15" {
		t.Errorf("expected BirthDate=1990-05-15, got %s", dto.BirthDate)
	}
	if dto.AddressRegion != "DKI Jakarta" {
		t.Errorf("expected AddressRegion=DKI Jakarta, got %s", dto.AddressRegion)
	}
	if dto.AddressDetail != "Jl. Sudirman No. 1" {
		t.Errorf("expected AddressDetail, got %s", dto.AddressDetail)
	}
	if dto.Photo != photo {
		t.Errorf("expected Photo=%s, got %s", photo, dto.Photo)
	}
}

func TestMapEntityToDTO_NilOptionalFields(t *testing.T) {
	teacher := &Teacher{
		ID:       "t-1",
		UserID:   "u-1",
		NIP:      "123",
		FullName: "Test",
		Gender:   "L",
		Status:   TeacherActive,
	}

	dto := mapEntityToDTO(teacher)

	if dto.BirthPlace != "" {
		t.Errorf("expected empty BirthPlace, got %q", dto.BirthPlace)
	}
	if dto.BirthDate != "" {
		t.Errorf("expected empty BirthDate, got %q", dto.BirthDate)
	}
	if dto.Phone != "" {
		t.Errorf("expected empty Phone, got %q", dto.Phone)
	}
	if dto.Photo != "" {
		t.Errorf("expected empty Photo, got %q", dto.Photo)
	}
}

func TestUpdate_NIPNotChanged(t *testing.T) {
	teacher := sampleTeacher()
	req := sampleRequest()
	// NIP sama dengan existing
	req.NIP = teacher.NIP

	svc := NewService(&mockRepository{teacher: teacher})

	result, err := svc.Update(context.Background(), "teacher-1", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NIP != req.NIP {
		t.Errorf("expected NIP=%s, got %s", req.NIP, result.NIP)
	}
}

func TestUpdate_NIPChangedToDuplicate(t *testing.T) {
	teacher := sampleTeacher()
	req := sampleRequest()
	req.NIP = "9999999999" // NIP berbeda

	svc := NewService(&mockRepository{
		teacher:   teacher,
		teacherID: "other-teacher-id", // NIP sudah dimiliki teacher lain
	})

	_, err := svc.Update(context.Background(), "teacher-1", req)
	if !errors.Is(err, ErrNipExists) {
		t.Errorf("expected ErrNipExists, got %v", err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrTeacherNotFound})

	_, err := svc.Update(context.Background(), "nonexistent", sampleRequest())
	if !errors.Is(err, ErrTeacherNotFound) {
		t.Errorf("expected ErrTeacherNotFound, got %v", err)
	}
}
