package teacher_portal

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"backend-lingualoop/pkg/dateutil"
	"backend-lingualoop/pkg/security"
	"backend-lingualoop/pkg/storage"
)

type Service interface {
	GetMyClasses(ctx context.Context, userID string) ([]TeacherClassResponse, error)
	GetArchivedClasses(ctx context.Context, userID string) ([]ArchivedClassDTO, error)
	GetMySchedules(ctx context.Context, userID string) (*TeacherScheduleResponse, error)
	GetProfile(ctx context.Context, userID string) (*TeacherProfileDTO, error)
	UpdateProfile(ctx context.Context, userID string, req UpdateTeacherProfileRequest) (*TeacherProfileDTO, error)
	ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error
	GetHomeroomDashboard(ctx context.Context, userID, requestedClassID string) (*HomeroomDashboardResponse, error)
	CreateHomeroomFeedback(ctx context.Context, userID, classID string, req CreateHomeroomFeedbackRequest) (*HomeroomFeedbackDTO, error)
	GetNotificationPreferences(ctx context.Context, userID string) (*NotificationPreferencesDTO, error)
	UpdateNotificationPreferences(ctx context.Context, userID string, req NotificationPreferencesDTO) (*NotificationPreferencesDTO, error)
}

type service struct {
	repo    Repository
	storage storage.Storage
	loc     *time.Location
}

func NewService(repo Repository, store storage.Storage) Service {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*60*60)
	}
	return &service{
		repo:    repo,
		storage: store,
		loc:     loc,
	}
}

func (s *service) GetMyClasses(ctx context.Context, userID string) ([]TeacherClassResponse, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classes, err := s.repo.GetClassesByTeacherID(ctx, teacherID)
	if err != nil {
		return nil, err
	}

	cfg, _ := s.repo.GetScheduleConfig(ctx)

	var responses []TeacherClassResponse
	for _, cls := range classes {
		responses = append(responses, s.mapTeacherClass(cls, cfg))
	}

	if responses == nil {
		responses = []TeacherClassResponse{}
	}

	return responses, nil
}

func (s *service) GetArchivedClasses(ctx context.Context, userID string) ([]ArchivedClassDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetArchivedClassesByTeacherID(ctx, teacherID)
}

func (s *service) GetMySchedules(ctx context.Context, userID string) (*TeacherScheduleResponse, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	cfg, err := s.repo.GetScheduleConfig(ctx)
	if err != nil {
		return nil, err
	}

	schedules, err := s.repo.GetSchedulesByTeacherID(ctx, teacherID)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(s.loc)
	todayStr := dateutil.WeekdayID(now.Weekday())

	todaySchedules := []ScheduleItem{}
	weekly := make(map[string]*DailySchedule)

	days := []string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	for _, day := range days {
		weekly[day] = &DailySchedule{Classes: []ScheduleItem{}}
	}

	for _, tsch := range schedules {
		item, err := s.mapSchedule(tsch, cfg, now, todayStr)
		if err != nil {
			return nil, err
		}

		if item.Day == todayStr {
			todaySchedules = append(todaySchedules, item)
		}

		if ds, ok := weekly[item.Day]; ok {
			ds.Classes = append(ds.Classes, item)
		}
	}

	return &TeacherScheduleResponse{
		TodaySchedule:  todaySchedules,
		WeeklySchedule: weekly,
	}, nil
}

func (s *service) mapTeacherClass(cls TeacherClass, cfg *ScheduleConfig) TeacherClassResponse {
	var logoURL string
	if cls.LogoPath != "" && s.storage != nil {
		logoURL = s.storage.GetURL(cls.LogoPath)
	}

	var startTimeStr string
	if cls.SchedulePeriod > 0 {
		if cfg != nil {
			start, _, err := s.buildScheduleTime(cfg, cls.SchedulePeriod, time.Now())
			if err == nil {
				startTimeStr = start.Format("15:04")
			}
		}
		if startTimeStr == "" {
			totalMin := (cls.SchedulePeriod - 1) * 45
			h := 7 + totalMin/60
			m := totalMin % 60
			startTimeStr = fmt.Sprintf("%02d:%02d", h, m)
		}
	}

	var nextClassStr string
	if cls.ScheduleDay != "" && startTimeStr != "" {
		nextClassStr = fmt.Sprintf("%s, %s", cls.ScheduleDay, startTimeStr)
	}

	return TeacherClassResponse{
		ID:                    cls.ID,
		TeacherSubjectClassID: cls.TeacherSubjectClassID,
		SubjectID:             cls.SubjectID,
		Name:                  cls.Name,
		Major:                 cls.Major,
		Enrolled:              cls.Enrolled,
		TotalStudents:         cls.Enrolled,
		TotalStudentsCamel:    cls.Enrolled,
		TotalSiswa:            cls.Enrolled,
		Capacity:              cls.Capacity,
		Subject:               cls.Subject,
		Room:                  cls.Room,
		LogoFileID:            cls.LogoFileID,
		Logo:                  logoURL,
		LogoURL:               logoURL,
		ScheduleDay:           cls.ScheduleDay,
		ScheduleTime:          startTimeStr,
		NextClass:             nextClassStr,
	}
}

func (s *service) mapSchedule(tsch TeacherSchedule, cfg *ScheduleConfig, now time.Time, todayStr string) (ScheduleItem, error) {
	startPeriod, endPeriod, err := s.buildScheduleTime(cfg, tsch.Period, now)
	if err != nil {
		return ScheduleItem{}, err
	}

	status := s.calculateStatus(tsch.Day, todayStr, now, startPeriod, endPeriod)

	return ScheduleItem{
		ID:        tsch.ID,
		Day:       tsch.Day,
		Period:    tsch.Period,
		Time:      fmtPeriodTime(startPeriod, endPeriod),
		ClassID:   tsch.ClassID,
		ClassName: tsch.ClassName,
		Room:      tsch.Room,
		Subject:   tsch.Subject,
		Major:     tsch.Major,
		Status:    status,
	}, nil
}

func fmtPeriodTime(start, end time.Time) string {
	if start.IsZero() || end.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s - %s", start.Format("15:04"), end.Format("15:04"))
}

func (s *service) buildScheduleTime(cfg *ScheduleConfig, period int, now time.Time) (time.Time, time.Time, error) {
	if cfg == nil {
		return time.Time{}, time.Time{}, errors.New("konfigurasi jadwal tidak tersedia")
	}
	if period <= 0 {
		return time.Time{}, time.Time{}, errors.New("periode jadwal tidak valid")
	}
	if cfg.PeriodDuration <= 0 {
		return time.Time{}, time.Time{}, errors.New("durasi periode jadwal tidak valid")
	}
	if cfg.PeriodsPerDay > 0 && period > cfg.PeriodsPerDay {
		return time.Time{}, time.Time{}, errors.New("periode melebihi batas maksimum jam pelajaran per hari")
	}

	startTime, err := time.ParseInLocation("15:04", cfg.StartTime, s.loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("format start_time (%s) tidak valid: %w", cfg.StartTime, err)
	}

	startBase := time.Date(now.Year(), now.Month(), now.Day(), startTime.Hour(), startTime.Minute(), 0, 0, s.loc)

	startPeriod := startBase.Add(time.Duration(period-1) * time.Duration(cfg.PeriodDuration) * time.Minute)
	endPeriod := startPeriod.Add(time.Duration(cfg.PeriodDuration) * time.Minute)

	return startPeriod, endPeriod, nil
}

func (s *service) calculateStatus(scheduleDay, todayStr string, now time.Time, startPeriod, endPeriod time.Time) string {
	if scheduleDay != todayStr {
		return StatusUpcoming
	}
	switch {
	case now.Before(startPeriod):
		return StatusUpcoming
	case !now.Before(endPeriod):
		return StatusFinished
	default:
		return StatusRunning
	}
}

func (s *service) GetProfile(ctx context.Context, userID string) (*TeacherProfileDTO, error) {
	return s.repo.GetProfileByUserID(ctx, userID)
}

func (s *service) UpdateProfile(ctx context.Context, userID string, req UpdateTeacherProfileRequest) (*TeacherProfileDTO, error) {
	name := strings.TrimSpace(req.FullName)
	if name == "" {
		return nil, ErrFullNameRequired
	}
	if utf8.RuneCountInString(name) < 3 {
		return nil, ErrFullNameTooShort
	}
	req.FullName = name

	return s.repo.UpdateProfileByUserID(ctx, userID, req)
}

func (s *service) ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error {
	if strings.TrimSpace(req.CurrentPassword) == "" {
		return ErrCurrentPasswordReq
	}
	if len(req.NewPassword) < 8 {
		return ErrNewPasswordTooShort
	}
	if len(req.NewPassword) > security.MaxPasswordBytes {
		return ErrNewPasswordTooLong
	}
	if req.NewPassword != req.ConfirmPassword {
		return ErrPasswordMismatch
	}

	dbPasswordHash, err := s.repo.GetPasswordHashByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if !security.CheckPassword(req.CurrentPassword, dbPasswordHash) {
		return ErrInvalidCurrentPassword
	}

	if security.CheckPassword(req.NewPassword, dbPasswordHash) {
		return ErrNewPasswordSameAsOld
	}

	newHash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("gagal memproses kata sandi baru: %w", err)
	}

	return s.repo.ChangePassword(ctx, userID, newHash)
}

func (s *service) GetHomeroomDashboard(ctx context.Context, userID, requestedClassID string) (*HomeroomDashboardResponse, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetHomeroomDashboard(ctx, teacherID, requestedClassID)
}

func (s *service) CreateHomeroomFeedback(ctx context.Context, userID, classID string, req CreateHomeroomFeedbackRequest) (*HomeroomFeedbackDTO, error) {
	if strings.TrimSpace(req.HomeroomNotes) == "" {
		return nil, errors.New("catatan wali kelas tidak boleh kosong")
	}
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateHomeroomFeedback(ctx, teacherID, classID, req)
}

func (s *service) GetNotificationPreferences(ctx context.Context, userID string) (*NotificationPreferencesDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetNotificationPreferences(ctx, teacherID)
}

func (s *service) UpdateNotificationPreferences(ctx context.Context, userID string, req NotificationPreferencesDTO) (*NotificationPreferencesDTO, error) {
	teacherID, err := s.repo.GetTeacherIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateNotificationPreferences(ctx, teacherID, req)
}
