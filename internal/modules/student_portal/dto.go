package student_portal

import "time"

const (
	StatusUpcoming = "Mendatang"
	StatusRunning  = "Sedang Berlangsung"
	StatusFinished = "Selesai"
)

// ==================== FITUR 1: PROFIL & PASSWORD ====================

type StudentProfileDTO struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	Photo           *string `json:"photo"`
	NIS             string  `json:"nis"`
	FullName        string  `json:"full_name"`
	Gender          string  `json:"gender"`
	BirthPlace      string  `json:"birth_place"`
	BirthDate       string  `json:"birth_date"`
	Phone           string  `json:"phone"`
	AddressRegion   string  `json:"address_region"`
	AddressDetail   string  `json:"address_detail"`
	Status          string  `json:"status"`
	Email           string  `json:"email"`
	Username        string  `json:"username"`
	ClassLevel      string  `json:"class_level"`
	ClassName       string  `json:"class_name"`
	MajorName       string  `json:"major_name"`
	AcademicYear    string  `json:"academic_year"`
	Semester        string  `json:"semester"`
	HomeroomTeacher string  `json:"homeroom_teacher"`
}

type UpdateStudentProfileRequest struct {
	Photo         *string `json:"photo"`
	Phone         string  `json:"phone"`
	BirthPlace    string  `json:"birth_place"`
	BirthDate     string  `json:"birth_date"`
	AddressRegion string  `json:"address_region"`
	AddressDetail string  `json:"address_detail"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// ==================== FITUR 2: BERANDA / DASHBOARD ====================

type DashboardStatsDTO struct {
	TotalSubjects  int `json:"totalSubjects"`
	PendingTasks   int `json:"pendingTasks"`
	AttendanceRate int `json:"attendanceRate"`
}

type DashboardTaskDTO struct {
	ID             string     `json:"id"`
	ClassID        string     `json:"classId,omitempty"`
	SubjectID      string     `json:"subjectId,omitempty"`
	Title          string     `json:"title"`
	Subject        string     `json:"subject"`
	TypeLabel      string     `json:"typeLabel"`
	SubmissionType string     `json:"submissionType,omitempty"`
	QuestionsCount int        `json:"questionsCount,omitempty"`
	DeadlineText   string     `json:"deadlineText"`
	DeadlineAt     *time.Time `json:"deadlineAt,omitempty"`
	IsUrgent       bool       `json:"isUrgent"`
}

type DashboardAnnouncementDTO struct {
	ID             string `json:"id"`
	ClassID        string `json:"classId,omitempty"`
	SubjectID      string `json:"subjectId,omitempty"`
	SubjectClassID string `json:"subjectClassId,omitempty"`
	TeacherName    string `json:"teacherName"`
	SubjectName    string `json:"subjectName"`
	DateLabel      string `json:"dateLabel"`
	Content        string `json:"content"`
}

type StudentDashboardResponse struct {
	StudentName         string                     `json:"studentName"`
	ClassName           string                     `json:"className"`
	AcademicYear        string                     `json:"academicYear,omitempty"`
	Semester            string                     `json:"semester,omitempty"`
	ServerTime          string                     `json:"serverTime"`
	Stats               DashboardStatsDTO          `json:"stats"`
	TodaySchedule       []ScheduleSlotDTO          `json:"todaySchedule"`
	UpcomingTasks       []DashboardTaskDTO         `json:"upcomingTasks"`
	RecentAnnouncements []DashboardAnnouncementDTO `json:"recentAnnouncements"`
}

// ==================== FITUR 3: JADWAL PELAJARAN ====================

type ScheduleSlotDTO struct {
	ID          string `json:"id"`
	Day         string `json:"day"`
	Period      int    `json:"period"`
	TimeRange   string `json:"timeRange"`
	Subject     string `json:"subject"`
	TeacherName string `json:"teacherName"`
	Room        string `json:"room"`
	IsOngoing   bool   `json:"isOngoing"`
	Status      string `json:"status"`
}

type StudentScheduleResponse struct {
	ClassName      string                        `json:"className"`
	AcademicYear   string                        `json:"academicYear"`
	Semester       string                        `json:"semester,omitempty"`
	TodayDay       string                        `json:"todayDay,omitempty"`
	ServerTime     string                        `json:"serverTime"`
	TodaySchedule  []ScheduleSlotDTO             `json:"todaySchedule"`
	WeeklySchedule map[string][]ScheduleSlotDTO  `json:"weeklySchedule"`
}

// ==================== FITUR 4: KELAS & MAPEL ====================

type StudentSubjectClassDTO struct {
	ID               string  `json:"id"`
	ClassID          string  `json:"classId"`
	SubjectID        string  `json:"subjectId"`
	Code             string  `json:"code"`
	SubjectName      string  `json:"subjectName"`
	TeacherID        string  `json:"teacherId,omitempty"`
	TeacherName      string  `json:"teacherName"`
	TeacherPhoto     *string `json:"teacherPhoto"`
	TeacherEmail     string  `json:"teacherEmail,omitempty"`
	TeacherPhone     string  `json:"teacherPhone,omitempty"`
	TeacherNIP       string  `json:"teacherNip,omitempty"`
	ClassName        string  `json:"className"`
	Room             string  `json:"room"`
	ScheduleDay      string  `json:"scheduleDay"`
	ScheduleTime     string  `json:"scheduleTime"`
	SchedulePeriod   int     `json:"-"`
	ActiveTasksCount int     `json:"activeTasksCount"`
	UnreadMaterials  int     `json:"unreadMaterials"`
	HomeroomTeacher  string  `json:"homeroomTeacher,omitempty"`
}

type StudentClassesResponse struct {
	ClassName string                   `json:"className"`
	MajorName string                   `json:"majorName"`
	Items     []StudentSubjectClassDTO `json:"items"`
}

type ClassTeacherMemberDTO struct {
	ID        string  `json:"id"`
	FullName  string  `json:"fullName"`
	NIP       string  `json:"nip"`
	Email     string  `json:"email"`
	Phone     string  `json:"phone,omitempty"`
	Photo     *string `json:"photo"`
	RoleLabel string  `json:"roleLabel"`
	Subject   string  `json:"subject,omitempty"`
}

type ClassStudentMemberDTO struct {
	ID       string  `json:"id"`
	FullName string  `json:"fullName"`
	NIS      string  `json:"nis"`
	Gender   string  `json:"gender"`
	Photo    *string `json:"photo"`
	IsMe     bool    `json:"isMe"`
}

type ClassMembersResponse struct {
	ClassID     string                  `json:"classId"`
	ClassName   string                  `json:"className"`
	SubjectName string                  `json:"subjectName"`
	Teachers    []ClassTeacherMemberDTO `json:"teachers"`
	Students    []ClassStudentMemberDTO `json:"students"`
}

// ==================== FITUR 5: NILAI & RAPOR ====================

type GradeAssessmentDTO struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`
	Date        string   `json:"date"`
	Score       float64  `json:"score"`
	MaxScore    int      `json:"maxScore"`
	TeacherNote string   `json:"teacherNote,omitempty"`
}

type SubjectGradeSummaryDTO struct {
	SubjectID    string               `json:"subjectId"`
	SubjectCode  string               `json:"subjectCode"`
	SubjectName  string               `json:"subjectName"`
	TeacherName  string               `json:"teacherName"`
	KKM          int                  `json:"kkm"`
	TugasAvg     float64              `json:"tugasAvg"`
	KuisAvg      float64              `json:"kuisAvg"`
	UTSScore     *float64             `json:"utsScore,omitempty"`
	UASScore     *float64             `json:"uasScore,omitempty"`
	AverageScore float64              `json:"averageScore"`
	Predicate    string               `json:"predicate"`
	IsAboveKKM   bool                 `json:"isAboveKkm"`
	Assessments  []GradeAssessmentDTO `json:"assessments"`
}

type StudentGradesResponse struct {
	AcademicYear   string                   `json:"academicYear"`
	Semester       string                   `json:"semester"`
	KKM            int                      `json:"kkm"`
	OverallAverage float64                  `json:"overallAverage"`
	Predicate      string                   `json:"predicate"`
	PassedCount    int                      `json:"passedCount"`
	TugasOverall   float64                  `json:"tugasOverall"`
	UTSOverall     float64                  `json:"utsOverall"`
	Subjects       []SubjectGradeSummaryDTO `json:"subjects"`
}

type ReportCardAttendanceDTO struct {
	Hadir int `json:"hadir"`
	Izin  int `json:"izin"`
	Sakit int `json:"sakit"`
	Alpha int `json:"alpha"`
}

type ReportCardSubjectDTO struct {
	SubjectCode string  `json:"subjectCode"`
	SubjectName string  `json:"subjectName"`
	KKM         int     `json:"kkm"`
	FinalScore  float64 `json:"finalScore"`
	Predicate   string  `json:"predicate"`
	IsPassing   bool    `json:"isPassing"`
	Description string  `json:"description,omitempty"`
}

type StudentReportCardResponse struct {
	StudentName     string                    `json:"studentName"`
	NIS             string                    `json:"nis"`
	ClassName       string                    `json:"className"`
	MajorName       string                    `json:"majorName"`
	AcademicYear    string                    `json:"academicYear"`
	Semester        string                    `json:"semester"`
	HomeroomTeacher string                    `json:"homeroomTeacher"`
	HomeroomNote    string                    `json:"homeroomNote"`
	OverallAverage  float64                   `json:"overallAverage"`
	OverallGrade    string                    `json:"overallGrade"`
	Attendance      ReportCardAttendanceDTO   `json:"attendance"`
	Subjects        []ReportCardSubjectDTO    `json:"subjects"`
}
