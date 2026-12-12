package teacher_portal

type TeacherClass struct {
	ID                    string
	TeacherSubjectClassID string
	SubjectID             string
	Name                  string
	Major                 string
	Enrolled              int
	Capacity              int
	Subject               string
	Room                  string
	LogoFileID            string
	LogoPath              string
	ScheduleDay           string
	SchedulePeriod        int
}

type TeacherSchedule struct {
	ID        string
	Day       string
	Period    int
	ClassID   string
	ClassName string
	Room      string
	Subject   string
	Major     string
}

type ScheduleConfig struct {
	PeriodsPerDay  int
	PeriodDuration int
	StartTime      string // format "HH:MM"
}
