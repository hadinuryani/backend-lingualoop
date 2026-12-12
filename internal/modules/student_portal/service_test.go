package student_portal

import (
	"context"
	"errors"
	"testing"

	"backend-lingualoop/pkg/security"
)

type mockStudentPortalRepo struct {
	studentID    string
	classCtx     *StudentClassContext
	cfg          *ScheduleConfig
	schedules    []StudentScheduleRow
	subjects     []StudentSubjectClassDTO
	assessments  []GradeAssessmentRow
	attSummary   ReportCardAttendanceDTO
	homeroomNote string
	passwordHash string
}

func (m *mockStudentPortalRepo) GetStudentIDByUserID(ctx context.Context, userID string) (string, error) {
	return m.studentID, nil
}
func (m *mockStudentPortalRepo) GetActiveClassContext(ctx context.Context, studentID string) (*StudentClassContext, error) {
	return m.classCtx, nil
}
func (m *mockStudentPortalRepo) GetScheduleConfig(ctx context.Context) (*ScheduleConfig, error) {
	return m.cfg, nil
}
func (m *mockStudentPortalRepo) GetProfileByUserID(ctx context.Context, userID string) (*StudentProfileDTO, error) {
	return &StudentProfileDTO{ID: m.studentID, FullName: "Siswa Test"}, nil
}
func (m *mockStudentPortalRepo) UpdateProfileByUserID(ctx context.Context, userID string, req UpdateStudentProfileRequest) (*StudentProfileDTO, error) {
	return &StudentProfileDTO{ID: m.studentID, Phone: req.Phone}, nil
}
func (m *mockStudentPortalRepo) GetPasswordHashByUserID(ctx context.Context, userID string) (string, error) {
	return m.passwordHash, nil
}
func (m *mockStudentPortalRepo) ChangePassword(ctx context.Context, userID, newPasswordHash string) error {
	return nil
}
func (m *mockStudentPortalRepo) CountEnrolledSubjects(ctx context.Context, classID, academicYearID string) (int, error) {
	return len(m.subjects), nil
}
func (m *mockStudentPortalRepo) GetAttendanceRatePercent(ctx context.Context, studentID, classID string) (int, error) {
	return 95, nil
}
func (m *mockStudentPortalRepo) GetUpcomingTasksForClass(ctx context.Context, studentID, classID, academicYearID string) ([]DashboardTaskRow, error) {
	return []DashboardTaskRow{}, nil
}
func (m *mockStudentPortalRepo) GetRecentAnnouncementsForClass(ctx context.Context, classID, academicYearID string) ([]DashboardAnnouncementRow, error) {
	return []DashboardAnnouncementRow{}, nil
}
func (m *mockStudentPortalRepo) GetSchedulesByClassID(ctx context.Context, classID, academicYearID string) ([]StudentScheduleRow, error) {
	return m.schedules, nil
}
func (m *mockStudentPortalRepo) GetEnrolledSubjectClasses(ctx context.Context, studentID, classID, academicYearID, homeroomTeacher string) ([]StudentSubjectClassDTO, error) {
	return m.subjects, nil
}
func (m *mockStudentPortalRepo) GetEnrolledSubjectClassByID(ctx context.Context, studentID, classID, subjectClassID, homeroomTeacher string) (*StudentSubjectClassDTO, error) {
	return &StudentSubjectClassDTO{ID: subjectClassID}, nil
}
func (m *mockStudentPortalRepo) GetClassMembers(ctx context.Context, studentID, classID, subjectClassID string) (*ClassMembersResponse, error) {
	return &ClassMembersResponse{
		ClassID:     classID,
		ClassName:   "X IPA 1",
		SubjectName: "Biologi",
		Teachers:    []ClassTeacherMemberDTO{{ID: "tch-1", FullName: "Guru A", RoleLabel: "Guru Pengampu"}},
		Students:    []ClassStudentMemberDTO{{ID: studentID, FullName: "Siswa Test", IsMe: true}},
	}, nil
}
func (m *mockStudentPortalRepo) GetStudentGradeAssessments(ctx context.Context, studentID, classID, academicYearID, semester string) ([]GradeAssessmentRow, error) {
	return m.assessments, nil
}
func (m *mockStudentPortalRepo) GetStudentAttendanceSummary(ctx context.Context, studentID, classID string) (ReportCardAttendanceDTO, error) {
	return m.attSummary, nil
}
func (m *mockStudentPortalRepo) GetLatestHomeroomNote(ctx context.Context, studentID, classID string) (string, error) {
	return m.homeroomNote, nil
}

func ptrFloat(v float64) *float64 { return &v }

func TestGetMyGrades_CalculatesSummaryAndPredicate(t *testing.T) {
	svc := NewService(&mockStudentPortalRepo{
		studentID: "std-1",
		classCtx: &StudentClassContext{
			StudentID:    "std-1",
			ClassID:      "cls-1",
			AcademicYear: "2026/2027",
			Semester:     "GANJIL",
			PassingGrade: 75,
		},
		subjects: []StudentSubjectClassDTO{
			{SubjectID: "sub-1", Code: "BIO-11", SubjectName: "Biologi", TeacherName: "Guru A"},
		},
		assessments: []GradeAssessmentRow{
			{AssignmentID: "a1", SubjectID: "sub-1", Title: "Tugas 1", Type: "TUGAS_HARIAN", Score: ptrFloat(90), MaxScore: 100},
			{AssignmentID: "a2", SubjectID: "sub-1", Title: "UTS", Type: "UTS", Score: ptrFloat(86), MaxScore: 100},
		},
	})

	res, err := svc.GetMyGrades(context.Background(), "usr-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.OverallAverage != 88.0 || res.Predicate != "B+" || res.PassedCount != 1 {
		t.Fatalf("unexpected grades summary: %+v", res)
	}
}

func TestChangePassword_ValidationMismatch(t *testing.T) {
	hash, _ := security.HashPassword("oldpassword")
	svc := NewService(&mockStudentPortalRepo{passwordHash: hash})

	err := svc.ChangePassword(context.Background(), "usr-1", ChangePasswordRequest{
		CurrentPassword: "oldpassword",
		NewPassword:     "newpassword1",
		ConfirmPassword: "differentpassword",
	})
	if !errors.Is(err, ErrPasswordMismatch) {
		t.Fatalf("expected ErrPasswordMismatch, got %v", err)
	}
}
