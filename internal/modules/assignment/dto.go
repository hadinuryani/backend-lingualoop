package assignment

import "time"

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleTeacher UserRole = "teacher"
	RoleStudent UserRole = "student"
)

const (
	AcademicYearStatusActive = "Aktif"

	AssignmentTypeWeekly    = "MINGGUAN"
	AssignmentTypeDailyTask = "TUGAS_HARIAN"
	AssignmentTypeUTS       = "UTS"
	AssignmentTypeUAS       = "UAS"
	AssignmentTypeQuiz      = "QUIZ"
	AssignmentTypePractice  = "PRAKTIK"
	AssignmentTypeOther     = "LAINNYA"

	QuestionModeStatic = "STATIC"
	QuestionModeRandom = "RANDOM"

	SubmissionTypeFile = "FILE"
	SubmissionTypeQuiz = "QUIZ"
	SubmissionTypeBoth = "BOTH"

	DeadlineModeSoft = "SOFT"
	DeadlineModeHard = "HARD"

	AssignmentStatusDraft     = "DRAFT"
	AssignmentStatusPublished = "PUBLISHED"
	AssignmentStatusClosed    = "CLOSED"
	AssignmentStatusArchived  = "ARCHIVED"

	QuestionTypeMultipleChoice = "MULTIPLE_CHOICE"
	QuestionTypeEssay          = "ESSAY"
	QuestionTypeTrueFalse      = "TRUE_FALSE"
	QuestionTypeShortAnswer    = "SHORT_ANSWER"
)

type AuthorDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Photo string `json:"photo,omitempty"`
}

func newAuthorDTO(id, name, roleStr, photoStr string) AuthorDTO {
	displayRole := roleStr
	switch UserRole(roleStr) {
	case RoleTeacher:
		displayRole = "Guru Mata Pelajaran"
	case RoleStudent:
		displayRole = "Siswa"
	case RoleAdmin:
		displayRole = "Administrator"
	}
	return AuthorDTO{
		ID:    id,
		Name:  name,
		Role:  displayRole,
		Photo: photoStr,
	}
}

type QuestionOptionDTO struct {
	Key  string `json:"key"`  // e.g. "A", "B", "C", "D"
	Text string `json:"text"` // e.g. "Pilihan A"
}

type QuestionDTO struct {
	ID            string              `json:"id,omitempty"`
	AssignmentID  string              `json:"assignmentId,omitempty"`
	Type          string              `json:"type"` // MULTIPLE_CHOICE, ESSAY, TRUE_FALSE, SHORT_ANSWER
	Text          string              `json:"text"`
	Image         string              `json:"image,omitempty"`
	Options       []QuestionOptionDTO `json:"options,omitempty"`
	CorrectAnswer string              `json:"correctAnswer,omitempty"` // Omitted for Students!
	AnswerGuide   string              `json:"answerGuide,omitempty"`   // Omitted for Students!
	Points        int                 `json:"points"`
	SortOrder     int                 `json:"sortOrder"`
}

type QuestionInput struct {
	ID            string              `json:"id"`
	Type          string              `json:"type"`
	Text          string              `json:"text"`
	Image         string              `json:"image"`
	Options       []QuestionOptionDTO `json:"options"`
	CorrectAnswer string              `json:"correctAnswer"`
	AnswerGuide   string              `json:"answerGuide"`
	Points        int                 `json:"points"`
}

type AssignmentResponse struct {
	ID                  string        `json:"id"`
	ClassID             string        `json:"classId"`
	SubjectID           string        `json:"subjectId,omitempty"`
	SubjectName         string        `json:"subjectName,omitempty"`
	Title               string        `json:"title"`
	Description         string        `json:"description"`
	Type                string        `json:"type"` // MINGGUAN, TUGAS_HARIAN, UTS, UAS, QUIZ, PRAKTIK, LAINNYA
	QuestionMode        string        `json:"questionMode"` // STATIC, RANDOM
	SubmissionType      string        `json:"submissionType"` // FILE, QUIZ, BOTH
	AttachmentURL       string        `json:"attachmentUrl,omitempty"`
	AttachmentName      string        `json:"attachmentName,omitempty"`
	DeadlineMode        string        `json:"deadlineMode"`
	DeadlineAt          *time.Time    `json:"deadlineAt,omitempty"`
	DeadlineStr         string        `json:"deadlineStr,omitempty"`
	MaxScore            int           `json:"maxScore"`
	PassingScore        int           `json:"passingScore"`
	RandomQuestionCount *int          `json:"randomQuestionCount,omitempty"`
	Status              string        `json:"status"` // DRAFT, PUBLISHED, CLOSED, ARCHIVED
	Author              AuthorDTO     `json:"author"`
	CreatedAt           time.Time     `json:"createdAt"`
	Date                string        `json:"date"`
	Questions           []QuestionDTO `json:"questions"`
	QuestionsCount      int           `json:"questionsCount"`
	QuestionTypeSummary string        `json:"questionTypeSummary"` // MULTIPLE_CHOICE, ESSAY, CAMPURAN
	CommentsCount       int           `json:"commentsCount"`
	AverageScore        *float64      `json:"averageScore,omitempty"`
}

type PaginatedAssignmentsResponse struct {
	Data       []AssignmentResponse `json:"data"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	Total      int                  `json:"total"`
	TotalPages int                  `json:"totalPages"`
}

type CreateAssignmentRequest struct {
	SubjectID           string          `json:"subjectId"`
	Title               string          `json:"title" binding:"required"`
	Description         string          `json:"description"`
	Type                string          `json:"type"` // MINGGUAN, TUGAS_HARIAN, UTS, UAS, QUIZ, PRAKTIK, LAINNYA
	QuestionMode        string          `json:"questionMode"` // STATIC, RANDOM
	SubmissionType      string          `json:"submissionType"` // FILE, QUIZ, BOTH
	AttachmentURL       string          `json:"attachmentUrl"`
	AttachmentName      string          `json:"attachmentName"`
	DeadlineMode        string          `json:"deadlineMode"`
	DeadlineAt          string          `json:"deadlineAt"` // "2026-07-31 23:59:59"
	ParsedDeadlineAt    *time.Time      `json:"-"`
	MaxScore            int             `json:"maxScore"`
	PassingScore        int             `json:"passingScore"`
	RandomQuestionCount *int            `json:"randomQuestionCount"`
	Status              string          `json:"status"` // DRAFT, PUBLISHED
	Questions           []QuestionInput `json:"questions"`
}

type UpdateAssignmentRequest struct {
	SubjectID           string          `json:"subjectId"`
	Title               string          `json:"title" binding:"required"`
	Description         string          `json:"description"`
	Type                string          `json:"type"`
	QuestionMode        string          `json:"questionMode"`
	SubmissionType      string          `json:"submissionType"`
	AttachmentURL       string          `json:"attachmentUrl"`
	AttachmentName      string          `json:"attachmentName"`
	DeadlineMode        string          `json:"deadlineMode"`
	DeadlineAt          string          `json:"deadlineAt"`
	ParsedDeadlineAt    *time.Time      `json:"-"`
	MaxScore            int             `json:"maxScore"`
	PassingScore        int             `json:"passingScore"`
	RandomQuestionCount *int            `json:"randomQuestionCount"`
	Status              string          `json:"status"`
	Questions           []QuestionInput `json:"questions"`
}

type UpdateAssignmentStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
type CommentDTO struct {
	ID           string    `json:"id"`
	AssignmentID string    `json:"assignmentId,omitempty"`
	Author       AuthorDTO `json:"author"`
	CreatedAt    time.Time `json:"createdAt"`
	Date         string    `json:"date"`
	Content      string    `json:"content"`
	ParentID     *string   `json:"parentId"`
}

type PaginatedCommentsResponse struct {
	Data       []CommentDTO `json:"data"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
	Total      int          `json:"total"`
	TotalPages int          `json:"totalPages"`
}

type CreateCommentRequest struct {
	Content  string  `json:"content" binding:"required"`
	ParentID *string `json:"parentId,omitempty"`
}

type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required"`
}
