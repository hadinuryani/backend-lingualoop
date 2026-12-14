package attendance

type ScanQRRequest struct {
	QRToken   string   `json:"qrToken" binding:"required"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type ScanQRResponse struct {
	SessionID      string   `json:"sessionId"`
	ClassID        string   `json:"classId"`
	SubjectID      string   `json:"subjectId"`
	SubjectClassID string   `json:"subjectClassId,omitempty"`
	SubjectName    string   `json:"subjectName"`
	TeacherName    string   `json:"teacherName,omitempty"`
	Room           string   `json:"room,omitempty"`
	ScheduleDay    string   `json:"scheduleDay,omitempty"`
	ScheduleTime   string   `json:"scheduleTime,omitempty"`
	MeetingNumber  int      `json:"meetingNumber"`
	MeetingTitle   string   `json:"meetingTitle"`
	Status         string   `json:"status"`
	DistanceMeters *float64 `json:"distanceMeters,omitempty"`
	ScannedAt      string   `json:"scannedAt"`
}

type StudentAttendanceSummaryDTO struct {
	PresentRate    int `json:"presentRate"`
	HadirCount     int `json:"hadirCount"`
	IzinSakitCount int `json:"izinSakitCount"`
	AlphaCount     int `json:"alphaCount"`
	TotalMeetings  int `json:"totalMeetings"`
}

type StudentMeetingRecordDTO struct {
	SessionID     string `json:"sessionId"`
	ClassID       string `json:"classId"`
	SubjectID     string `json:"subjectId"`
	SubjectName   string `json:"subjectName"`
	MeetingNumber int    `json:"meetingNumber"`
	MeetingTitle  string `json:"meetingTitle"`
	DateText      string `json:"dateText"`
	TimeText      string `json:"timeText"`
	Status        string `json:"status"`
	Note          string `json:"note,omitempty"`
	ScannedAt     string `json:"scannedAt,omitempty"`
	IsActive      bool   `json:"isActive"`
}

type LeaveRequestDTO struct {
	ID             string `json:"id"`
	StudentID      string `json:"studentId"`
	StudentName    string `json:"studentName,omitempty"`
	LeaveType      string `json:"leaveType"`
	LeaveTypeLabel string `json:"leaveTypeLabel"`
	DateRangeText  string `json:"dateRangeText"`
	StartDate      string `json:"startDate"`
	EndDate        string `json:"endDate"`
	Reason         string `json:"reason"`
	AttachmentURL  string `json:"attachmentUrl,omitempty"`
	AttachmentName string `json:"attachmentName,omitempty"`
	ApprovalStatus string `json:"approvalStatus"`
}

type StudentAttendanceOverviewResponse struct {
	Summary       StudentAttendanceSummaryDTO `json:"summary"`
	Records       []StudentMeetingRecordDTO   `json:"records"`
	LeaveRequests []LeaveRequestDTO           `json:"leaveRequests"`
}

type ClassAttendanceOverviewResponse struct {
	ClassID     string                      `json:"classId"`
	SubjectName string                      `json:"subjectName"`
	Summary     StudentAttendanceSummaryDTO `json:"summary"`
	Meetings    []StudentMeetingRecordDTO   `json:"meetings"`
}

type CreateLeaveRequest struct {
	LeaveType      string `json:"leaveType" binding:"required"`
	StartDate      string `json:"startDate" binding:"required"`
	EndDate        string `json:"endDate" binding:"required"`
	Reason         string `json:"reason" binding:"required"`
	AttachmentURL  string `json:"attachmentUrl"`
	AttachmentName string `json:"attachmentName"`
}

type CreateSessionRequest struct {
	SubjectID     string   `json:"subjectId"`
	MeetingNumber int      `json:"meetingNumber"`
	Title         string   `json:"title" binding:"required"`
	SessionDate   string   `json:"sessionDate" binding:"required"`
	StartTime     string   `json:"startTime"`
	EndTime       string   `json:"endTime"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	RadiusMeters  int      `json:"radiusMeters"`
}

type ToggleSessionRequest struct {
	IsActive *bool `json:"isActive"`
}

type UpdateRecordItemInput struct {
	StudentID string `json:"studentId" binding:"required"`
	Status    string `json:"status" binding:"required"`
	Note      string `json:"note"`
}

type UpdateSessionRecordsRequest struct {
	Records []UpdateRecordItemInput `json:"records" binding:"required"`
}

type ReviewLeaveRequest struct {
	Status string `json:"status" binding:"required"`
}

type SessionStudentRecordDTO struct {
	StudentID      string   `json:"studentId"`
	StudentName    string   `json:"studentName"`
	NIS            string   `json:"nis"`
	Status         string   `json:"status"`
	Source         string   `json:"source"`
	DistanceMeters *float64 `json:"distanceMeters,omitempty"`
	ScannedAt      string   `json:"scannedAt,omitempty"`
	Note           string   `json:"note,omitempty"`
}

type SessionDetailDTO struct {
	ID            string                    `json:"id"`
	ClassID       string                    `json:"classId"`
	SubjectID     string                    `json:"subjectId"`
	SubjectName   string                    `json:"subjectName"`
	MeetingNumber int                       `json:"meetingNumber"`
	Title         string                    `json:"title"`
	SessionDate   string                    `json:"sessionDate"`
	StartTime     string                    `json:"startTime"`
	EndTime       string                    `json:"endTime"`
	QRToken       string                    `json:"qrToken"`
	IsActive      bool                      `json:"isActive"`
	RadiusMeters  int                       `json:"radiusMeters"`
	Records       []SessionStudentRecordDTO `json:"records"`
}

type MatrixStudentRowDTO struct {
	StudentID   string            `json:"studentId"`
	StudentName string            `json:"studentName"`
	NIS         string            `json:"nis"`
	Statuses    map[int]string    `json:"statuses"`
	Hadir       int               `json:"hadir"`
	Izin        int               `json:"izin"`
	Sakit       int               `json:"sakit"`
	Alpha       int               `json:"alpha"`
	PresentRate int               `json:"presentRate"`
}

type ClassAttendanceMatrixResponse struct {
	ClassID  string               `json:"classId"`
	Meetings []SessionDetailDTO   `json:"meetings"`
	Students []MatrixStudentRowDTO `json:"students"`
}
