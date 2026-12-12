package teacher_portal

import (
	"context"
	"errors"
	"testing"
	"time"

	"backend-lingualoop/pkg/security"
)

// Mock Repository

type mockRepository struct {
	teacherID    string
	teacherIDErr error
	classes      []TeacherClass
	classesErr   error
	archived     []ArchivedClassDTO
	archivedErr  error
	schedules    []TeacherSchedule
	schedulesErr error
	config       *ScheduleConfig
	configErr    error
	profile      *TeacherProfileDTO
	profileErr   error
	updateResult *TeacherProfileDTO
	updateErr    error
	passwordHash string
	passwordErr  error
	changeErr    error
}

func (m *mockRepository) GetTeacherIDByUserID(ctx context.Context, userID string) (string, error) {
	return m.teacherID, m.teacherIDErr
}
func (m *mockRepository) GetClassesByTeacherID(ctx context.Context, teacherID string) ([]TeacherClass, error) {
	return m.classes, m.classesErr
}
func (m *mockRepository) GetArchivedClassesByTeacherID(ctx context.Context, teacherID string) ([]ArchivedClassDTO, error) {
	return m.archived, m.archivedErr
}
func (m *mockRepository) GetSchedulesByTeacherID(ctx context.Context, teacherID string) ([]TeacherSchedule, error) {
	return m.schedules, m.schedulesErr
}
func (m *mockRepository) GetScheduleConfig(ctx context.Context) (*ScheduleConfig, error) {
	return m.config, m.configErr
}
func (m *mockRepository) GetProfileByUserID(ctx context.Context, userID string) (*TeacherProfileDTO, error) {
	return m.profile, m.profileErr
}
func (m *mockRepository) UpdateProfileByUserID(ctx context.Context, userID string, req UpdateTeacherProfileRequest) (*TeacherProfileDTO, error) {
	return m.updateResult, m.updateErr
}
func (m *mockRepository) GetPasswordHashByUserID(ctx context.Context, userID string) (string, error) {
	return m.passwordHash, m.passwordErr
}
func (m *mockRepository) ChangePassword(ctx context.Context, userID, newPasswordHash string) error {
	return m.changeErr
}
func (m *mockRepository) GetHomeroomDashboard(ctx context.Context, teacherID, requestedClassID string) (*HomeroomDashboardResponse, error) {
	return &HomeroomDashboardResponse{}, nil
}
func (m *mockRepository) CreateHomeroomFeedback(ctx context.Context, teacherID, classID string, req CreateHomeroomFeedbackRequest) (*HomeroomFeedbackDTO, error) {
	return &HomeroomFeedbackDTO{}, nil
}
func (m *mockRepository) GetNotificationPreferences(ctx context.Context, teacherID string) (*NotificationPreferencesDTO, error) {
	return &NotificationPreferencesDTO{}, nil
}
func (m *mockRepository) UpdateNotificationPreferences(ctx context.Context, teacherID string, req NotificationPreferencesDTO) (*NotificationPreferencesDTO, error) {
	return &req, nil
}

// Tests: fmtPeriodTime

func TestFmtPeriodTime_Valid(t *testing.T) {
	start := time.Date(2026, 1, 1, 7, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 7, 45, 0, 0, time.UTC)

	result := fmtPeriodTime(start, end)
	if result != "07:00 - 07:45" {
		t.Errorf("expected '07:00 - 07:45', got %q", result)
	}
}

func TestFmtPeriodTime_ZeroStart(t *testing.T) {
	result := fmtPeriodTime(time.Time{}, time.Now())
	if result != "" {
		t.Errorf("expected empty string for zero start, got %q", result)
	}
}

func TestFmtPeriodTime_ZeroEnd(t *testing.T) {
	result := fmtPeriodTime(time.Now(), time.Time{})
	if result != "" {
		t.Errorf("expected empty string for zero end, got %q", result)
	}
}

func TestFmtPeriodTime_BothZero(t *testing.T) {
	result := fmtPeriodTime(time.Time{}, time.Time{})
	if result != "" {
		t.Errorf("expected empty string for both zero, got %q", result)
	}
}

// Tests: buildScheduleTime

func newService() *service {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return &service{loc: loc}
}

func TestBuildScheduleTime_Success(t *testing.T) {
	svc := newService()
	cfg := &ScheduleConfig{
		PeriodsPerDay:  8,
		PeriodDuration: 45,
		StartTime:      "07:00",
	}

	now := time.Now().In(svc.loc)
	start, end, err := svc.buildScheduleTime(cfg, 1, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if start.Hour() != 7 || start.Minute() != 0 {
		t.Errorf("expected start at 07:00, got %s", start.Format("15:04"))
	}
	if end.Sub(start) != 45*time.Minute {
		t.Errorf("expected 45min duration, got %v", end.Sub(start))
	}
}

func TestBuildScheduleTime_SecondPeriod(t *testing.T) {
	svc := newService()
	cfg := &ScheduleConfig{
		PeriodsPerDay:  8,
		PeriodDuration: 45,
		StartTime:      "07:00",
	}

	now := time.Now().In(svc.loc)
	start, _, err := svc.buildScheduleTime(cfg, 2, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Periode 2 dimulai setelah 45 menit dari 07:00 = 07:45
	if start.Hour() != 7 || start.Minute() != 45 {
		t.Errorf("expected start at 07:45, got %s", start.Format("15:04"))
	}
}

func TestBuildScheduleTime_NilConfig(t *testing.T) {
	svc := newService()

	_, _, err := svc.buildScheduleTime(nil, 1, time.Now())
	if err == nil {
		t.Fatal("expected error for nil config")
	}
}

func TestBuildScheduleTime_InvalidPeriod(t *testing.T) {
	svc := newService()
	cfg := &ScheduleConfig{PeriodDuration: 45, StartTime: "07:00", PeriodsPerDay: 8}

	_, _, err := svc.buildScheduleTime(cfg, 0, time.Now())
	if err == nil {
		t.Fatal("expected error for period=0")
	}

	_, _, err = svc.buildScheduleTime(cfg, -1, time.Now())
	if err == nil {
		t.Fatal("expected error for negative period")
	}
}

func TestBuildScheduleTime_PeriodExceedsMax(t *testing.T) {
	svc := newService()
	cfg := &ScheduleConfig{PeriodDuration: 45, StartTime: "07:00", PeriodsPerDay: 8}

	_, _, err := svc.buildScheduleTime(cfg, 9, time.Now())
	if err == nil {
		t.Fatal("expected error for period exceeding max")
	}
}

func TestBuildScheduleTime_InvalidDuration(t *testing.T) {
	svc := newService()
	cfg := &ScheduleConfig{PeriodDuration: 0, StartTime: "07:00", PeriodsPerDay: 8}

	_, _, err := svc.buildScheduleTime(cfg, 1, time.Now())
	if err == nil {
		t.Fatal("expected error for zero duration")
	}
}

func TestBuildScheduleTime_InvalidStartTimeFormat(t *testing.T) {
	svc := newService()
	cfg := &ScheduleConfig{PeriodDuration: 45, StartTime: "7AM", PeriodsPerDay: 8}

	_, _, err := svc.buildScheduleTime(cfg, 1, time.Now())
	if err == nil {
		t.Fatal("expected error for invalid start_time format")
	}
}

// ============================================================================
// Tests: calculateStatus
// ============================================================================

func TestCalculateStatus(t *testing.T) {
	svc := newService()
	loc := svc.loc
	now := time.Date(2026, 7, 27, 9, 30, 0, 0, loc) // Senin 09:30

	tests := []struct {
		name        string
		scheduleDay string
		todayStr    string
		startPeriod time.Time
		endPeriod   time.Time
		want        string
	}{
		{
			"different day is upcoming",
			"Selasa", "Senin",
			time.Date(2026, 7, 27, 7, 0, 0, 0, loc),
			time.Date(2026, 7, 27, 7, 45, 0, 0, loc),
			StatusUpcoming,
		},
		{
			"today before start is upcoming",
			"Senin", "Senin",
			time.Date(2026, 7, 27, 10, 0, 0, 0, loc), // mulai 10:00, sekarang 09:30
			time.Date(2026, 7, 27, 10, 45, 0, 0, loc),
			StatusUpcoming,
		},
		{
			"today during class is running",
			"Senin", "Senin",
			time.Date(2026, 7, 27, 9, 0, 0, 0, loc), // mulai 09:00, sekarang 09:30
			time.Date(2026, 7, 27, 9, 45, 0, 0, loc), // selesai 09:45
			StatusRunning,
		},
		{
			"today after end is finished",
			"Senin", "Senin",
			time.Date(2026, 7, 27, 7, 0, 0, 0, loc), // mulai 07:00
			time.Date(2026, 7, 27, 7, 45, 0, 0, loc), // selesai 07:45, sekarang 09:30
			StatusFinished,
		},
		{
			"exactly at end time is finished",
			"Senin", "Senin",
			time.Date(2026, 7, 27, 9, 0, 0, 0, loc),
			time.Date(2026, 7, 27, 9, 30, 0, 0, loc), // endPeriod == now
			StatusFinished,
		},
		{
			"exactly at start time is running",
			"Senin", "Senin",
			time.Date(2026, 7, 27, 9, 30, 0, 0, loc), // startPeriod == now
			time.Date(2026, 7, 27, 10, 15, 0, 0, loc),
			StatusRunning,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc.calculateStatus(tt.scheduleDay, tt.todayStr, now, tt.startPeriod, tt.endPeriod)
			if got != tt.want {
				t.Errorf("calculateStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Tests: UpdateProfile validation

func TestUpdateProfile_EmptyName(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	_, err := svc.UpdateProfile(context.Background(), "user-1", UpdateTeacherProfileRequest{
		FullName: "",
	})
	if !errors.Is(err, ErrFullNameRequired) {
		t.Errorf("expected ErrFullNameRequired, got %v", err)
	}
}

func TestUpdateProfile_WhitespaceName(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	_, err := svc.UpdateProfile(context.Background(), "user-1", UpdateTeacherProfileRequest{
		FullName: "   ",
	})
	if !errors.Is(err, ErrFullNameRequired) {
		t.Errorf("expected ErrFullNameRequired, got %v", err)
	}
}

func TestUpdateProfile_NameTooShort(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	_, err := svc.UpdateProfile(context.Background(), "user-1", UpdateTeacherProfileRequest{
		FullName: "AB",
	})
	if !errors.Is(err, ErrFullNameTooShort) {
		t.Errorf("expected ErrFullNameTooShort, got %v", err)
	}
}

func TestUpdateProfile_ValidName(t *testing.T) {
	expectedProfile := &TeacherProfileDTO{FullName: "Ahmad Budi"}
	svc := NewService(&mockRepository{updateResult: expectedProfile}, nil)

	result, err := svc.UpdateProfile(context.Background(), "user-1", UpdateTeacherProfileRequest{
		FullName: "Ahmad Budi",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.FullName != "Ahmad Budi" {
		t.Errorf("expected FullName=Ahmad Budi, got %s", result.FullName)
	}
}

func TestUpdateProfile_NameIsTrimmed(t *testing.T) {
	expectedProfile := &TeacherProfileDTO{FullName: "Budi"}
	svc := NewService(&mockRepository{updateResult: expectedProfile}, nil)

	_, err := svc.UpdateProfile(context.Background(), "user-1", UpdateTeacherProfileRequest{
		FullName: "  Budi  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// Tests: ChangePassword

func TestChangePassword_Success(t *testing.T) {
	currentPassword := "oldpass123"
	hash, _ := security.HashPassword(currentPassword)

	svc := NewService(&mockRepository{passwordHash: hash}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: currentPassword,
		NewPassword:     "newpass456",
		ConfirmPassword: "newpass456",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChangePassword_EmptyCurrentPassword(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "",
		NewPassword:     "newpass456",
		ConfirmPassword: "newpass456",
	})
	if !errors.Is(err, ErrCurrentPasswordReq) {
		t.Errorf("expected ErrCurrentPasswordReq, got %v", err)
	}
}

func TestChangePassword_WhitespaceCurrentPassword(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "   ",
		NewPassword:     "newpass456",
		ConfirmPassword: "newpass456",
	})
	if !errors.Is(err, ErrCurrentPasswordReq) {
		t.Errorf("expected ErrCurrentPasswordReq, got %v", err)
	}
}

func TestChangePassword_NewPasswordTooShort(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "current123",
		NewPassword:     "short",
		ConfirmPassword: "short",
	})
	if !errors.Is(err, ErrNewPasswordTooShort) {
		t.Errorf("expected ErrNewPasswordTooShort, got %v", err)
	}
}

func TestChangePassword_NewPasswordTooLong(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	longPassword := make([]byte, security.MaxPasswordBytes+1)
	for i := range longPassword {
		longPassword[i] = 'a'
	}

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "current123",
		NewPassword:     string(longPassword),
		ConfirmPassword: string(longPassword),
	})
	if !errors.Is(err, ErrNewPasswordTooLong) {
		t.Errorf("expected ErrNewPasswordTooLong, got %v", err)
	}
}

func TestChangePassword_Mismatch(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "current123",
		NewPassword:     "newpass456",
		ConfirmPassword: "different789",
	})
	if !errors.Is(err, ErrPasswordMismatch) {
		t.Errorf("expected ErrPasswordMismatch, got %v", err)
	}
}

func TestChangePassword_WrongCurrentPassword(t *testing.T) {
	hash, _ := security.HashPassword("correct-password")

	svc := NewService(&mockRepository{passwordHash: hash}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "wrong-password",
		NewPassword:     "newpass456",
		ConfirmPassword: "newpass456",
	})
	if !errors.Is(err, ErrInvalidCurrentPassword) {
		t.Errorf("expected ErrInvalidCurrentPassword, got %v", err)
	}
}

func TestChangePassword_SameAsOld(t *testing.T) {
	password := "samepassword"
	hash, _ := security.HashPassword(password)

	svc := NewService(&mockRepository{passwordHash: hash}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: password,
		NewPassword:     password,
		ConfirmPassword: password,
	})
	if !errors.Is(err, ErrNewPasswordSameAsOld) {
		t.Errorf("expected ErrNewPasswordSameAsOld, got %v", err)
	}
}

func TestChangePassword_DatabaseError(t *testing.T) {
	svc := NewService(&mockRepository{passwordErr: errors.New("db error")}, nil)

	err := svc.ChangePassword(context.Background(), "user-1", ChangePasswordRequest{
		CurrentPassword: "current123",
		NewPassword:     "newpass456",
		ConfirmPassword: "newpass456",
	})
	if err == nil {
		t.Fatal("expected error for database failure")
	}
}

// Tests: GetMyClasses

func TestGetMyClasses_Success(t *testing.T) {
	classes := []TeacherClass{
		{ID: "c-1", Name: "X-IPA-1", Subject: "Matematika", Enrolled: 30, Capacity: 36},
	}
	svc := NewService(&mockRepository{teacherID: "t-1", classes: classes}, nil)

	result, err := svc.GetMyClasses(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 class, got %d", len(result))
	}
	if result[0].Subject != "Matematika" {
		t.Errorf("expected Subject=Matematika, got %s", result[0].Subject)
	}
	if result[0].TotalStudents != 30 {
		t.Errorf("expected TotalStudents=30, got %d", result[0].TotalStudents)
	}
}

func TestGetMyClasses_EmptyList(t *testing.T) {
	svc := NewService(&mockRepository{teacherID: "t-1", classes: nil}, nil)

	result, err := svc.GetMyClasses(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if len(result) != 0 {
		t.Errorf("expected 0 classes, got %d", len(result))
	}
}

func TestGetMyClasses_TeacherIDError(t *testing.T) {
	svc := NewService(&mockRepository{teacherIDErr: errors.New("teacher not found")}, nil)

	_, err := svc.GetMyClasses(context.Background(), "user-1")
	if err == nil {
		t.Fatal("expected error")
	}
}
