package attendance

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"
)

const defaultRadiusMeters = 10

type Service interface {
	ScanQR(ctx context.Context, userID string, req ScanQRRequest) (*ScanQRResponse, error)
	GetMyAttendance(ctx context.Context, userID string) (*StudentAttendanceOverviewResponse, error)
	GetMyClassAttendance(ctx context.Context, userID, classID, subjectID string) (*ClassAttendanceOverviewResponse, error)
	CreateLeaveRequest(ctx context.Context, userID string, req CreateLeaveRequest) (*LeaveRequestDTO, error)

	GetClassSessions(ctx context.Context, userID, classID, subjectID string) ([]SessionDetailDTO, error)
	CreateSession(ctx context.Context, userID, classID string, req CreateSessionRequest) (*SessionDetailDTO, error)
	ToggleSession(ctx context.Context, userID, sessionID string, req ToggleSessionRequest) (bool, error)
	UpdateSessionRecords(ctx context.Context, userID, sessionID string, req UpdateSessionRecordsRequest) error
	GetClassMatrix(ctx context.Context, userID, classID, subjectID string) (*ClassAttendanceMatrixResponse, error)
	GetClassLeaveRequests(ctx context.Context, userID, classID string) ([]LeaveRequestDTO, error)
	ReviewLeaveRequest(ctx context.Context, userID, leaveID string, req ReviewLeaveRequest) (*LeaveRequestDTO, error)
}

type service struct {
	repo Repository
	loc  *time.Location
}

func NewService(repo Repository) Service {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*60*60)
	}
	return &service{repo: repo, loc: loc}
}

func (s *service) ScanQR(ctx context.Context, userID string, req ScanQRRequest) (*ScanQRResponse, error) {
	studentID, _, err := s.repo.GetStudentContextByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	token := strings.TrimSpace(req.QRToken)
	session, err := s.repo.FindSessionByQRToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if !session.IsActive {
		return nil, ErrSessionClosed
	}

	enrolled, err := s.repo.IsStudentEnrolledInClass(ctx, studentID, session.ClassID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, ErrStudentNotEnrolled
	}

	var distancePtr *float64
	if session.Latitude != nil && session.Longitude != nil {
		if req.Latitude == nil || req.Longitude == nil {
			return nil, ErrLocationRequired
		}
		radius := session.RadiusMeters
		if radius <= 0 {
			radius = defaultRadiusMeters
		}
		dist := haversineMeters(*session.Latitude, *session.Longitude, *req.Latitude, *req.Longitude)
		rounded := math.Round(dist*10) / 10
		distancePtr = &rounded
		if dist > float64(radius) {
			return nil, ErrOutOfLocationRange
		}
	}

	now := time.Now().In(s.loc)
	err = s.repo.UpsertAttendanceRecord(ctx, AttendanceRecord{
		SessionID:      session.ID,
		StudentID:      studentID,
		Status:         "H",
		Source:         "QR",
		DistanceMeters: distancePtr,
		ScannedAt:      &now,
	})
	if err != nil {
		return nil, err
	}

	scheduleTime := strings.TrimSpace(session.StartTime)
	if session.EndTime != "" {
		scheduleTime = strings.TrimSpace(session.StartTime + " - " + session.EndTime)
	}
	return &ScanQRResponse{
		SessionID:      session.ID,
		ClassID:        session.ClassID,
		SubjectID:      session.SubjectID,
		SubjectClassID: session.SubjectClassID,
		SubjectName:    session.SubjectName,
		TeacherName:    session.TeacherName,
		Room:           session.Room,
		ScheduleDay:    session.SessionDate,
		ScheduleTime:   scheduleTime,
		MeetingNumber:  session.MeetingNumber,
		MeetingTitle:   session.Title,
		Status:         "H",
		DistanceMeters: distancePtr,
		ScannedAt:      now.Format("15:04"),
	}, nil
}

func (s *service) GetMyAttendance(ctx context.Context, userID string) (*StudentAttendanceOverviewResponse, error) {
	studentID, classID, err := s.repo.GetStudentContextByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var records []StudentMeetingRecordDTO
	if classID != "" {
		records, err = s.repo.GetStudentMeetingRecords(ctx, studentID, classID, "")
		if err != nil {
			return nil, err
		}
	}
	if records == nil {
		records = []StudentMeetingRecordDTO{}
	}

	leaves, err := s.repo.GetStudentLeaveRequests(ctx, studentID)
	if err != nil {
		return nil, err
	}

	leaveDTOs := make([]LeaveRequestDTO, 0, len(leaves))
	for _, lr := range leaves {
		leaveDTOs = append(leaveDTOs, mapLeaveDTO(lr))
	}

	return &StudentAttendanceOverviewResponse{
		Summary:       computeSummary(records),
		Records:       records,
		LeaveRequests: leaveDTOs,
	}, nil
}

func (s *service) GetMyClassAttendance(ctx context.Context, userID, classID, subjectID string) (*ClassAttendanceOverviewResponse, error) {
	studentID, _, err := s.repo.GetStudentContextByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	enrolled, err := s.repo.IsStudentEnrolledInClass(ctx, studentID, classID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, ErrStudentNotEnrolled
	}

	records, err := s.repo.GetStudentMeetingRecords(ctx, studentID, classID, subjectID)
	if err != nil {
		return nil, err
	}

	subjectName := ""
	if len(records) > 0 {
		subjectName = records[0].SubjectName
	}

	return &ClassAttendanceOverviewResponse{
		ClassID:     classID,
		SubjectName: subjectName,
		Summary:     computeSummary(records),
		Meetings:    records,
	}, nil
}

func (s *service) CreateLeaveRequest(ctx context.Context, userID string, req CreateLeaveRequest) (*LeaveRequestDTO, error) {
	studentID, classID, err := s.repo.GetStudentContextByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if classID == "" {
		return nil, ErrStudentNotEnrolled
	}

	leaveType := strings.ToUpper(strings.TrimSpace(req.LeaveType))
	if leaveType != "I" && leaveType != "S" {
		return nil, ErrInvalidLeaveType
	}

	startParsed, errStart := time.Parse("2006-01-02", strings.TrimSpace(req.StartDate))
	endParsed, errEnd := time.Parse("2006-01-02", strings.TrimSpace(req.EndDate))
	if errStart != nil || errEnd != nil || endParsed.Before(startParsed) {
		return nil, ErrInvalidDateRange
	}

	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, ErrLeaveReasonRequired
	}

	created, err := s.repo.CreateLeaveRequest(ctx, LeaveRequest{
		StudentID:      studentID,
		ClassID:        classID,
		LeaveType:      leaveType,
		StartDate:      startParsed.Format("2006-01-02"),
		EndDate:        endParsed.Format("2006-01-02"),
		Reason:         reason,
		AttachmentURL:  strings.TrimSpace(req.AttachmentURL),
		AttachmentName: strings.TrimSpace(req.AttachmentName),
	})
	if err != nil {
		return nil, err
	}

	dto := mapLeaveDTO(*created)
	return &dto, nil
}

func (s *service) GetClassSessions(ctx context.Context, userID, classID, subjectID string) ([]SessionDetailDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	resolvedSubjectID, _, err := s.repo.CheckTeacherClassAccess(ctx, teacherID, classID, subjectID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetClassSessions(ctx, classID, resolvedSubjectID)
}

func (s *service) CreateSession(ctx context.Context, userID, classID string, req CreateSessionRequest) (*SessionDetailDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	subjectID, academicYearID, err := s.repo.CheckTeacherClassAccess(ctx, teacherID, classID, req.SubjectID)
	if err != nil {
		return nil, err
	}

	meetingNum := req.MeetingNumber
	if meetingNum <= 0 {
		meetingNum, err = s.repo.GetNextMeetingNumber(ctx, classID, subjectID, academicYearID)
		if err != nil {
			return nil, err
		}
	}

	startTime := strings.TrimSpace(req.StartTime)
	if startTime == "" {
		startTime = "07:00"
	}
	endTime := strings.TrimSpace(req.EndTime)
	if endTime == "" {
		endTime = "08:30"
	}
	radius := req.RadiusMeters
	if radius <= 0 {
		radius = defaultRadiusMeters
	}

	created, err := s.repo.CreateSession(ctx, AttendanceSession{
		ClassID:        classID,
		SubjectID:      subjectID,
		TeacherID:      teacherID,
		AcademicYearID: academicYearID,
		MeetingNumber:  meetingNum,
		Title:          strings.TrimSpace(req.Title),
		SessionDate:    strings.TrimSpace(req.SessionDate),
		StartTime:      startTime,
		EndTime:        endTime,
		QRToken:        generateQRToken(),
		IsActive:       true,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		RadiusMeters:   radius,
	})
	if err != nil {
		return nil, err
	}

	enrolled, err := s.repo.GetClassEnrolledStudents(ctx, classID)
	if err != nil {
		return nil, err
	}
	for i := range enrolled {
		enrolled[i].Status = "A"
		enrolled[i].Source = "MANUAL"
	}

	return &SessionDetailDTO{
		ID:            created.ID,
		ClassID:       created.ClassID,
		SubjectID:     created.SubjectID,
		SubjectName:   created.SubjectName,
		MeetingNumber: created.MeetingNumber,
		Title:         created.Title,
		SessionDate:   created.SessionDate,
		StartTime:     created.StartTime,
		EndTime:       created.EndTime,
		QRToken:       created.QRToken,
		IsActive:      created.IsActive,
		RadiusMeters:  created.RadiusMeters,
		Records:       enrolled,
	}, nil
}

func (s *service) ToggleSession(ctx context.Context, userID, sessionID string, req ToggleSessionRequest) (bool, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	session, err := s.repo.FindSessionByID(ctx, sessionID)
	if err != nil {
		return false, err
	}
	if _, _, err := s.repo.CheckTeacherClassAccess(ctx, teacherID, session.ClassID, session.SubjectID); err != nil {
		return false, err
	}

	nextState := !session.IsActive
	if req.IsActive != nil {
		nextState = *req.IsActive
	}
	return s.repo.UpdateSessionActive(ctx, sessionID, nextState)
}

func (s *service) UpdateSessionRecords(ctx context.Context, userID, sessionID string, req UpdateSessionRecordsRequest) error {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return err
	}

	session, err := s.repo.FindSessionByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if _, _, err := s.repo.CheckTeacherClassAccess(ctx, teacherID, session.ClassID, session.SubjectID); err != nil {
		return err
	}

	enrolled, err := s.repo.GetClassEnrolledStudents(ctx, session.ClassID)
	if err != nil {
		return err
	}
	enrolledSet := make(map[string]struct{}, len(enrolled))
	for _, st := range enrolled {
		enrolledSet[st.StudentID] = struct{}{}
	}

	normalized := make([]UpdateRecordItemInput, 0, len(req.Records))
	for _, item := range req.Records {
		if _, ok := enrolledSet[item.StudentID]; !ok {
			return ErrStudentNotEnrolled
		}
		code := strings.ToUpper(strings.TrimSpace(item.Status))
		if code != "H" && code != "I" && code != "S" && code != "A" {
			return ErrInvalidAttendanceCode
		}
		normalized = append(normalized, UpdateRecordItemInput{
			StudentID: item.StudentID,
			Status:    code,
			Note:      strings.TrimSpace(item.Note),
		})
	}

	return s.repo.BatchUpdateSessionRecords(ctx, sessionID, normalized)
}

func (s *service) GetClassMatrix(ctx context.Context, userID, classID, subjectID string) (*ClassAttendanceMatrixResponse, error) {
	sessions, err := s.GetClassSessions(ctx, userID, classID, subjectID)
	if err != nil {
		return nil, err
	}

	var enrolled []SessionStudentRecordDTO
	if len(sessions) > 0 && len(sessions[0].Records) > 0 {
		enrolled = sessions[0].Records
	} else {
		enrolled, err = s.repo.GetClassEnrolledStudents(ctx, classID)
		if err != nil {
			return nil, err
		}
	}

	rows := make([]MatrixStudentRowDTO, 0, len(enrolled))
	for _, std := range enrolled {
		row := MatrixStudentRowDTO{
			StudentID:   std.StudentID,
			StudentName: std.StudentName,
			NIS:         std.NIS,
			Statuses:    make(map[int]string),
		}
		for _, sess := range sessions {
			status := "A"
			for _, rec := range sess.Records {
				if rec.StudentID == std.StudentID {
					status = rec.Status
					break
				}
			}
			row.Statuses[sess.MeetingNumber] = status
			switch status {
			case "H":
				row.Hadir++
			case "I":
				row.Izin++
			case "S":
				row.Sakit++
			default:
				row.Alpha++
			}
		}
		if len(sessions) > 0 {
			row.PresentRate = int(math.Round(float64(row.Hadir) / float64(len(sessions)) * 100))
		}
		rows = append(rows, row)
	}

	return &ClassAttendanceMatrixResponse{
		ClassID:  classID,
		Meetings: sessions,
		Students: rows,
	}, nil
}

func (s *service) GetClassLeaveRequests(ctx context.Context, userID, classID string) ([]LeaveRequestDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if _, _, err := s.repo.CheckTeacherClassAccess(ctx, teacherID, classID, ""); err != nil {
		return nil, err
	}

	leaves, err := s.repo.GetClassLeaveRequests(ctx, classID)
	if err != nil {
		return nil, err
	}
	list := make([]LeaveRequestDTO, 0, len(leaves))
	for _, lr := range leaves {
		list = append(list, mapLeaveDTO(lr))
	}
	return list, nil
}

func (s *service) ReviewLeaveRequest(ctx context.Context, userID, leaveID string, req ReviewLeaveRequest) (*LeaveRequestDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status != "APPROVED" && status != "REJECTED" {
		return nil, ErrInvalidReviewStatus
	}

	leave, err := s.repo.FindLeaveRequestByID(ctx, leaveID)
	if err != nil {
		return nil, err
	}
	if _, _, err := s.repo.CheckTeacherClassAccess(ctx, teacherID, leave.ClassID, ""); err != nil {
		return nil, err
	}

	updated, err := s.repo.ReviewLeaveRequest(ctx, leaveID, teacherID, status)
	if err != nil {
		return nil, err
	}
	dto := mapLeaveDTO(*updated)
	return &dto, nil
}

func computeSummary(records []StudentMeetingRecordDTO) StudentAttendanceSummaryDTO {
	var hadir, izinSakit, alpha, counted int
	for _, r := range records {
		switch r.Status {
		case "H":
			hadir++
			counted++
		case "I", "S":
			izinSakit++
			counted++
		case "PENDING":
			// Sesi absensi masih terbuka & siswa belum absen; jangan dihitung Alpha dulu
		default:
			alpha++
			counted++
		}
	}
	rate := 0
	if counted > 0 {
		rate = int(math.Round(float64(hadir) / float64(counted) * 100))
	}
	return StudentAttendanceSummaryDTO{
		PresentRate:    rate,
		HadirCount:     hadir,
		IzinSakitCount: izinSakit,
		AlphaCount:     alpha,
		TotalMeetings:  len(records),
	}
}

func mapLeaveDTO(lr LeaveRequest) LeaveRequestDTO {
	label := "Izin"
	if lr.LeaveType == "S" {
		label = "Sakit"
	}
	dateText := lr.StartDate
	if lr.EndDate != "" && lr.EndDate != lr.StartDate {
		dateText = fmt.Sprintf("%s - %s", lr.StartDate, lr.EndDate)
	}
	approvalLabel := "Menunggu"
	switch lr.ApprovalStatus {
	case "APPROVED":
		approvalLabel = "Disetujui"
	case "REJECTED":
		approvalLabel = "Ditolak"
	}
	return LeaveRequestDTO{
		ID:             lr.ID,
		StudentID:      lr.StudentID,
		StudentName:    lr.StudentName,
		LeaveType:      lr.LeaveType,
		LeaveTypeLabel: label,
		DateRangeText:  dateText,
		StartDate:      lr.StartDate,
		EndDate:        lr.EndDate,
		Reason:         lr.Reason,
		AttachmentURL:  lr.AttachmentURL,
		AttachmentName: lr.AttachmentName,
		ApprovalStatus: approvalLabel,
	}
}

func haversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}

func generateQRToken() string {
	b := make([]byte, 5)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("LLP-%d", time.Now().UnixNano())
	}
	return "LLP-" + strings.ToUpper(hex.EncodeToString(b))
}
