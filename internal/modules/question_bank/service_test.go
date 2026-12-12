package question_bank

import (
	"context"
	"errors"
	"testing"
)

// Mock Repository

type mockRepository struct {
	teacherID    string
	teacherIDErr error
	topics       []TopicDTO
	topicsErr    error
	createdTopic *TopicDTO
	createTopErr error
	deleteTopErr error
	questions    []QuestionDTO
	questionsErr error
	question     *QuestionDTO
	questionErr  error
	createQueRes *QuestionDTO
	createQueErr error
	updateQueRes *QuestionDTO
	updateQueErr error
	deleteQueErr error
}

func (m *mockRepository) GetTeacherIDByUserID(ctx context.Context, userID string) (string, error) {
	if m.teacherIDErr != nil {
		return "", m.teacherIDErr
	}
	return m.teacherID, nil
}
func (m *mockRepository) GetTopics(ctx context.Context, teacherID string) ([]TopicDTO, error) {
	return m.topics, m.topicsErr
}
func (m *mockRepository) CreateTopic(ctx context.Context, teacherID, name string) (*TopicDTO, error) {
	if m.createTopErr != nil {
		return nil, m.createTopErr
	}
	return m.createdTopic, nil
}
func (m *mockRepository) UpdateTopic(ctx context.Context, teacherID, topicID, name string) (*TopicDTO, error) {
	return m.createdTopic, nil
}
func (m *mockRepository) DeleteTopic(ctx context.Context, teacherID, topicID string) error {
	return m.deleteTopErr
}
func (m *mockRepository) GetQuestions(ctx context.Context, teacherID string, topicName, questionType, searchQuery string) ([]QuestionDTO, error) {
	return m.questions, m.questionsErr
}
func (m *mockRepository) GetQuestionByID(ctx context.Context, teacherID, questionID string) (*QuestionDTO, error) {
	if m.questionErr != nil {
		return nil, m.questionErr
	}
	return m.question, nil
}
func (m *mockRepository) CreateQuestion(ctx context.Context, teacherID string, req CreateQuestionRequest) (*QuestionDTO, error) {
	if m.createQueErr != nil {
		return nil, m.createQueErr
	}
	return m.createQueRes, nil
}
func (m *mockRepository) UpdateQuestion(ctx context.Context, teacherID, questionID string, req UpdateQuestionRequest) (*QuestionDTO, error) {
	if m.updateQueErr != nil {
		return nil, m.updateQueErr
	}
	return m.updateQueRes, nil
}
func (m *mockRepository) DeleteQuestion(ctx context.Context, teacherID, questionID string) error {
	return m.deleteQueErr
}

// Tests

func TestGetBankSoalData_StudentUnauthorized(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.GetBankSoalData(context.Background(), "student-1", UserRole("student"), "", "", "")
	if !errors.Is(err, ErrUnauthorizedAccess) {
		t.Errorf("expected ErrUnauthorizedAccess, got %v", err)
	}
}

func TestGetBankSoalData_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		teacherID: "t-1",
		topics:    []TopicDTO{{ID: "top-1", Name: "Matematika"}},
		questions: []QuestionDTO{{ID: "q-1", QuestionText: "1+1=?"}},
	})

	res, err := svc.GetBankSoalData(context.Background(), "user-1", RoleTeacher, "", "multiple_choice", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(res.Topics) != 1 || res.Total != 1 {
		t.Errorf("unexpected response: %+v", res)
	}
}

func TestCreateTopic_EmptyName(t *testing.T) {
	svc := NewService(&mockRepository{teacherID: "t-1"})

	_, err := svc.CreateTopic(context.Background(), "user-1", RoleTeacher, CreateTopicRequest{Name: "   "})
	if !errors.Is(err, ErrInvalidQuestionData) {
		t.Errorf("expected ErrInvalidQuestionData, got %v", err)
	}
}

func TestCreateTopic_Success(t *testing.T) {
	expected := &TopicDTO{ID: "top-1", Name: "Fisika"}
	svc := NewService(&mockRepository{teacherID: "t-1", createdTopic: expected})

	res, err := svc.CreateTopic(context.Background(), "user-1", RoleTeacher, CreateTopicRequest{Name: "Fisika"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Name != "Fisika" {
		t.Errorf("expected Fisika, got %q", res.Name)
	}
}

func TestCreateQuestion_InvalidData(t *testing.T) {
	svc := NewService(&mockRepository{teacherID: "t-1"})

	t.Run("empty question text", func(t *testing.T) {
		_, err := svc.CreateQuestion(context.Background(), "user-1", RoleTeacher, CreateQuestionRequest{
			QuestionText: "",
			TopicName:    "Math",
		})
		if !errors.Is(err, ErrInvalidQuestionData) {
			t.Errorf("expected ErrInvalidQuestionData, got %v", err)
		}
	})

	t.Run("missing topic", func(t *testing.T) {
		_, err := svc.CreateQuestion(context.Background(), "user-1", RoleTeacher, CreateQuestionRequest{
			QuestionText: "Valid Question",
			TopicID:      "",
			TopicName:    "",
		})
		if !errors.Is(err, ErrInvalidQuestionData) {
			t.Errorf("expected ErrInvalidQuestionData, got %v", err)
		}
	})
}
