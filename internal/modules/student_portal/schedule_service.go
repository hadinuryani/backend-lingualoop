package student_portal

import (
	"context"
	"errors"
	"time"

	"backend-lingualoop/pkg/dateutil"
)

func (s *service) GetMySchedules(ctx context.Context, userID string) (*StudentScheduleResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	return s.buildSchedulesForContext(ctx, classCtx)
}

func (s *service) buildSchedulesForContext(ctx context.Context, classCtx *StudentClassContext) (*StudentScheduleResponse, error) {
	cfg, err := s.repo.GetScheduleConfig(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.GetSchedulesByClassID(ctx, classCtx.ClassID, classCtx.AcademicYearID)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(s.loc)
	todayStr := dateutil.WeekdayID(now.Weekday())

	todaySlots := []ScheduleSlotDTO{}
	weekly := make(map[string][]ScheduleSlotDTO)
	for _, day := range []string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"} {
		weekly[day] = []ScheduleSlotDTO{}
	}

	for _, r := range rows {
		if cfg == nil {
			return nil, errors.New("konfigurasi jadwal tidak tersedia")
		}
		startPeriod, endPeriod, err := dateutil.BuildPeriodWindow(s.loc, cfg.StartTime, cfg.PeriodsPerDay, cfg.PeriodDuration, r.Period, now)
		if err != nil {
			return nil, err
		}
		status := dateutil.CalculateScheduleSlotStatus(r.Day, todayStr, now, startPeriod, endPeriod, StatusUpcoming, StatusRunning, StatusFinished)
		slot := ScheduleSlotDTO{
			ID:          r.ID,
			Day:         r.Day,
			Period:      r.Period,
			TimeRange:   dateutil.FormatPeriodTime(startPeriod, endPeriod),
			Subject:     r.SubjectName,
			TeacherName: r.TeacherName,
			Room:        r.Room,
			IsOngoing:   status == StatusRunning,
			Status:      status,
		}
		if r.Day == todayStr {
			todaySlots = append(todaySlots, slot)
		}
		if _, ok := weekly[r.Day]; ok {
			weekly[r.Day] = append(weekly[r.Day], slot)
		}
	}

	return &StudentScheduleResponse{
		ClassName:      classCtx.ClassName,
		AcademicYear:   classCtx.AcademicYear,
		Semester:       formatSemesterLabel(classCtx.Semester),
		TodayDay:       todayStr,
		ServerTime:     now.Format(time.RFC3339),
		TodaySchedule:  todaySlots,
		WeeklySchedule: weekly,
	}, nil
}
