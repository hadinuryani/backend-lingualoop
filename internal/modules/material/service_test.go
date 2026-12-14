package material

import (
	"context"
	"errors"
	"testing"

	"backend-lingualoop/pkg/dbutil"
	pkgpagination "backend-lingualoop/pkg/pagination"
)

// Mock Repository

type mockRepository struct {
	classAccess      bool
	classAccessErr   error
	materials        []MaterialResponse
	totalMaterials   int
	materialsErr     error
	topics           []TopicResponse
	topicsErr        error
	material         *MaterialResponse
	materialErr      error
	createMatRes     *MaterialResponse
	createMatErr     error
	updateMatRes     *MaterialResponse
	updateMatErr     error
	deleteMatErr     error
	createTopicRes   *TopicResponse
	createTopicErr   error
	topicExists      bool
	topicExistsErr   error
	renameTopicErr   error
	deleteTopicErr   error
}

func (m *mockRepository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	return m.classAccess, m.classAccessErr
}
func (m *mockRepository) GetMaterialsByClassID(ctx context.Context, classID string, pagination Pagination, subjectID ...string) ([]MaterialResponse, int, error) {
	return m.materials, m.totalMaterials, m.materialsErr
}
func (m *mockRepository) GetMaterialByID(ctx context.Context, materialID string) (*MaterialResponse, error) {
	if m.materialErr != nil {
		return nil, m.materialErr
	}
	if m.material != nil {
		return m.material, nil
	}
	return nil, ErrMaterialNotFound
}
func (m *mockRepository) GetClassTopics(ctx context.Context, classID string, subjectID ...string) ([]TopicResponse, error) {
	return m.topics, m.topicsErr
}
func (m *mockRepository) CreateMaterial(ctx context.Context, classID, userID string, req CreateMaterialRequest) (*MaterialResponse, error) {
	if m.createMatErr != nil {
		return nil, m.createMatErr
	}
	return m.createMatRes, nil
}
func (m *mockRepository) UpdateMaterial(ctx context.Context, materialID string, req UpdateMaterialRequest) (*MaterialResponse, error) {
	if m.updateMatErr != nil {
		return nil, m.updateMatErr
	}
	return m.updateMatRes, nil
}
func (m *mockRepository) DeleteMaterial(ctx context.Context, materialID string) error {
	return m.deleteMatErr
}
func (m *mockRepository) CreateTopic(ctx context.Context, classID, name string, subjectID ...string) (*TopicResponse, error) {
	if m.createTopicErr != nil {
		return nil, m.createTopicErr
	}
	return m.createTopicRes, nil
}
func (m *mockRepository) TopicExists(ctx context.Context, classID, name string, subjectID ...string) (bool, error) {
	return m.topicExists, m.topicExistsErr
}
func (m *mockRepository) RenameTopic(ctx context.Context, classID, oldTopic, newTopic string) error {
	return m.renameTopicErr
}
func (m *mockRepository) DeleteTopic(ctx context.Context, classID, topic string) error {
	return m.deleteTopicErr
}

// Query Helper Tests

func TestNormalizePagination(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		limit      int
		wantPage   int
		wantLimit  int
		wantOffset int
	}{
		{"defaults", 0, 0, 1, 20, 0},
		{"negative page limit", -1, -1, 1, 20, 0},
		{"valid page 2 limit 10", 2, 10, 2, 10, 10},
		{"max limit clamp", 1, 100, 1, 50, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := pkgpagination.Normalize(tt.page, tt.limit, 20, 50)
			if res.Page != tt.wantPage || res.Limit != tt.wantLimit || res.Offset != tt.wantOffset {
				t.Errorf("NormalizePagination(%d, %d) = %+v, want Page=%d Limit=%d Offset=%d",
					tt.page, tt.limit, res, tt.wantPage, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestBuildInClause(t *testing.T) {
	clause, args := dbutil.BuildInClause([]string{})
	if clause != "" || len(args) != 0 {
		t.Errorf("expected empty clause, got %q, %v", clause, args)
	}

	clause, args = dbutil.BuildInClause([]string{"a", "b"})
	if clause != "?, ?" || len(args) != 2 {
		t.Errorf("expected '?, ?', got %q, %v", clause, args)
	}
}

// Service Logic Tests

func TestCreateMaterial_ForbiddenForStudent(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.CreateMaterial(context.Background(), "class-1", "student-1", RoleStudent, CreateMaterialRequest{
		Title: "Intro to Math",
	})
	if !errors.Is(err, ErrMaterialCreateForbidden) {
		t.Errorf("expected ErrMaterialCreateForbidden, got %v", err)
	}
}

func TestCreateMaterial_UnauthorizedAccess(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: false})

	_, err := svc.CreateMaterial(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateMaterialRequest{
		Title: "Intro to Math",
	})
	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess, got %v", err)
	}
}

func TestCreateMaterial_EmptyTitle(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: true})

	_, err := svc.CreateMaterial(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateMaterialRequest{
		Title: "   ", // whitespace only
	})
	if !errors.Is(err, ErrInvalidMaterialTitle) {
		t.Errorf("expected ErrInvalidMaterialTitle, got %v", err)
	}
}

func TestGetClassMaterials_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess:    true,
		totalMaterials: 25,
		materials:      []MaterialResponse{{ID: "mat-1", Title: "Algebra"}},
		topics:         []TopicResponse{{ID: "topic-1", Name: "Bab 1", SortOrder: 1}, {ID: "topic-2", Name: "Bab 2", SortOrder: 2}},
	})

	res, err := svc.GetClassMaterials(context.Background(), "class-1", "user-1", RoleStudent, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.TotalPages != 3 { // (25 + 10 - 1) / 10 = 3
		t.Errorf("expected TotalPages=3, got %d", res.TotalPages)
	}
	if len(res.Topics) != 2 {
		t.Errorf("expected 2 topics, got %d", len(res.Topics))
	}
}

func TestUpdateMaterial_ForbiddenForNonAuthor(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		material: &MaterialResponse{
			ID:      "mat-1",
			ClassID: "class-1",
			Author:  AuthorDTO{ID: "teacher-owner"},
		},
	})

	_, err := svc.UpdateMaterial(context.Background(), "mat-1", "teacher-other", RoleTeacher, UpdateMaterialRequest{
		Title: "Updated Title",
	})
	if !errors.Is(err, ErrMaterialForbidden) {
		t.Errorf("expected ErrMaterialForbidden, got %v", err)
	}
}

func TestDeleteMaterial_AllowedForAdmin(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		material: &MaterialResponse{
			ID:      "mat-1",
			ClassID: "class-1",
			Author:  AuthorDTO{ID: "teacher-owner"},
		},
		deleteMatErr: nil,
	})

	err := svc.DeleteMaterial(context.Background(), "mat-1", "admin-1", RoleAdmin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRenameTopic_ProtectedDefaultTopic(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: true})

	err := svc.RenameTopic(context.Background(), "class-1", "teacher-1", RoleTeacher, RenameTopicRequest{
		OldTopic: "Tidak ada topik",
		NewTopic: "Bab Baru",
	})
	if !errors.Is(err, ErrDefaultTopicProtected) {
		t.Errorf("expected ErrDefaultTopicProtected, got %v", err)
	}
}

func TestDeleteTopic_ProtectedDefaultTopic(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: true})

	err := svc.DeleteTopic(context.Background(), "class-1", "Tidak ada topik", "teacher-1", RoleTeacher)
	if !errors.Is(err, ErrDefaultTopicProtected) {
		t.Errorf("expected ErrDefaultTopicProtected, got %v", err)
	}
}

// CreateTopic Tests

func TestCreateTopic_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess:    true,
		topicExists:    false,
		createTopicRes: &TopicResponse{ID: "topic-new", Name: "Bab Baru", SortOrder: 1},
	})

	res, err := svc.CreateTopic(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateTopicRequest{
		Name: "Bab Baru",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Name != "Bab Baru" {
		t.Errorf("expected topic name 'Bab Baru', got '%s'", res.Name)
	}
}

func TestCreateTopic_ForbiddenForStudent(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.CreateTopic(context.Background(), "class-1", "student-1", RoleStudent, CreateTopicRequest{
		Name: "Bab 1",
	})
	if !errors.Is(err, ErrMaterialCreateForbidden) {
		t.Errorf("expected ErrMaterialCreateForbidden, got %v", err)
	}
}

func TestCreateTopic_EmptyName(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: true})

	_, err := svc.CreateTopic(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateTopicRequest{
		Name: "   ",
	})
	if !errors.Is(err, ErrInvalidTopicName) {
		t.Errorf("expected ErrInvalidTopicName, got %v", err)
	}
}

func TestCreateTopic_DefaultTopicProtected(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: true})

	_, err := svc.CreateTopic(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateTopicRequest{
		Name: "Tidak ada topik",
	})
	if !errors.Is(err, ErrDefaultTopicProtected) {
		t.Errorf("expected ErrDefaultTopicProtected, got %v", err)
	}
}

func TestCreateTopic_AlreadyExists(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		topicExists: true,
	})

	_, err := svc.CreateTopic(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateTopicRequest{
		Name: "Bab 1",
	})
	if !errors.Is(err, ErrTopicAlreadyExists) {
		t.Errorf("expected ErrTopicAlreadyExists, got %v", err)
	}
}

func TestRenameTopic_DuplicateNewName(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		topicExists: true,
	})

	err := svc.RenameTopic(context.Background(), "class-1", "teacher-1", RoleTeacher, RenameTopicRequest{
		OldTopic: "Bab 1",
		NewTopic: "Bab 2",
	})
	if !errors.Is(err, ErrTopicAlreadyExists) {
		t.Errorf("expected ErrTopicAlreadyExists, got %v", err)
	}
}
