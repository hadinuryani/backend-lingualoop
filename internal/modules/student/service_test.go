package student

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// Mock Repository

type mockRepository struct {
	students    []*Student
	student     *Student
	studentID   string
	createErr   error
	updateErr   error
	findAllErr  error
	findByIDErr error
	getIDErr    error
	statusErr   error
	deleteErr   error
}

func (m *mockRepository) FindAll(ctx context.Context) ([]*Student, error) {
	return m.students, m.findAllErr
}
func (m *mockRepository) FindByID(ctx context.Context, id string) (*Student, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	if m.student != nil && m.student.ID == id {
		return m.student, nil
	}
	return nil, ErrStudentNotFound
}
func (m *mockRepository) FindByNIS(ctx context.Context, nis string) (*Student, error) {
	return m.student, nil
}
func (m *mockRepository) GetIDByNIS(ctx context.Context, nis string) (string, error) {
	return m.studentID, m.getIDErr
}
func (m *mockRepository) Create(ctx context.Context, student *Student, user *User) error {
	return m.createErr
}
func (m *mockRepository) Update(ctx context.Context, student *Student, user *User) error {
	return m.updateErr
}
func (m *mockRepository) UpdateStatus(ctx context.Context, studentID, userID, status string) error {
	return m.statusErr
}
func (m *mockRepository) Delete(ctx context.Context, studentID, userID string) error {
	return m.deleteErr
}
func (m *mockRepository) FindAllByAcademicYear(ctx context.Context, academicYearID string) ([]*Student, error) {
	return nil, nil
}
func (m *mockRepository) InsertStudentClassesBatchTx(ctx context.Context, tx *sql.Tx, studentClasses []*StudentClass) error {
	return nil
}
func (m *mockRepository) UpdateLevelAndStatusBatchTx(ctx context.Context, tx *sql.Tx, students []*Student) error {
	return nil
}

// Helper

func sampleStudent() *Student {
	now := time.Now()
	return &Student{
		ID:       "student-1",
		UserID:   "user-1",
		Username: "andi123",
		Email:    "andi123@student.lingualoop.id",
		NIS:      "2024001",
		FullName: "Andi Pratama",
		Gender:   "L",
		Status:   StudentActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func sampleStudentRequest() StudentRequest {
	return StudentRequest{
		NIS:        "2024001",
		FullName:   "Andi Pratama",
		Gender:     "L",
		MajorID:    "major-1",
		ClassLevel: "X",
		BirthDate:  "2008-03-20",
	}
}

// Tests: Helper Functions

func TestGenerateStudentUsername(t *testing.T) {
	tests := []struct {
		name     string
		fullName string
		nis      string
		want     string
	}{
		{"normal case", "Andi Pratama", "2024001", "andi001"},
		{"single name", "Siti", "9876543", "siti543"},
		{"short NIS", "Ali", "12", "ali12"},
		{"name with numbers", "User123", "5555", "user123555"},
		{"all special chars", "!@#$%", "9999", "user999"},
		{"uppercase", "BUDIMAN", "4567890", "budiman890"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateStudentUsername(tt.fullName, tt.nis)
			if got != tt.want {
				t.Errorf("generateStudentUsername(%q, %q) = %q, want %q",
					tt.fullName, tt.nis, got, tt.want)
			}
		})
	}
}

func TestGenerateStudentEmail(t *testing.T) {
	got := generateStudentEmail("andi001")
	want := "andi001@student.lingualoop.id"
	if got != want {
		t.Errorf("generateStudentEmail() = %q, want %q", got, want)
	}
}

func TestBuildStudent_Success(t *testing.T) {
	req := sampleStudentRequest()
	now := time.Now()

	student, err := buildStudent("user-1", "andi001", "andi001@student.lingualoop.id", req, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if student.NIS != "2024001" {
		t.Errorf("expected NIS=2024001, got %s", student.NIS)
	}
	if student.Status != StudentActive {
		t.Errorf("expected Status=%s, got %s", StudentActive, student.Status)
	}
	if student.BirthDate == nil {
		t.Fatal("expected BirthDate to be set")
	}
}

func TestBuildStudent_InvalidBirthDate(t *testing.T) {
	req := sampleStudentRequest()
	req.BirthDate = "tanggal-salah"
	now := time.Now()

	_, err := buildStudent("user-1", "andi001", "andi001@student.lingualoop.id", req, now)
	if !errors.Is(err, ErrInvalidBirthDate) {
		t.Errorf("expected ErrInvalidBirthDate, got %v", err)
	}
}

func TestBuildStudent_OptionalFieldsNil(t *testing.T) {
	req := sampleStudentRequest()
	req.BirthPlace = ""
	req.Phone = ""
	req.Photo = ""
	now := time.Now()

	student, err := buildStudent("user-1", "andi001", "andi001@student.lingualoop.id", req, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if student.BirthPlace != nil {
		t.Error("expected BirthPlace=nil for empty string")
	}
	if student.Phone != nil {
		t.Error("expected Phone=nil for empty string")
	}
	if student.Photo != nil {
		t.Error("expected Photo=nil for empty string")
	}
}

// Tests: Service CRUD

func TestGetAll_Success(t *testing.T) {
	student := sampleStudent()
	svc := NewService(&mockRepository{students: []*Student{student}})

	result, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 student, got %d", len(result))
	}
	if result[0].NIS != student.NIS {
		t.Errorf("expected NIS=%s, got %s", student.NIS, result[0].NIS)
	}
}

func TestGetAll_EmptyList(t *testing.T) {
	svc := NewService(&mockRepository{students: nil})

	result, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil empty slice, got nil")
	}
	if len(result) != 0 {
		t.Errorf("expected 0 students, got %d", len(result))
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
	student := sampleStudent()
	svc := NewService(&mockRepository{student: student})

	result, err := svc.GetByID(context.Background(), "student-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != "student-1" {
		t.Errorf("expected ID=student-1, got %s", result.ID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrStudentNotFound})

	_, err := svc.GetByID(context.Background(), "nonexistent")
	if !errors.Is(err, ErrStudentNotFound) {
		t.Errorf("expected ErrStudentNotFound, got %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := NewService(&mockRepository{studentID: ""})

	result, err := svc.Create(context.Background(), sampleStudentRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil response")
	}
	if result.NIS != "2024001" {
		t.Errorf("expected NIS=2024001, got %s", result.NIS)
	}
}

func TestCreate_DuplicateNIS(t *testing.T) {
	svc := NewService(&mockRepository{studentID: "existing-id"})

	_, err := svc.Create(context.Background(), sampleStudentRequest())
	if !errors.Is(err, ErrNisExists) {
		t.Errorf("expected ErrNisExists, got %v", err)
	}
}

func TestCreate_InvalidBirthDate(t *testing.T) {
	req := sampleStudentRequest()
	req.BirthDate = "not-a-date"

	svc := NewService(&mockRepository{studentID: ""})

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrInvalidBirthDate) {
		t.Errorf("expected ErrInvalidBirthDate, got %v", err)
	}
}

func TestCreate_RepositoryError(t *testing.T) {
	svc := NewService(&mockRepository{
		studentID: "",
		createErr: errors.New("db error"),
	})

	_, err := svc.Create(context.Background(), sampleStudentRequest())
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestUpdateStatus_Success(t *testing.T) {
	student := sampleStudent()
	svc := NewService(&mockRepository{student: student})

	result, err := svc.UpdateStatus(context.Background(), "student-1", StudentGraduated)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != StudentGraduated {
		t.Errorf("expected Status=%s, got %s", StudentGraduated, result.Status)
	}
}

func TestUpdateStatus_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrStudentNotFound})

	_, err := svc.UpdateStatus(context.Background(), "nonexistent", StudentActive)
	if !errors.Is(err, ErrStudentNotFound) {
		t.Errorf("expected ErrStudentNotFound, got %v", err)
	}
}

func TestDelete_Success(t *testing.T) {
	student := sampleStudent()
	svc := NewService(&mockRepository{student: student})

	err := svc.Delete(context.Background(), "student-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrStudentNotFound})

	err := svc.Delete(context.Background(), "nonexistent")
	if !errors.Is(err, ErrStudentNotFound) {
		t.Errorf("expected ErrStudentNotFound, got %v", err)
	}
}

func TestDelete_RepositoryError(t *testing.T) {
	student := sampleStudent()
	svc := NewService(&mockRepository{
		student:   student,
		deleteErr: errors.New("db error"),
	})

	err := svc.Delete(context.Background(), "student-1")
	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

// Tests: mapEntityToDTO

func TestMapEntityToDTO_AllFields(t *testing.T) {
	birthDate := time.Date(2008, 3, 20, 0, 0, 0, 0, time.UTC)
	phone := "08123456789"
	majorID := "major-1"
	classLevel := "X"
	photo := "https://example.com/photo.jpg"

	student := sampleStudent()
	student.BirthDate = &birthDate
	student.Phone = &phone
	student.MajorID = &majorID
	student.ClassLevel = &classLevel
	student.Photo = &photo

	dto := mapEntityToDTO(student)

	if dto.BirthDate != "2008-03-20" {
		t.Errorf("expected BirthDate=2008-03-20, got %s", dto.BirthDate)
	}
	if dto.Phone != phone {
		t.Errorf("expected Phone=%s, got %s", phone, dto.Phone)
	}
	if dto.MajorID != majorID {
		t.Errorf("expected MajorID=%s, got %s", majorID, dto.MajorID)
	}
	if dto.ClassLevel != classLevel {
		t.Errorf("expected ClassLevel=%s, got %s", classLevel, dto.ClassLevel)
	}
	if dto.Photo != photo {
		t.Errorf("expected Photo=%s, got %s", photo, dto.Photo)
	}
}

func TestMapEntityToDTO_NilOptionalFields(t *testing.T) {
	student := &Student{
		ID:       "s-1",
		UserID:   "u-1",
		NIS:      "123",
		FullName: "Test",
		Gender:   "L",
		Status:   StudentActive,
	}

	dto := mapEntityToDTO(student)

	if dto.BirthPlace != "" {
		t.Errorf("expected empty BirthPlace, got %q", dto.BirthPlace)
	}
	if dto.BirthDate != "" {
		t.Errorf("expected empty BirthDate, got %q", dto.BirthDate)
	}
	if dto.MajorID != "" {
		t.Errorf("expected empty MajorID, got %q", dto.MajorID)
	}
	if dto.Photo != "" {
		t.Errorf("expected empty Photo, got %q", dto.Photo)
	}
}

func TestUpdate_NISNotChanged(t *testing.T) {
	student := sampleStudent()
	req := sampleStudentRequest()
	req.NIS = student.NIS

	svc := NewService(&mockRepository{student: student})

	result, err := svc.Update(context.Background(), "student-1", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NIS != req.NIS {
		t.Errorf("expected NIS=%s, got %s", req.NIS, result.NIS)
	}
}

func TestUpdate_NISChangedToDuplicate(t *testing.T) {
	student := sampleStudent()
	req := sampleStudentRequest()
	req.NIS = "9999999"

	svc := NewService(&mockRepository{
		student:   student,
		studentID: "other-student-id",
	})

	_, err := svc.Update(context.Background(), "student-1", req)
	if !errors.Is(err, ErrNisExists) {
		t.Errorf("expected ErrNisExists, got %v", err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrStudentNotFound})

	_, err := svc.Update(context.Background(), "nonexistent", sampleStudentRequest())
	if !errors.Is(err, ErrStudentNotFound) {
		t.Errorf("expected ErrStudentNotFound, got %v", err)
	}
}
