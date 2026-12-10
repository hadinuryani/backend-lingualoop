package class

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// Mock Repository

type mockRepository struct {
	classes        []*Class
	class          *Class
	classID        string
	levelID        string
	levelName      string
	majorCode      string
	findAllErr     error
	findByIDErr    error
	getByNameErr   error
	getLevelErr    error
	getMajorErr    error
	createErr      error
	createBatchErr error
	updateErr      error
	deleteErr      error
}

func (m *mockRepository) FindAll(ctx context.Context) ([]*Class, error) {
	return m.classes, m.findAllErr
}
func (m *mockRepository) FindAllByAcademicYear(ctx context.Context, academicYearID string) ([]*Class, error) {
	return m.classes, m.findAllErr
}
func (m *mockRepository) FindByID(ctx context.Context, id string) (*Class, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	if m.class != nil && m.class.ID == id {
		return m.class, nil
	}
	return nil, ErrClassNotFound
}
func (m *mockRepository) GetIDByNameAndYear(ctx context.Context, className, academicYearID string) (string, error) {
	return m.classID, m.getByNameErr
}
func (m *mockRepository) GetLevelByGrade(ctx context.Context, grade int) (string, string, error) {
	if m.getLevelErr != nil {
		return "", "", m.getLevelErr
	}
	return m.levelID, m.levelName, nil
}
func (m *mockRepository) GetMajorCodeByID(ctx context.Context, majorID string) (string, error) {
	return m.majorCode, m.getMajorErr
}
func (m *mockRepository) FindNamesByLevelMajorYear(ctx context.Context, levelID, majorID, academicYearID string) ([]string, error) {
	return nil, nil
}
func (m *mockRepository) Create(ctx context.Context, class *Class) error {
	return m.createErr
}
func (m *mockRepository) CreateBatch(ctx context.Context, classes []*Class) error {
	return m.createBatchErr
}
func (m *mockRepository) CreateBatchTx(ctx context.Context, tx *sql.Tx, classes []*Class) error {
	return m.createBatchErr
}
func (m *mockRepository) Update(ctx context.Context, class *Class) error {
	return m.updateErr
}
func (m *mockRepository) Delete(ctx context.Context, id string) error {
	return m.deleteErr
}
func (m *mockRepository) GetStudentCounts(ctx context.Context) (map[string]int, error) {
	return map[string]int{}, nil
}
func (m *mockRepository) CheckClassReadAccess(ctx context.Context, userID, userRole, classID string) (bool, error) {
	return true, nil
}
func (m *mockRepository) GetStudentsInClass(ctx context.Context, classID string) ([]*ClassStudentResponse, error) {
	return []*ClassStudentResponse{}, nil
}
func (m *mockRepository) AddStudentToClass(ctx context.Context, classID, studentID, academicYearID string) (*ClassStudentResponse, error) {
	return &ClassStudentResponse{}, nil
}
func (m *mockRepository) RemoveStudentFromClass(ctx context.Context, classID, studentID string) error {
	return nil
}
func (m *mockRepository) ImportStudentsByNIS(ctx context.Context, classID, academicYearID string, rows []ImportClassStudentsRow) (*ImportClassStudentsResponse, error) {
	return &ImportClassStudentsResponse{}, nil
}
func (m *mockRepository) GetTeacherSubjectsInClass(ctx context.Context, classID string) ([]*ClassTeacherSubjectResponse, error) {
	return []*ClassTeacherSubjectResponse{}, nil
}
func (m *mockRepository) AddTeacherSubjectToClass(ctx context.Context, classID string, req AddTeacherSubjectRequest) (*ClassTeacherSubjectResponse, error) {
	return &ClassTeacherSubjectResponse{}, nil
}
func (m *mockRepository) RemoveTeacherSubjectFromClass(ctx context.Context, classID, assignmentID string) error {
	return nil
}

// Helper

func sampleClass() *Class {
	now := time.Now()
	majorID := "major-1"
	classroom := "R-101"
	homeroom := "teacher-1"
	return &Class{
		ID:                "class-1",
		AcademicYearID:    "ay-1",
		MajorID:           &majorID,
		LevelID:           "lvl-10",
		GradeLevel:        10,
		ClassNumber:       1,
		ClassName:         "X IPA 1",
		Classroom:         &classroom,
		Capacity:          36,
		HomeroomTeacherID: &homeroom,
		IsActive:          true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// Tests: getLevelName & optionalString

func TestGetLevelName(t *testing.T) {
	tests := []struct {
		levelID string
		want    string
	}{
		{"lvl-10", "X"},
		{"lvl-11", "XI"},
		{"lvl-12", "XII"},
		{"custom-lvl", "custom-lvl"},
	}
	for _, tt := range tests {
		t.Run(tt.levelID, func(t *testing.T) {
			got := getLevelName(tt.levelID)
			if got != tt.want {
				t.Errorf("getLevelName(%q) = %q, want %q", tt.levelID, got, tt.want)
			}
		})
	}
}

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
	cls := sampleClass()
	svc := NewService(&mockRepository{classes: []*Class{cls}})

	result, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 class, got %d", len(result))
	}
	if result[0].ClassName != "X IPA 1" {
		t.Errorf("expected ClassName='X IPA 1', got %q", result[0].ClassName)
	}
}

func TestGetAll_Empty(t *testing.T) {
	svc := NewService(&mockRepository{classes: nil})

	result, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || len(result) != 0 {
		t.Errorf("expected empty non-nil slice, got %v", result)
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
	cls := sampleClass()
	svc := NewService(&mockRepository{class: cls})

	result, err := svc.GetByID(context.Background(), "class-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != "class-1" {
		t.Errorf("expected ID=class-1, got %q", result.ID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrClassNotFound})

	_, err := svc.GetByID(context.Background(), "nonexistent")
	if !errors.Is(err, ErrClassNotFound) {
		t.Errorf("expected ErrClassNotFound, got %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		levelID:   "lvl-10",
		levelName: "X",
		majorCode: "IPA",
		classID:   "", // name unique
	})

	req := ClassRequest{
		AcademicYearID: "ay-1",
		MajorID:        "major-1",
		LevelID:        "lvl-10",
		GradeLevel:     10,
		ClassNumber:    1,
		Capacity:       30,
	}

	res, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ClassName != "X IPA 1" {
		t.Errorf("expected ClassName='X IPA 1', got %q", res.ClassName)
	}
	if res.Capacity != 30 {
		t.Errorf("expected Capacity=30, got %d", res.Capacity)
	}
}

func TestCreate_DefaultCapacity(t *testing.T) {
	svc := NewService(&mockRepository{
		levelID:   "lvl-10",
		levelName: "X",
		majorCode: "IPA",
	})

	req := ClassRequest{
		AcademicYearID: "ay-1",
		MajorID:        "major-1",
		GradeLevel:     10,
		ClassNumber:    1,
		Capacity:       0, // Should default to 36
	}

	res, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Capacity != 36 {
		t.Errorf("expected default capacity=36, got %d", res.Capacity)
	}
}

func TestCreate_EmptyMajorID(t *testing.T) {
	svc := NewService(&mockRepository{})

	req := ClassRequest{
		AcademicYearID: "ay-1",
		MajorID:        "",
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrMajorRequired) {
		t.Errorf("expected ErrMajorRequired, got %v", err)
	}
}

func TestCreate_DuplicateName(t *testing.T) {
	svc := NewService(&mockRepository{
		levelID:   "lvl-10",
		levelName: "X",
		majorCode: "IPA",
		classID:   "existing-class-id",
	})

	req := ClassRequest{
		AcademicYearID: "ay-1",
		MajorID:        "major-1",
		GradeLevel:     10,
		ClassNumber:    1,
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrClassNameExists) {
		t.Errorf("expected ErrClassNameExists, got %v", err)
	}
}

func TestCreateBatch_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		levelID:   "lvl-10",
		levelName: "X",
	})

	req := ClassBatchRequest{
		AcademicYearID: "ay-1",
		MajorID:        "major-1",
		MajorCode:      "IPA",
		GradeLevels:    []int{10, 11},
		Count:          2,
		Capacity:       35,
	}

	res, err := svc.CreateBatch(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 2 grade levels * 2 count = 4 classes
	if len(res) != 4 {
		t.Errorf("expected 4 classes generated, got %d", len(res))
	}
}

func TestUpdate_Success(t *testing.T) {
	cls := sampleClass()
	svc := NewService(&mockRepository{class: cls})

	req := ClassUpdateRequest{
		Capacity:          40,
		HomeroomTeacherID: "teacher-2",
	}

	res, err := svc.Update(context.Background(), "class-1", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Capacity != 40 {
		t.Errorf("expected updated capacity=40, got %d", res.Capacity)
	}
	if res.HomeroomTeacherID != "teacher-2" {
		t.Errorf("expected HomeroomTeacherID='teacher-2', got %q", res.HomeroomTeacherID)
	}
}

func TestDelete_Success(t *testing.T) {
	cls := sampleClass()
	svc := NewService(&mockRepository{class: cls})

	err := svc.Delete(context.Background(), "class-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrClassNotFound})

	err := svc.Delete(context.Background(), "nonexistent")
	if !errors.Is(err, ErrClassNotFound) {
		t.Errorf("expected ErrClassNotFound, got %v", err)
	}
}
