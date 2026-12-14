package student_portal

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"backend-lingualoop/pkg/dateutil"
)

type Service interface {
	// Fitur 1: Profil & Password
	GetProfile(ctx context.Context, userID string) (*StudentProfileDTO, error)
	UpdateProfile(ctx context.Context, userID string, req UpdateStudentProfileRequest) (*StudentProfileDTO, error)
	ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error

	// Fitur 2: Dashboard / Beranda
	GetDashboard(ctx context.Context, userID string) (*StudentDashboardResponse, error)

	// Fitur 3: Jadwal Pelajaran
	GetMySchedules(ctx context.Context, userID string) (*StudentScheduleResponse, error)

	// Fitur 4: Kelas & Mata Pelajaran
	GetMyClasses(ctx context.Context, userID string) (*StudentClassesResponse, error)
	GetMyClassDetail(ctx context.Context, userID, subjectClassID string) (*StudentSubjectClassDTO, error)
	GetMyClassMembers(ctx context.Context, userID, subjectClassID string) (*ClassMembersResponse, error)

	// Fitur 5: Nilai & Rapor
	GetMyGrades(ctx context.Context, userID string) (*StudentGradesResponse, error)
	GetReportCard(ctx context.Context, userID string) (*StudentReportCardResponse, error)
}

type service struct {
	repo Repository
	loc  *time.Location
}

func NewService(repo Repository) Service {
	return &service{repo: repo, loc: dateutil.JakartaLocation()}
}

// ==================== FITUR 2: BERANDA / DASHBOARD ====================

func (s *service) GetDashboard(ctx context.Context, userID string) (*StudentDashboardResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	totalSubjects, err := s.repo.CountEnrolledSubjects(ctx, classCtx.ClassID, classCtx.AcademicYearID)
	if err != nil {
		return nil, err
	}

	attendanceRate, err := s.repo.GetAttendanceRatePercent(ctx, studentID, classCtx.ClassID)
	if err != nil {
		return nil, err
	}

	tasks, err := s.repo.GetUpcomingTasksForClass(ctx, studentID, classCtx.ClassID, classCtx.AcademicYearID)
	if err != nil {
		return nil, err
	}

	anns, err := s.repo.GetRecentAnnouncementsForClass(ctx, classCtx.ClassID, classCtx.AcademicYearID)
	if err != nil {
		return nil, err
	}

	schedResp, err := s.buildSchedulesForContext(ctx, classCtx)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(s.loc)
	taskDTOs := make([]DashboardTaskDTO, 0, len(tasks))
	for _, t := range tasks {
		dlText, urgent := formatDeadlineLabel(now, t.DeadlineAt)
		taskDTOs = append(taskDTOs, DashboardTaskDTO{
			ID:             t.ID,
			ClassID:        t.ClassID,
			SubjectID:      t.SubjectID,
			Title:          t.Title,
			Subject:        t.SubjectName,
			TypeLabel:      t.TypeLabel,
			SubmissionType: t.SubmissionType,
			QuestionsCount: t.QuestionsCount,
			DeadlineText:   dlText,
			DeadlineAt:     t.DeadlineAt,
			IsUrgent:       urgent,
		})
	}

	annDTOs := make([]DashboardAnnouncementDTO, 0, len(anns))
	for _, a := range anns {
		annDTOs = append(annDTOs, DashboardAnnouncementDTO{
			ID:             a.ID,
			ClassID:        a.ClassID,
			SubjectID:      a.SubjectID,
			SubjectClassID: a.SubjectClassID,
			TeacherName:    a.TeacherName,
			SubjectName:    a.SubjectName,
			DateLabel:      formatAnnouncementDate(now, a.CreatedAt.In(s.loc)),
			Content:        a.Content,
		})
	}

	return &StudentDashboardResponse{
		StudentName:  classCtx.StudentName,
		ClassName:    classCtx.ClassName,
		AcademicYear: classCtx.AcademicYear,
		Semester:     formatSemesterLabel(classCtx.Semester),
		ServerTime:   now.Format(time.RFC3339),
		Stats: DashboardStatsDTO{
			TotalSubjects:  totalSubjects,
			PendingTasks:   len(taskDTOs),
			AttendanceRate: attendanceRate,
		},
		TodaySchedule:       schedResp.TodaySchedule,
		UpcomingTasks:       taskDTOs,
		RecentAnnouncements: annDTOs,
	}, nil
}

// ==================== FITUR 4: KELAS & MAPEL ====================

func (s *service) GetMyClasses(ctx context.Context, userID string) (*StudentClassesResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	items, err := s.repo.GetEnrolledSubjectClasses(
		ctx, studentID, classCtx.ClassID, classCtx.AcademicYearID, classCtx.HomeroomTeacher,
	)
	if err != nil {
		return nil, err
	}

	if cfg, cfgErr := s.repo.GetScheduleConfig(ctx); cfgErr == nil && cfg != nil {
		now := time.Now().In(s.loc)
		for i := range items {
			if items[i].SchedulePeriod > 0 {
				if startP, endP, tErr := dateutil.BuildPeriodWindow(s.loc, cfg.StartTime, cfg.PeriodsPerDay, cfg.PeriodDuration, items[i].SchedulePeriod, now); tErr == nil {
					items[i].ScheduleTime = dateutil.FormatPeriodTime(startP, endP)
				}
			}
		}
	}

	return &StudentClassesResponse{
		ClassName: classCtx.ClassName,
		MajorName: classCtx.MajorName,
		Items:     items,
	}, nil
}

func (s *service) GetMyClassDetail(ctx context.Context, userID, subjectClassID string) (*StudentSubjectClassDTO, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	detail, err := s.repo.GetEnrolledSubjectClassByID(
		ctx, studentID, classCtx.ClassID, subjectClassID, classCtx.HomeroomTeacher,
	)
	if err != nil {
		return nil, err
	}
	if detail.SchedulePeriod > 0 {
		if cfg, cfgErr := s.repo.GetScheduleConfig(ctx); cfgErr == nil && cfg != nil {
			now := time.Now().In(s.loc)
			if startP, endP, tErr := dateutil.BuildPeriodWindow(s.loc, cfg.StartTime, cfg.PeriodsPerDay, cfg.PeriodDuration, detail.SchedulePeriod, now); tErr == nil {
				detail.ScheduleTime = dateutil.FormatPeriodTime(startP, endP)
			}
		}
	}
	return detail, nil
}

func (s *service) GetMyClassMembers(ctx context.Context, userID, subjectClassID string) (*ClassMembersResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetClassMembers(ctx, studentID, classCtx.ClassID, subjectClassID)
}

// ==================== HELPERS ====================

func formatSemesterLabel(sem string) string {
	if strings.EqualFold(sem, "GENAP") {
		return "Genap"
	}
	return "Ganjil"
}

func formatDeadlineLabel(now time.Time, dl *time.Time) (string, bool) {
	if dl == nil {
		return "Tanpa Tenggat", false
	}
	hours := dl.Sub(now).Hours()
	if hours <= 0 {
		return "Segera berakhir", true
	}
	if hours <= 24 {
		return fmt.Sprintf("Besok, %s", dl.Format("15:04")), true
	}
	days := int(math.Ceil(hours / 24))
	return fmt.Sprintf("%d hari lagi", days), days <= 1
}

func formatAnnouncementDate(now, created time.Time) string {
	if created.Year() == now.Year() && created.YearDay() == now.YearDay() {
		return fmt.Sprintf("Hari ini • %s", created.Format("15:04"))
	}
	if now.Sub(created).Hours() < 48 {
		return fmt.Sprintf("Kemarin • %s", created.Format("15:04"))
	}
	return created.Format("02 Jan • 15:04")
}
