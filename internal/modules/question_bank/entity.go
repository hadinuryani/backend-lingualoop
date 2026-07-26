package question_bank

import "time"

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleTeacher UserRole = "teacher"
)

type QuestionBankTopic struct {
	ID        string     `json:"id"`
	TeacherID string     `json:"teacher_id"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type QuestionBankItem struct {
	ID            string     `json:"id"`
	TeacherID     string     `json:"teacher_id"`
	TopicID       string     `json:"topic_id"`
	TopicName     string     `json:"topic_name,omitempty"`
	QuestionType  string     `json:"question_type"`
	QuestionText  string     `json:"question_text"`
	QuestionImage *string    `json:"question_image,omitempty"`
	Options       *string    `json:"options,omitempty"` // RAW JSON string
	CorrectAnswer *string    `json:"correct_answer,omitempty"`
	AnswerGuide   *string    `json:"answer_guide,omitempty"`
	Points        int        `json:"points"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}
