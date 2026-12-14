package announcement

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
	announcements       []AnnouncementResponse
	totalAnnouncements  int
	announcementsErr    error
	announcement        *AnnouncementResponse
	announcementErr     error
	createAnnRes        *AnnouncementResponse
	createAnnErr        error
	updateAnnRes        *AnnouncementResponse
	updateAnnErr        error
	deleteAnnErr        error
	commentRes          *CommentDTO
	addCommentErr       error
	commentDetail       *CommentDTO
	getCommentErr       error
	deleteCommentErr    error
	comments            []CommentDTO
	totalComments       int
	commentsErr         error
	parentValid         bool
	parentValidErr      error
	votePollErr         error
}

func (m *mockRepository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	return m.classAccess, m.classAccessErr
}
func (m *mockRepository) GetAnnouncementsByClassID(ctx context.Context, classID, currentUserID string, pagination Pagination, subjectID ...string) ([]AnnouncementResponse, int, error) {
	return m.announcements, m.totalAnnouncements, m.announcementsErr
}
func (m *mockRepository) GetAnnouncementByID(ctx context.Context, announcementID, currentUserID string) (*AnnouncementResponse, error) {
	if m.announcementErr != nil {
		return nil, m.announcementErr
	}
	if m.announcement != nil {
		return m.announcement, nil
	}
	return nil, ErrAnnouncementNotFound
}
func (m *mockRepository) CreateAnnouncement(ctx context.Context, classID, userID string, req CreateAnnouncementRequest) (*AnnouncementResponse, error) {
	if m.createAnnErr != nil {
		return nil, m.createAnnErr
	}
	return m.createAnnRes, nil
}
func (m *mockRepository) UpdateAnnouncement(ctx context.Context, announcementID, currentUserID string, req UpdateAnnouncementRequest) (*AnnouncementResponse, error) {
	if m.updateAnnErr != nil {
		return nil, m.updateAnnErr
	}
	return m.updateAnnRes, nil
}
func (m *mockRepository) DeleteAnnouncement(ctx context.Context, announcementID string) error {
	return m.deleteAnnErr
}
func (m *mockRepository) AddComment(ctx context.Context, announcementID, userID string, req CreateCommentRequest) (*CommentDTO, error) {
	if m.addCommentErr != nil {
		return nil, m.addCommentErr
	}
	return m.commentRes, nil
}
func (m *mockRepository) DeleteComment(ctx context.Context, commentID string) error {
	return m.deleteCommentErr
}
func (m *mockRepository) UpdateComment(ctx context.Context, commentID, content string) (*CommentDTO, error) {
	return m.commentRes, nil
}
func (m *mockRepository) GetCommentByID(ctx context.Context, commentID string) (*CommentDTO, error) {
	if m.getCommentErr != nil {
		return nil, m.getCommentErr
	}
	if m.commentDetail != nil {
		return m.commentDetail, nil
	}
	return nil, ErrCommentNotFound
}
func (m *mockRepository) GetPaginatedCommentsByAnnouncementID(ctx context.Context, announcementID string, pagination Pagination) ([]CommentDTO, int, error) {
	return m.comments, m.totalComments, m.commentsErr
}
func (m *mockRepository) ValidateCommentParent(ctx context.Context, announcementID, parentID string) (bool, error) {
	return m.parentValid, m.parentValidErr
}
func (m *mockRepository) GetAnnouncementIDByPollID(ctx context.Context, pollID string) (string, error) {
	return "ann-1", nil
}
func (m *mockRepository) VotePoll(ctx context.Context, pollID, optionID, userID string) error {
	return m.votePollErr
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

	clause, args = dbutil.BuildInClause([]string{"1", "2"})
	if clause != "?, ?" || len(args) != 2 {
		t.Errorf("expected '?, ?', got %q, %v", clause, args)
	}
}

// Service Logic Tests

func TestCreateAnnouncement_ForbiddenForStudent(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.CreateAnnouncement(context.Background(), "class-1", "student-1", RoleStudent, CreateAnnouncementRequest{
		Content: "Hello",
	})
	if !errors.Is(err, ErrAnnouncementCreateForbidden) {
		t.Errorf("expected ErrAnnouncementCreateForbidden, got %v", err)
	}
}

func TestCreateAnnouncement_UnauthorizedAccess(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: false})

	_, err := svc.CreateAnnouncement(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAnnouncementRequest{
		Content: "Hello",
	})
	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess, got %v", err)
	}
}

func TestCreateAnnouncement_InvalidContent(t *testing.T) {
	svc := NewService(&mockRepository{classAccess: true})

	// Both content and poll are empty
	_, err := svc.CreateAnnouncement(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAnnouncementRequest{
		Content: "   ",
	})
	if !errors.Is(err, ErrInvalidAnnouncementContent) {
		t.Errorf("expected ErrInvalidAnnouncementContent, got %v", err)
	}

	// Poll has only 1 option
	_, err = svc.CreateAnnouncement(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAnnouncementRequest{
		Content: "",
		Poll: &CreatePollRequest{
			Question: "Which day?",
			Options:  []string{"Monday"},
		},
	})
	if !errors.Is(err, ErrInvalidAnnouncementContent) {
		t.Errorf("expected ErrInvalidAnnouncementContent for poll with <2 options, got %v", err)
	}
}

func TestCreateAnnouncement_ValidWithPoll(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess:  true,
		createAnnRes: &AnnouncementResponse{ID: "ann-1", Content: "Ann text"},
	})

	res, err := svc.CreateAnnouncement(context.Background(), "class-1", "teacher-1", RoleTeacher, CreateAnnouncementRequest{
		Content: "",
		Poll: &CreatePollRequest{
			Question: "Which day?",
			Options:  []string{"Monday", "Tuesday"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ID != "ann-1" {
		t.Errorf("expected ID='ann-1', got %q", res.ID)
	}
}

func TestUpdateAnnouncement_ForbiddenForNonAuthor(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		announcement: &AnnouncementResponse{
			ID:      "ann-1",
			ClassID: "class-1",
			Author:  AuthorDTO{ID: "teacher-owner"},
		},
	})

	_, err := svc.UpdateAnnouncement(context.Background(), "ann-1", "student-other", RoleStudent, UpdateAnnouncementRequest{
		Content: "Updated content",
	})
	if !errors.Is(err, ErrAnnouncementForbidden) {
		t.Errorf("expected ErrAnnouncementForbidden, got %v", err)
	}
}

func TestDeleteAnnouncement_AllowedForAdmin(t *testing.T) {
	svc := NewService(&mockRepository{
		classAccess: true,
		announcement: &AnnouncementResponse{
			ID:      "ann-1",
			ClassID: "class-1",
			Author:  AuthorDTO{ID: "teacher-owner"},
		},
		deleteAnnErr: nil,
	})

	err := svc.DeleteAnnouncement(context.Background(), "ann-1", "admin-1", RoleAdmin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAddComment_InvalidParent(t *testing.T) {
	parentID := "comment-parent-1"
	svc := NewService(&mockRepository{
		announcement: &AnnouncementResponse{ID: "ann-1", ClassID: "class-1"},
		classAccess:  true,
		parentValid:  false, // Parent not belonging to same announcement
	})

	_, err := svc.AddComment(context.Background(), "ann-1", "user-1", RoleStudent, CreateCommentRequest{
		Content:  "Valid comment text",
		ParentID: &parentID,
	})
	if !errors.Is(err, ErrInvalidParentComment) {
		t.Errorf("expected ErrInvalidParentComment, got %v", err)
	}
}
