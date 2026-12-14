package gradebook

import (
	"context"
	"errors"
	"testing"

	"backend-lingualoop/pkg/dbutil"
	pkgpagination "backend-lingualoop/pkg/pagination"
)

// Mock Repository

type mockRepository struct {
	classAccess         bool
	classAccessErr      error
	assignmentAccess    bool
	assignmentAccessErr error
	gradebookRes        *ClassGradebookResponse
	gradebookErr        error
	submissions         []SubmissionDetailResponse
	totalSubmissions    int
	submissionsErr      error
	submissionDetail    *SubmissionDetailResponse
	submissionErr       error
	gradeRes            *SubmissionDetailResponse
	gradeErr            error
	submitRes           *SubmissionDetailResponse
	submitErr           error
}

func (m *mockRepository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	return m.classAccess, m.classAccessErr
}
func (m *mockRepository) CheckAssignmentAccess(ctx context.Context, userID string, userRole UserRole, assignmentID string) (bool, error) {
	return m.assignmentAccess, m.assignmentAccessErr
}
func (m *mockRepository) GetClassGradebook(ctx context.Context, classID, userID string, userRole UserRole, subjectID ...string) (*ClassGradebookResponse, error) {
	return m.gradebookRes, m.gradebookErr
}
func (m *mockRepository) GetAssignmentSubmissions(ctx context.Context, assignmentID, userID string, userRole UserRole, pagination Pagination, statusFilter string) ([]SubmissionDetailResponse, int, error) {
	return m.submissions, m.totalSubmissions, m.submissionsErr
}
func (m *mockRepository) GetSubmissionByID(ctx context.Context, submissionID, userID string, userRole UserRole) (*SubmissionDetailResponse, error) {
	if m.submissionErr != nil {
		return nil, m.submissionErr
	}
	return m.submissionDetail, nil
}
func (m *mockRepository) GradeSubmission(ctx context.Context, submissionID, teacherUserID string, userRole UserRole, req GradeSubmissionRequest) (*SubmissionDetailResponse, error) {
	if m.gradeErr != nil {
		return nil, m.gradeErr
	}
	return m.gradeRes, nil
}
func (m *mockRepository) SubmitAssignment(ctx context.Context, assignmentID, studentUserID string, req SubmitAssignmentRequest) (*SubmissionDetailResponse, error) {
	if m.submitErr != nil {
		return nil, m.submitErr
	}
	return m.submitRes, nil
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
		{"default values", 0, 0, 1, 10, 0},
		{"negative page/limit", -2, -5, 1, 10, 0},
		{"valid page 3 limit 15", 3, 15, 3, 15, 30},
		{"max limit clamp", 1, 200, 1, 100, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := pkgpagination.Normalize(tt.page, tt.limit, 10, 100)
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
			t.Errorf("expected empty clause and empty args, got %q, %v", clause, args)
		}
	})

	t.Run("valid ids", func(t *testing.T) {
		clause, args := dbutil.BuildInClause([]string{"a", "b"})
		if clause != "?, ?" {
			t.Errorf("expected '?, ?', got %q", clause)
		}
		if len(args) != 2 || args[0] != "a" || args[1] != "b" {
			t.Errorf("unexpected args: %v", args)
		}
	})
}

// Service Logic Tests

func TestGetClassGradebook_Unauthorized(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: false})

	_, err := svc.GetClassGradebook(context.Background(), "class-1", "user-1", RoleStudent)
	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess, got %v", err)
	}
}

func TestGetClassGradebook_Success(t *testing.T) {
	expected := &ClassGradebookResponse{ClassID: "class-1", ClassName: "X IPA 1"}
	svc := NewService(&mockRepository{classAccess: true, gradebookRes: expected})

	res, err := svc.GetClassGradebook(context.Background(), "class-1", "user-1", RoleTeacher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ClassName != "X IPA 1" {
		t.Errorf("expected ClassName='X IPA 1', got %q", res.ClassName)
	}
}

func TestGetAssignmentSubmissions_Unauthorized(t *testing.T) {
	svc := NewService(&mockRepository{assignmentAccess: false})

	_, err := svc.GetAssignmentSubmissions(context.Background(), "assign-1", "user-1", RoleStudent, 1, 10, "")
	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess, got %v", err)
	}
}

func TestGetAssignmentSubmissions_TotalPagesCalculation(t *testing.T) {
	svc := NewService(&mockRepository{
		assignmentAccess: true,
		totalSubmissions: 35,
		submissions:      []SubmissionDetailResponse{{ID: "sub-1"}},
	})

	res, err := svc.GetAssignmentSubmissions(context.Background(), "assign-1", "teacher-1", RoleTeacher, 1, 10, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TotalPages != 4 { // (35 + 10 - 1) / 10 = 4
		t.Errorf("expected TotalPages=4, got %d", res.TotalPages)
	}
}

func TestGradeSubmission_ForbiddenForStudent(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.GradeSubmission(context.Background(), "sub-1", "student-1", RoleStudent, GradeSubmissionRequest{TotalScore: 80})
	if !errors.Is(err, ErrGradeForbidden) {
		t.Errorf("expected ErrGradeForbidden, got %v", err)
	}
}

func TestGradeSubmission_ScoreOutOfBounds(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		submissionDetail: &SubmissionDetailResponse{
			ID:       "sub-1",
			ClassID:  "class-1",
			MaxScore: 100,
		},
	})

	t.Run("score below zero", func(t *testing.T) {
		_, err := svc.GradeSubmission(context.Background(), "sub-1", "teacher-1", RoleTeacher, GradeSubmissionRequest{TotalScore: -5})
		if !errors.Is(err, ErrInvalidGradeScore) {
			t.Errorf("expected ErrInvalidGradeScore, got %v", err)
		}
	})

	t.Run("score above max score", func(t *testing.T) {
		_, err := svc.GradeSubmission(context.Background(), "sub-1", "teacher-1", RoleTeacher, GradeSubmissionRequest{TotalScore: 105})
		if !errors.Is(err, ErrInvalidGradeScore) {
			t.Errorf("expected ErrInvalidGradeScore, got %v", err)
		}
	})
}

func TestSubmitAssignment_ForbiddenForNonStudent(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.SubmitAssignment(context.Background(), "assign-1", "teacher-1", RoleTeacher, SubmitAssignmentRequest{
		SubmittedFileURL: "http://example.com/file.pdf",
	})
	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess for non-student submitter, got %v", err)
	}
}

func TestSubmitAssignment_EmptySubmission(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.SubmitAssignment(context.Background(), "assign-1", "student-1", RoleStudent, SubmitAssignmentRequest{
		SubmittedFileURL:  "",
		SubmittedFileName: "",
		Answers:           nil,
	})
	if !errors.Is(err, ErrEmptySubmission) {
		t.Errorf("expected ErrEmptySubmission, got %v", err)
	}
}
