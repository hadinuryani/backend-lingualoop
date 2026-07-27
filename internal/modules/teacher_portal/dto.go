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
	ID       string `json:"id"`
	Name     string `json:"name"`
	Major    string `json:"major"`
	Enrolled int    `json:"enrolled"`
	Capacity int    `json:"capacity"`
	Subject  string `json:"subject"`
	Room     string `json:"room"`
}

type ArchivedClassDTO struct {
	ID              string  `json:"id"`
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
	Status        string  `json:"status"`
	Email         string  `json:"email"`
	Username      string  `json:"username"`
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
