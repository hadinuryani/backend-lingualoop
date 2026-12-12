package teacher_portal

const (
	StatusUpcoming = "Mendatang"
	StatusRunning  = "Sedang Berlangsung"
	StatusFinished = "Selesai"

	AcademicYearStatusActive   = "Aktif"
	AcademicYearStatusFinished = "Selesai"
	AcademicYearStatusInactive = "Inaktif"
)

type TeacherClassResponse struct {
	ID                    string `json:"id"`
	TeacherSubjectClassID string `json:"teacher_subject_class_id,omitempty"`
	SubjectID             string `json:"subject_id,omitempty"`
	Name                  string `json:"name"`
	Major                 string `json:"major"`
	Enrolled              int    `json:"enrolled"`
	TotalStudents         int    `json:"total_students"`
	TotalStudentsCamel    int    `json:"totalStudents"`
	TotalSiswa            int    `json:"total_siswa"`
	Capacity              int    `json:"capacity"`
	Subject               string `json:"subject"`
	Room                  string `json:"room"`
	LogoFileID            string `json:"logo_file_id"`
	Logo                  string `json:"logo"`
	LogoURL               string `json:"logo_url"`
	ScheduleDay           string `json:"schedule_day"`
	ScheduleTime          string `json:"schedule_time"`
	NextClass             string `json:"next_class"`
}

type ArchivedClassDTO struct {
	ID              string  `json:"id"`
	SubjectID       string  `json:"subject_id,omitempty"`
	Name            string  `json:"name"`
	Subject         string  `json:"subject"`
	AcademicYear    string  `json:"academicYear"`
	Semester        string  `json:"semester"`
	Major           string  `json:"major"`
	Enrolled        int     `json:"enrolled"`
	HomeroomTeacher string  `json:"homeroomTeacher"`
	ClassAverage    float64 `json:"classAverage"`
	TopGrade        float64 `json:"topGrade"`
	PassRate        string  `json:"passRate"`
	ArchivedDate    string  `json:"archivedDate"`
}

type ScheduleItem struct {
	ID        string `json:"id"`
	Day       string `json:"day"`
	Period    int    `json:"period"`
	Time      string `json:"time,omitempty"`
	ClassID   string `json:"classId"`
	ClassName string `json:"className"`
	Room      string `json:"room"`
	Subject   string `json:"subject"`
	Major     string `json:"major"`
	Status    string `json:"status,omitempty"`
}

type DailySchedule struct {
	IsHoliday   bool           `json:"isHoliday"`
	HolidayName string         `json:"holidayName,omitempty"`
	Classes     []ScheduleItem `json:"classes"`
}

type TeacherScheduleResponse struct {
	TodaySchedule  []ScheduleItem            `json:"todaySchedule"`
	WeeklySchedule map[string]*DailySchedule `json:"weeklySchedule"`
}

type TeacherProfileDTO struct {
	ID            string  `json:"id"`
	UserID        string  `json:"user_id"`
	Photo         *string `json:"photo"`
	NIP           string  `json:"nip"`
	FullName      string  `json:"full_name"`
	Gender        string  `json:"gender"`
	BirthPlace    string  `json:"birth_place"`
	BirthDate     string  `json:"birth_date"`
	Phone         string  `json:"phone"`
	AddressRegion string  `json:"address_region"`
	AddressDetail string  `json:"address_detail"`
	Status              string  `json:"status"`
	Email               string  `json:"email"`
	Username            string  `json:"username"`
	IsHomeroomTeacher   bool    `json:"is_homeroom_teacher"`
	PendingGradingCount int     `json:"pending_grading_count"`
}

type UpdateTeacherProfileRequest struct {
	Photo         *string `json:"photo"`
	NIP           string  `json:"nip"`
	FullName      string  `json:"full_name" binding:"required"`
	Gender        string  `json:"gender"`
	BirthPlace    string  `json:"birth_place"`
	BirthDate     string  `json:"birth_date"`
	Phone         string  `json:"phone"`
	AddressRegion string  `json:"address_region"`
	AddressDetail string  `json:"address_detail"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

type HomeroomHistoryDTO struct {
	ID           string   `json:"id"`
	AcademicYear string   `json:"academicYear"`
	Semester     string   `json:"semester"`
	ClassName    string   `json:"className"`
	Major        string   `json:"major"`
	TotalStudents int     `json:"totalStudents"`
	ClassAverage float64  `json:"classAverage"`
	PassRate     float64  `json:"passRate"`
	Status       string   `json:"status"`
	Notes        string   `json:"notes"`
	Achievements []string `json:"achievements"`
}

type HomeroomRombelInfoDTO struct {
	ID                       string  `json:"id"`
	ClassName                string  `json:"className"`
	Major                    string  `json:"major"`
	HomeroomTeacher          string  `json:"homeroomTeacher"`
	AcademicYear             string  `json:"academicYear"`
	TotalStudents            int     `json:"totalStudents"`
	ClassAverage             float64 `json:"classAverage"`
	AssignmentCompletionRate float64 `json:"assignmentCompletionRate"`
	TotalLateAssignments     int     `json:"totalLateAssignments"`
	TotalMissingAssignments  int     `json:"totalMissingAssignments"`
	StudentsNeedAttention    int     `json:"studentsNeedAttention"`
}

type HomeroomSubmissionDTO struct {
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Time   string  `json:"time"`
	Score  float64 `json:"score"`
}

type HomeroomAssignmentDTO struct {
	ID                 string                  `json:"id"`
	Title              string                  `json:"title"`
	ShortTitle         string                  `json:"shortTitle"`
	Deadline           string                  `json:"deadline"`
	TotalSubmitted     int                     `json:"totalSubmitted"`
	LateCount          int                     `json:"lateCount"`
	MissingCount       int                     `json:"missingCount"`
	StudentSubmissions []HomeroomSubmissionDTO `json:"studentSubmissions"`
}

type HomeroomRosterStudentDTO struct {
	Name         string  `json:"name"`
	NISN         string  `json:"nisn"`
	Rank         int     `json:"rank"`
	LateCount    int     `json:"lateCount"`
	MissingCount int     `json:"missingCount"`
	Tugas        float64 `json:"tugas"`
	UTS          float64 `json:"uts"`
	UAS          float64 `json:"uas"`
	Avg          float64 `json:"avg"`
	StatusText   string  `json:"statusText"`
}

type HomeroomSubjectTeacherDTO struct {
	ID                 string                     `json:"id"`
	SubjectID          string                     `json:"subjectId"`
	SubjectCode        string                     `json:"subjectCode"`
	SubjectName        string                     `json:"subjectName"`
	TeacherName        string                     `json:"teacherName"`
	NIP                string                     `json:"nip"`
	Email              string                     `json:"email"`
	Phone              string                     `json:"phone"`
	HoursPerWeek       int                        `json:"hoursPerWeek"`
	TotalAssignments   int                        `json:"totalAssignments"`
	AverageGrade       float64                    `json:"averageGrade"`
	UTSAverage         float64                    `json:"utsAverage"`
	UASAverage         float64                    `json:"uasAverage"`
	CompletionRate     float64                    `json:"completionRate"`
	Avatar             string                     `json:"avatar"`
	Assignments        []HomeroomAssignmentDTO    `json:"assignments"`
	StudentRosterMapel []HomeroomRosterStudentDTO `json:"studentRosterMapel"`
}

type HomeroomStudentDTO struct {
	ID             string             `json:"id"`
	NISN           string             `json:"nisn"`
	Name           string             `json:"name"`
	Gender         string             `json:"gender"`
	Avatar         string             `json:"avatar"`
	Rank           int                `json:"rank"`
	OverallAverage float64            `json:"overallAverage"`
	Status         string             `json:"status"`
	MissingCount   int                `json:"missingCount"`
	LateCount      int                `json:"lateCount"`
	Grades         map[string]float64 `json:"grades"`
	RecentNote     string             `json:"recentNote"`
}

type HomeroomFeedbackDTO struct {
	ID            string `json:"id"`
	StudentID     string `json:"studentId"`
	StudentName   string `json:"studentName"`
	Date          string `json:"date"`
	Category      string `json:"category"`
	Priority      string `json:"priority"`
	HomeroomNotes string `json:"homeroomNotes"`
	ActionPlan    string `json:"actionPlan"`
	Status        string `json:"status"`
}

type HomeroomDashboardResponse struct {
	HasHomeroom     bool                        `json:"hasHomeroom"`
	RombelInfo      *HomeroomRombelInfoDTO      `json:"rombelInfo,omitempty"`
	History         []HomeroomHistoryDTO        `json:"history"`
	SubjectTeachers []HomeroomSubjectTeacherDTO `json:"subjectTeachers"`
	Students        []HomeroomStudentDTO        `json:"students"`
	FeedbackLogs    []HomeroomFeedbackDTO       `json:"feedbackLogs"`
}

type CreateHomeroomFeedbackRequest struct {
	StudentID     string `json:"studentId" binding:"required"`
	Category      string `json:"category"`
	HomeroomNotes string `json:"homeroomNotes" binding:"required"`
}

type NotificationPreferencesDTO struct {
	EmailAssignments bool `json:"emailAssignments"`
	EmailMessages    bool `json:"emailMessages"`
	PushReminders    bool `json:"pushReminders"`
	WeeklyDigest     bool `json:"weeklyDigest"`
}
