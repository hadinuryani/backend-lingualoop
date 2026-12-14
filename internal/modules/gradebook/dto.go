package gradebook

import (
	"time"

	pkgpagination "backend-lingualoop/pkg/pagination"
)

type Pagination = pkgpagination.Params

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleTeacher UserRole = "teacher"
	RoleStudent UserRole = "student"
)

type SubmissionStatus string

const (
	StatusPending    SubmissionStatus = "PENDING"
	StatusInProgress SubmissionStatus = "IN_PROGRESS"
	StatusSubmitted  SubmissionStatus = "SUBMITTED"
	StatusGraded     SubmissionStatus = "GRADED"
	StatusLate       SubmissionStatus = "LATE"
)

type StudentSummaryDTO struct {
	StudentID       string  `json:"studentId"`
	StudentName     string  `json:"studentName"`
	NISN            string  `json:"nisn,omitempty"`
	NIPD            string  `json:"nipd,omitempty"`
	AvatarURL       string  `json:"avatarUrl,omitempty"`
	AverageScore    float64 `json:"averageScore"`
	SubmittedCount  int     `json:"submittedCount"`
	GradedCount     int     `json:"gradedCount"`
	TotalAssignments int    `json:"totalAssignments"`
}

type AssignmentHeaderDTO struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	SubjectName  string    `json:"subjectName"`
	MaxScore     int       `json:"maxScore"`
	PassingScore int       `json:"passingScore"`
	DeadlineStr  string    `json:"deadlineStr,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"createdAt"`
}

type StudentGradeCellDTO struct {
	StudentID     string     `json:"studentId"`
	AssignmentID  string     `json:"assignmentId"`
	SubmissionID  string     `json:"submissionId,omitempty"`
	Status        string     `json:"status"` // PENDING, SUBMITTED, GRADED, LATE
	Score         *float64   `json:"score,omitempty"`
	IsLate        bool       `json:"isLate"`
	SubmittedAt   *time.Time `json:"submittedAt,omitempty"`
	SubmittedStr  string     `json:"submittedStr,omitempty"`
}

type ClassGradebookResponse struct {
	ClassID             string                 `json:"classId"`
	ClassName           string                 `json:"className"`
	TotalStudents       int                    `json:"totalStudents"`
	TotalAssignments    int                    `json:"totalAssignments"`
	ClassAverageScore   float64                `json:"classAverageScore"`
	SubmissionRate      float64                `json:"submissionRate"` // Percentage 0-100%
	Assignments         []AssignmentHeaderDTO  `json:"assignments"`
	Students            []StudentSummaryDTO    `json:"students"`
	Matrix              []StudentGradeCellDTO  `json:"matrix"`
}

type StudentAnswerDTO struct {
	ID                  string   `json:"id,omitempty"`
	QuestionID          string   `json:"questionId"`
	QuestionText        string   `json:"questionText"`
	QuestionType        string   `json:"questionType"`
	QuestionImage       string   `json:"questionImage,omitempty"`
	Points              int      `json:"points"`
	CorrectAnswer       string   `json:"correctAnswer,omitempty"`
	AnswerGuide         string   `json:"answerGuide,omitempty"`
	StudentAnswerText   string   `json:"studentAnswerText,omitempty"`
	SelectedOption      string   `json:"selectedOption,omitempty"`
	AnswerFileURL       string   `json:"answerFileUrl,omitempty"`
	IsCorrect           *bool    `json:"isCorrect,omitempty"`
	Score               *float64 `json:"score,omitempty"`
	TeacherFeedback     string   `json:"teacherFeedback,omitempty"`
}

type SubmissionDetailResponse struct {
	ID                string             `json:"id"`
	AssignmentID      string             `json:"assignmentId"`
	AssignmentTitle   string             `json:"assignmentTitle"`
	ClassID           string             `json:"classId"`
	StudentID         string             `json:"studentId"`
	StudentName       string             `json:"studentName"`
	StudentNISN       string             `json:"studentNisn,omitempty"`
	Status            string             `json:"status"`
	SubmittedFileURL  string             `json:"submittedFileUrl,omitempty"`
	SubmittedFileName string             `json:"submittedFileName,omitempty"`
	SubmittedAt       *time.Time         `json:"submittedAt,omitempty"`
	SubmittedStr      string             `json:"submittedStr,omitempty"`
	IsLate            bool               `json:"isLate"`
	TotalScore        *float64           `json:"totalScore,omitempty"`
	MaxScore          int                `json:"maxScore"`
	GradedBy          string             `json:"gradedBy,omitempty"`
	GradedByName      string             `json:"gradedByName,omitempty"`
	GradedAt          *time.Time         `json:"gradedAt,omitempty"`
	TeacherNotes      string             `json:"teacherNotes,omitempty"`
	Answers           []StudentAnswerDTO `json:"answers"`
}

type PaginatedSubmissionsResponse struct {
	Data       []SubmissionDetailResponse `json:"data"`
	Page       int                        `json:"page"`
	Limit      int                        `json:"limit"`
	Total      int                        `json:"total"`
	TotalPages int                        `json:"totalPages"`
}

type GradeQuestionInput struct {
	QuestionID      string   `json:"questionId" binding:"required"`
	Score           float64  `json:"score"`
	IsCorrect       *bool    `json:"isCorrect"`
	TeacherFeedback string   `json:"teacherFeedback"`
}

type GradeSubmissionRequest struct {
	TotalScore   float64              `json:"totalScore"`
	TeacherNotes string               `json:"teacherNotes"`
	QuestionGrades []GradeQuestionInput `json:"questionGrades"`
}

type StudentSubmitAnswerInput struct {
	QuestionID     string `json:"questionId" binding:"required"`
	AnswerText     string `json:"answerText"`
	SelectedOption string `json:"selectedOption"`
	AnswerFileURL  string `json:"answerFileUrl"`
}

type SubmitAssignmentRequest struct {
	SubmittedFileURL  string                     `json:"submittedFileUrl"`
	SubmittedFileName string                     `json:"submittedFileName"`
	Answers           []StudentSubmitAnswerInput `json:"answers"`
}
