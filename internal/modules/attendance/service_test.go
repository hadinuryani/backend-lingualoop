package attendance

import (
	"context"
	"errors"
	"testing"
)

type mockRepo struct {
	studentID   string
	classID     string
	session     *AttendanceSession
	sessionErr  error
	enrolled    bool
	upsertErr   error
	records     []StudentMeetingRecordDTO
	leaves      []LeaveRequest
	leaveOut    *LeaveRequest
	teacherID   string
	sessionsOut []SessionDetailDTO
	studentsOut []SessionStudentRecordDTO
}

func (m *mockRepo) GetStudentContextByUserID(ctx context.Context, userID string) (string, string, error) {
	return m.studentID, m.classID, nil
}
func (m *mockRepo) GetTeacherIDByUserID(ctx context.Context, userID string) (string, error) {
	return m.teacherID, nil
}
func (m *mockRepo) FindSessionByQRToken(ctx context.Context, token string) (*AttendanceSession, error) {
	return m.session, m.sessionErr
}
func (m *mockRepo) FindSessionByID(ctx context.Context, sessionID string) (*AttendanceSession, error) {
	return m.session, m.sessionErr
}
func (m *mockRepo) IsStudentEnrolledInClass(ctx context.Context, studentID, classID string) (bool, error) {
	return m.enrolled, nil
}
func (m *mockRepo) UpsertAttendanceRecord(ctx context.Context, rec AttendanceRecord) error {
	return m.upsertErr
}
func (m *mockRepo) GetStudentMeetingRecords(ctx context.Context, studentID, classID, subjectID string) ([]StudentMeetingRecordDTO, error) {
	return m.records, nil
}
func (m *mockRepo) GetStudentLeaveRequests(ctx context.Context, studentID string) ([]LeaveRequest, error) {
	return m.leaves, nil
}
func (m *mockRepo) CreateLeaveRequest(ctx context.Context, req LeaveRequest) (*LeaveRequest, error) {
	req.ID = "leave-1"
	return &req, nil
}
func (m *mockRepo) CheckTeacherClassAccess(ctx context.Context, teacherID, classID, subjectID string) (string, string, error) {
	return "sub-1", "ay-1", nil
}
func (m *mockRepo) GetNextMeetingNumber(ctx context.Context, classID, subjectID, academicYearID string) (int, error) {
	return 5, nil
}
func (m *mockRepo) CreateSession(ctx context.Context, s AttendanceSession) (*AttendanceSession, error) {
	return &s, nil
}
func (m *mockRepo) GetClassSessions(ctx context.Context, classID, subjectID string) ([]SessionDetailDTO, error) {
	return m.sessionsOut, nil
}
func (m *mockRepo) UpdateSessionActive(ctx context.Context, sessionID string, isActive bool) (bool, error) {
	return isActive, nil
}
func (m *mockRepo) BatchUpdateSessionRecords(ctx context.Context, sessionID string, items []UpdateRecordItemInput) error {
	return nil
}
func (m *mockRepo) GetClassEnrolledStudents(ctx context.Context, classID string) ([]SessionStudentRecordDTO, error) {
	return m.studentsOut, nil
}
func (m *mockRepo) GetClassLeaveRequests(ctx context.Context, classID string) ([]LeaveRequest, error) {
	return m.leaves, nil
}
func (m *mockRepo) FindLeaveRequestByID(ctx context.Context, leaveID string) (*LeaveRequest, error) {
	if m.leaveOut != nil {
		return m.leaveOut, nil
	}
	return &LeaveRequest{ID: leaveID, ClassID: m.classID}, nil
}
func (m *mockRepo) ReviewLeaveRequest(ctx context.Context, leaveID, teacherID, status string) (*LeaveRequest, error) {
	if m.leaveOut != nil {
		return m.leaveOut, nil
	}
	return &LeaveRequest{ID: leaveID, ApprovalStatus: status, LeaveType: "I"}, nil
}

func ptrF(v float64) *float64 { return &v }

func TestScanQR_WithinRadiusSuccess(t *testing.T) {
	svc := NewService(&mockRepo{
		studentID: "std-1",
		classID:   "cls-1",
		enrolled:  true,
		session: &AttendanceSession{
			ID:           "sess-1",
			ClassID:      "cls-1",
			SubjectID:    "sub-1",
			SubjectName:  "Biologi",
			MeetingNumber: 4,
			Title:        "Transpor Membran",
			IsActive:     true,
			Latitude:     ptrF(-6.917500),
			Longitude:    ptrF(107.619100),
			RadiusMeters: 10,
		},
	})

	res, err := svc.ScanQR(context.Background(), "usr-1", ScanQRRequest{
		QRToken:   "LLP-1234",
		Latitude:  ptrF(-6.917520),
		Longitude: ptrF(107.619120),
	})
	if err != nil {
		t.Fatalf("expected scan success, got err: %v", err)
	}
	if res.ClassID != "cls-1" || res.Status != "H" {
		t.Fatalf("unexpected scan response: %+v", res)
	}
}

func TestScanQR_OutsideRadiusRejected(t *testing.T) {
	svc := NewService(&mockRepo{
		studentID: "std-1",
		classID:   "cls-1",
		enrolled:  true,
		session: &AttendanceSession{
			ID:           "sess-1",
			ClassID:      "cls-1",
			IsActive:     true,
			Latitude:     ptrF(-6.917500),
			Longitude:    ptrF(107.619100),
			RadiusMeters: 10,
		},
	})

	_, err := svc.ScanQR(context.Background(), "usr-1", ScanQRRequest{
		QRToken:   "LLP-1234",
		Latitude:  ptrF(-6.919500),
		Longitude: ptrF(107.619100),
	})
	if !errors.Is(err, ErrOutOfLocationRange) {
		t.Fatalf("expected ErrOutOfLocationRange, got %v", err)
	}
}

func TestScanQR_InactiveSessionRejected(t *testing.T) {
	svc := NewService(&mockRepo{
		studentID: "std-1",
		classID:   "cls-1",
		enrolled:  true,
		session:   &AttendanceSession{ID: "sess-1", ClassID: "cls-1", IsActive: false},
	})

	_, err := svc.ScanQR(context.Background(), "usr-1", ScanQRRequest{QRToken: "LLP-1234"})
	if !errors.Is(err, ErrSessionClosed) {
		t.Fatalf("expected ErrSessionClosed, got %v", err)
	}
}
