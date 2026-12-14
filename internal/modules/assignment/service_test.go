package assignment

import (
	"context"
	"errors"
	"testing"

	"backend-lingualoop/pkg/dbutil"
	pkgpagination "backend-lingualoop/pkg/pagination"
)
// Mock Repository

type mockRepository struct {
	hasAccess           bool
	accessErr           error
	assignments         []AssignmentResponse
	total               int
	assignmentsErr      error
	assignment          *AssignmentResponse
	assignmentErr       error
	createAssignmentRes *AssignmentResponse
	createErr           error
	updateAssignmentRes *AssignmentResponse
	updateErr           error
	deleteErr           error
}

func (m *mockRepository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	return m.hasAccess, m.accessErr
}

func (m *mockRepository) GetAssignmentsByClassID(ctx context.Context, classID, userID string, userRole UserRole, pagination Pagination, subjectID ...string) ([]AssignmentResponse, int, error) {
	return m.assignments, m.total, m.assignmentsErr
}

func (m *mockRepository) GetAssignmentByID(ctx context.Context, assignmentID, userID string, userRole UserRole) (*AssignmentResponse, error) {
	if m.assignmentErr != nil {
		return nil, m.assignmentErr
	}
	if m.assignment != nil {
		return m.assignment, nil
	}
	return nil, ErrAssignmentNotFound
}

func (m *mockRepository) CreateAssignment(ctx context.Context, classID, userID string, req CreateAssignmentRequest) (*AssignmentResponse, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	return m.createAssignmentRes, nil
}

func (m *mockRepository) UpdateAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole, req UpdateAssignmentRequest) (*AssignmentResponse, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	return m.updateAssignmentRes, nil
}

func (m *mockRepository) DeleteAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole) error {
	return m.deleteErr
}
func (m *mockRepository) UpdateAssignmentStatus(ctx context.Context, assignmentID, userID string, userRole UserRole, status string) (*AssignmentResponse, error) {
	return m.updateAssignmentRes, nil
}
func (m *mockRepository) GetAssignmentClassID(ctx context.Context, assignmentID string) (string, error) {
	return "class-1", nil
}
func (m *mockRepository) GetPaginatedCommentsByAssignmentID(ctx context.Context, assignmentID string, pagination Pagination) ([]CommentDTO, int, error) {
	return []CommentDTO{}, 0, nil
}
func (m *mockRepository) GetCommentByID(ctx context.Context, commentID string) (*CommentDTO, error) {
	return nil, ErrCommentNotFound
}
func (m *mockRepository) ValidateCommentParent(ctx context.Context, assignmentID, parentID string) (bool, error) {
	return true, nil
}
func (m *mockRepository) AddComment(ctx context.Context, assignmentID, userID string, req CreateCommentRequest) (*CommentDTO, error) {
	return &CommentDTO{}, nil
}
func (m *mockRepository) UpdateComment(ctx context.Context, commentID, content string) (*CommentDTO, error) {
	return &CommentDTO{}, nil
}
func (m *mockRepository) DeleteComment(ctx context.Context, commentID string) error {
	return nil
}

// Helper & Query Helper Tests

func TestNormalizePagination(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		limit      int
		wantPage   int
		wantLimit  int
		wantOffset int
	}{
		{"default zero values", 0, 0, 1, 20, 0},
		{"negative values", -5, -10, 1, 20, 0},
		{"valid page 2 limit 10", 2, 10, 2, 10, 10},
		{"max page clamp", 20000, 10, 10000, 10, 99990},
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
	t.Run("empty list", func(t *testing.T) {
		clause, args := dbutil.BuildInClause([]string{})
		if clause != "" || len(args) != 0 {
			t.Errorf("expected empty clause and args, got %q, %v", clause, args)
		}
	})

	t.Run("multiple ids", func(t *testing.T) {
		clause, args := dbutil.BuildInClause([]string{"id1", "id2", "id3"})
		if clause != "?, ?, ?" {
			t.Errorf("expected '?, ?, ?', got %q", clause)
		}
		if len(args) != 3 || args[0] != "id1" || args[2] != "id3" {
			t.Errorf("unexpected args: %v", args)
		}
	})
}

func TestNewAuthorDTO(t *testing.T) {
	tests := []struct {
		role string
		want string
	}{
		{"teacher", "Guru Mata Pelajaran"},
		{"student", "Siswa"},
		{"admin", "Administrator"},
		{"custom_role", "custom_role"},
	}

	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			dto := newAuthorDTO("user-1", "Budi", tt.role, "")
			if dto.Role != tt.want {
				t.Errorf("newAuthorDTO role = %q, want %q", dto.Role, tt.want)
			}
		})
	}
}

// Question Validation Engine Tests

func TestValidateAndNormalizeQuestion(t *testing.T) {
	t.Run("empty text fails", func(t *testing.T) {
		q := QuestionInput{Text: "  "}
		_, err := validateAndNormalizeQuestion(q)
		if !errors.Is(err, ErrInvalidQuestionText) {
			t.Errorf("expected ErrInvalidQuestionText, got %v", err)
		}
	})

	t.Run("invalid question type fails", func(t *testing.T) {
		q := QuestionInput{Text: "Valid Question", Type: "INVALID_TYPE"}
		_, err := validateAndNormalizeQuestion(q)
		if !errors.Is(err, ErrInvalidQuestionType) {
			t.Errorf("expected ErrInvalidQuestionType, got %v", err)
		}
	})

	t.Run("multiple choice valid", func(t *testing.T) {
		q := QuestionInput{
			Text: "1 + 1 = ?",
			Type: QuestionTypeMultipleChoice,
			Options: []QuestionOptionDTO{
				{Key: "A", Text: "1"},
				{Key: "B", Text: "2"},
			},
			CorrectAnswer: "B",
		}
		norm, err := validateAndNormalizeQuestion(q)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if norm.Points != 10 { // Default points
			t.Errorf("expected default points=10, got %d", norm.Points)
		}
	})

	t.Run("multiple choice duplicate option keys fail", func(t *testing.T) {
		q := QuestionInput{
			Text: "1 + 1 = ?",
			Type: QuestionTypeMultipleChoice,
			Options: []QuestionOptionDTO{
				{Key: "A", Text: "1"},
				{Key: "a", Text: "2"}, // Case-insensitive duplicate
			},
			CorrectAnswer: "A",
		}
		_, err := validateAndNormalizeQuestion(q)
		if !errors.Is(err, ErrInvalidQuestionOptions) {
			t.Errorf("expected ErrInvalidQuestionOptions for duplicate keys, got %v", err)
		}
	})

	t.Run("multiple choice correct answer mismatch fails", func(t *testing.T) {
		q := QuestionInput{
			Text: "1 + 1 = ?",
			Type: QuestionTypeMultipleChoice,
			Options: []QuestionOptionDTO{
				{Key: "A", Text: "1"},
				{Key: "B", Text: "2"},
			},
			CorrectAnswer: "C", // C is not in options
		}
		_, err := validateAndNormalizeQuestion(q)
		if !errors.Is(err, ErrInvalidCorrectAnswer) {
			t.Errorf("expected ErrInvalidCorrectAnswer, got %v", err)
		}
	})

	t.Run("true false valid", func(t *testing.T) {
		q := QuestionInput{
			Text:          "Earth is flat",
			Type:          QuestionTypeTrueFalse,
			CorrectAnswer: "FALSE",
		}
		_, err := validateAndNormalizeQuestion(q)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("true false invalid correct answer", func(t *testing.T) {
		q := QuestionInput{
			Text:          "Earth is flat",
			Type:          QuestionTypeTrueFalse,
			CorrectAnswer: "MAYBE",
		}
		_, err := validateAndNormalizeQuestion(q)
		if !errors.Is(err, ErrInvalidCorrectAnswer) {
			t.Errorf("expected ErrInvalidCorrectAnswer, got %v", err)
		}
	})

	t.Run("essay question clears options", func(t *testing.T) {
		q := QuestionInput{
			Text: "Jelaskan proses fotosintesis",
			Type: QuestionTypeEssay,
			Options: []QuestionOptionDTO{
				{Key: "A", Text: "Option A"},
			},
		}
		norm, err := validateAndNormalizeQuestion(q)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(norm.Options) != 0 {
			t.Errorf("expected options to be cleared for Essay, got %d options", len(norm.Options))
		}
	})
}

// Deadline Parsing Tests

func TestParseDeadlineString(t *testing.T) {
	svc := NewService(&mockRepository{}).(*service)

	t.Run("valid RFC3339", func(t *testing.T) {
		res, err := svc.parseDeadlineString("2026-07-31T23:59:59Z")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Year() != 2026 || res.Month() != 7 || res.Day() != 31 {
			t.Errorf("unexpected date: %v", res)
		}
	})

	t.Run("valid standard datetime format", func(t *testing.T) {
		res, err := svc.parseDeadlineString("2026-07-31 23:59:59")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Hour() != 23 || res.Minute() != 59 {
			t.Errorf("unexpected time: %v", res)
		}
	})

	t.Run("valid date only format", func(t *testing.T) {
		res, err := svc.parseDeadlineString("2026-07-31")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Day() != 31 {
			t.Errorf("unexpected date: %v", res)
		}
	})

	t.Run("invalid deadline format", func(t *testing.T) {
		_, err := svc.parseDeadlineString("invalid-date-string")
		if !errors.Is(err, ErrInvalidDeadline) {
			t.Errorf("expected ErrInvalidDeadline, got %v", err)
		}
	})
}

// Service Authorization & Domain Methods Tests

func TestCreateAssignment_ForbiddenForStudent(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.CreateAssignment(context.Background(), "class-1", "student-1", RoleStudent, CreateAssignmentRequest{
		Title: "Test Assignment",
	})

	if !errors.Is(err, ErrAssignmentCreateForbidden) {
		t.Errorf("expected ErrAssignmentCreateForbidden, got %v", err)
	}
}

func TestCreateAssignment_NoClassAccess(t *testing.T) {
	svc := NewService(&mockRepository{
		hasAccess: false,
	})

	_, err := svc.CreateAssignment(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAssignmentRequest{
		Title: "Test Assignment",
	})

	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess, got %v", err)
	}
}

func TestCreateAssignment_PassingScoreExceedsMaxScore(t *testing.T) {
	svc := NewService(&mockRepository{
		hasAccess: true,
	})

	_, err := svc.CreateAssignment(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAssignmentRequest{
		Title:        "Test Assignment",
		MaxScore:     100,
		PassingScore: 110, // > MaxScore
	})

	if !errors.Is(err, ErrInvalidPassingScore) {
		t.Errorf("expected ErrInvalidPassingScore, got %v", err)
	}
}

func TestCreateAssignment_QuestionPointsMismatchMaxScore(t *testing.T) {
	svc := NewService(&mockRepository{
		hasAccess: true,
	})

	_, err := svc.CreateAssignment(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAssignmentRequest{
		Title:        "Test Assignment",
		MaxScore:     100,
		PassingScore: 75,
		Questions: []QuestionInput{
			{
				Text:          "Q1",
				Type:          QuestionTypeTrueFalse,
				CorrectAnswer: "TRUE",
				Points:        50, // Total = 50 != MaxScore 100
			},
		},
	})

	if !errors.Is(err, ErrInvalidQuestionPoints) {
		t.Errorf("expected ErrInvalidQuestionPoints, got %v", err)
	}
}

func TestUpdateAssignment_ForbiddenForOtherTeacher(t *testing.T) {
	svc := NewService(&mockRepository{
		assignment: &AssignmentResponse{
			ID:     "assign-1",
			Author: AuthorDTO{ID: "teacher-owner"},
		},
	})

	_, err := svc.UpdateAssignment(context.Background(), "assign-1", "teacher-other", RoleTeacher, UpdateAssignmentRequest{
		Title: "Updated Title",
	})

	if !errors.Is(err, ErrAssignmentForbidden) {
		t.Errorf("expected ErrAssignmentForbidden for non-owner teacher, got %v", err)
	}
}

func TestUpdateAssignment_AllowedForAdmin(t *testing.T) {
	svc := NewService(&mockRepository{
		assignment: &AssignmentResponse{
			ID:     "assign-1",
			Author: AuthorDTO{ID: "teacher-owner"},
		},
		updateAssignmentRes: &AssignmentResponse{
			ID:    "assign-1",
			Title: "Updated Title By Admin",
		},
	})

	res, err := svc.UpdateAssignment(context.Background(), "assign-1", "admin-1", RoleAdmin, UpdateAssignmentRequest{
		Title: "Updated Title By Admin",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Title != "Updated Title By Admin" {
		t.Errorf("expected updated title, got %q", res.Title)
	}
}

func TestDeleteAssignment_ForbiddenForOtherTeacher(t *testing.T) {
	svc := NewService(&mockRepository{
		assignment: &AssignmentResponse{
			ID:     "assign-1",
			Author: AuthorDTO{ID: "teacher-owner"},
		},
	})

	err := svc.DeleteAssignment(context.Background(), "assign-1", "teacher-other", RoleTeacher)

	if !errors.Is(err, ErrAssignmentForbidden) {
		t.Errorf("expected ErrAssignmentForbidden for non-owner teacher, got %v", err)
	}
}

func TestGetClassAssignments_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		hasAccess: true,
		total:     25,
		assignments: []AssignmentResponse{
			{ID: "a-1", Title: "Assignment 1"},
		},
	})

	res, err := svc.GetClassAssignments(context.Background(), "class-1", "user-1", RoleStudent, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.TotalPages != 3 { // (25 + 10 - 1) / 10 = 3
		t.Errorf("expected TotalPages=3, got %d", res.TotalPages)
	}
}
