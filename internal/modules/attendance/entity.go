package attendance

import "time"

type AttendanceSession struct {
	ID             string
	ClassID        string
	SubjectID      string
	SubjectClassID string
	SubjectName    string
	TeacherID      string
	TeacherName    string
	Room           string
	AcademicYearID string
	MeetingNumber  int
	Title          string
	SessionDate    string
	StartTime      string
	EndTime        string
	QRToken        string
	IsActive       bool
	Latitude       *float64
	Longitude      *float64
	RadiusMeters   int
	CreatedAt      time.Time
}

type AttendanceRecord struct {
	ID             string
	SessionID      string
	StudentID      string
	StudentName    string
	StudentNIS     string
	Status         string
	Source         string
	DistanceMeters *float64
	ScannedAt      *time.Time
	Note           string
}

type LeaveRequest struct {
	ID             string
	StudentID      string
	StudentName    string
	ClassID        string
	LeaveType      string
	StartDate      string
	EndDate        string
	Reason         string
	AttachmentURL  string
	AttachmentName string
	ApprovalStatus string
	ReviewedBy     string
	ReviewedAt     *time.Time
	CreatedAt      time.Time
}
