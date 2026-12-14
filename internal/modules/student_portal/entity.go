package student_portal

import "time"

type StudentClassContext struct {
	StudentID       string
	StudentName     string
	NIS             string
	ClassID         string
	ClassName       string
	MajorName       string
	AcademicYearID  string
	AcademicYear    string
	Semester        string
	HomeroomTeacher string
	PassingGrade    int
}

type ScheduleConfig struct {
	PeriodsPerDay  int
	PeriodDuration int
	StartTime      string
}

type StudentScheduleRow struct {
	ID          string
	Day         string
	Period      int
	SubjectName string
	TeacherName string
	Room        string
}

type DashboardTaskRow struct {
	ID             string
	AssignmentID   string
	ClassID        string
	SubjectID      string
	SubjectName    string
	Title          string
	TypeLabel      string
	SubmissionType string
	QuestionsCount int
	DeadlineAt     *time.Time
	SubmittedCount int
}

type DashboardAnnouncementRow struct {
	ID             string
	ClassID        string
	SubjectID      string
	SubjectClassID string
	TeacherName    string
	SubjectName    string
	Content        string
	CreatedAt      time.Time
}

type GradeAssessmentRow struct {
	AssignmentID   string
	SubjectID      string
	SubjectName    string
	SubjectCode    string
	TeacherName    string
	Title          string
	Type           string
	Score          *float64
	MaxScore       int
	PassingScore   int
	TeacherNote    string
	GradedAt       *time.Time
	SubmissionDate *time.Time
}
