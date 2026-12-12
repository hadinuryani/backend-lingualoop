package student_portal

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"backend-lingualoop/pkg/dateutil"
	"backend-lingualoop/pkg/security"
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
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*60*60)
	}
	return &service{repo: repo, loc: loc}
}

// ==================== FITUR 1: PROFIL & PASSWORD ====================

func (s *service) GetProfile(ctx context.Context, userID string) (*StudentProfileDTO, error) {
	return s.repo.GetProfileByUserID(ctx, userID)
}

func (s *service) UpdateProfile(ctx context.Context, userID string, req UpdateStudentProfileRequest) (*StudentProfileDTO, error) {
	req.Phone = strings.TrimSpace(req.Phone)
	req.BirthPlace = strings.TrimSpace(req.BirthPlace)
	req.BirthDate = strings.TrimSpace(req.BirthDate)
	req.AddressRegion = strings.TrimSpace(req.AddressRegion)
	req.AddressDetail = strings.TrimSpace(req.AddressDetail)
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

	dbHash, err := s.repo.GetPasswordHashByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if !security.CheckPassword(req.CurrentPassword, dbHash) {
		return ErrInvalidCurrentPassword
	}
	if security.CheckPassword(req.NewPassword, dbHash) {
		return ErrNewPasswordSameAsOld
	}

	newHash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("gagal memproses kata sandi baru: %w", err)
	}
	return s.repo.ChangePassword(ctx, userID, newHash)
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

	schedResp, err := s.GetMySchedules(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(s.loc)
	taskDTOs := make([]DashboardTaskDTO, 0, len(tasks))
	for _, t := range tasks {
		dlText, urgent := formatDeadlineLabel(now, t.DeadlineAt)
		taskDTOs = append(taskDTOs, DashboardTaskDTO{
			ID:           t.ID,
			Title:        t.Title,
			Subject:      t.SubjectName,
			TypeLabel:    t.TypeLabel,
			DeadlineText: dlText,
			DeadlineAt:   t.DeadlineAt,
			IsUrgent:     urgent,
		})
	}

	annDTOs := make([]DashboardAnnouncementDTO, 0, len(anns))
	for _, a := range anns {
		annDTOs = append(annDTOs, DashboardAnnouncementDTO{
			ID:          a.ID,
			TeacherName: a.TeacherName,
			SubjectName: a.SubjectName,
			DateLabel:   formatAnnouncementDate(now, a.CreatedAt.In(s.loc)),
			Content:     a.Content,
		})
	}

	return &StudentDashboardResponse{
		StudentName: classCtx.StudentName,
		ClassName:   classCtx.ClassName,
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

// ==================== FITUR 3: JADWAL PELAJARAN ====================

func (s *service) GetMySchedules(ctx context.Context, userID string) (*StudentScheduleResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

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
		startPeriod, endPeriod, err := s.buildScheduleTime(cfg, r.Period, now)
		if err != nil {
			return nil, err
		}
		status := s.calculateStatus(r.Day, todayStr, now, startPeriod, endPeriod)
		slot := ScheduleSlotDTO{
			ID:          r.ID,
			Day:         r.Day,
			Period:      r.Period,
			TimeRange:   fmtPeriodTime(startPeriod, endPeriod),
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
		TodaySchedule:  todaySlots,
		WeeklySchedule: weekly,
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

	return s.repo.GetEnrolledSubjectClassByID(
		ctx, studentID, classCtx.ClassID, subjectClassID, classCtx.HomeroomTeacher,
	)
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

// ==================== FITUR 5: NILAI & RAPOR ====================

func (s *service) GetMyGrades(ctx context.Context, userID string) (*StudentGradesResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	subjects, err := s.repo.GetEnrolledSubjectClasses(
		ctx, studentID, classCtx.ClassID, classCtx.AcademicYearID, classCtx.HomeroomTeacher,
	)
	if err != nil {
		return nil, err
	}

	assessments, err := s.repo.GetStudentGradeAssessments(
		ctx, studentID, classCtx.ClassID, classCtx.AcademicYearID, classCtx.Semester,
	)
	if err != nil {
		return nil, err
	}

	summaryList := buildSubjectGradeSummaries(subjects, assessments, classCtx.PassingGrade, s.loc)

	var sumAvg, sumTugas, sumUTS float64
	var utsCount, passedCount int
	for _, sub := range summaryList {
		sumAvg += sub.AverageScore
		sumTugas += sub.TugasAvg
		if sub.UTSScore != nil {
			sumUTS += *sub.UTSScore
			utsCount++
		}
		if sub.IsAboveKKM {
			passedCount++
		}
	}

	overallAvg := 0.0
	tugasOverall := 0.0
	if len(summaryList) > 0 {
		overallAvg = round1(sumAvg / float64(len(summaryList)))
		tugasOverall = round1(sumTugas / float64(len(summaryList)))
	}
	utsOverall := 0.0
	if utsCount > 0 {
		utsOverall = round1(sumUTS / float64(utsCount))
	}

	return &StudentGradesResponse{
		AcademicYear:   classCtx.AcademicYear,
		Semester:       formatSemesterLabel(classCtx.Semester),
		KKM:            classCtx.PassingGrade,
		OverallAverage: overallAvg,
		Predicate:      gradePredicate(overallAvg),
		PassedCount:    passedCount,
		TugasOverall:   tugasOverall,
		UTSOverall:     utsOverall,
		Subjects:       summaryList,
	}, nil
}

func (s *service) GetReportCard(ctx context.Context, userID string) (*StudentReportCardResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	grades, err := s.GetMyGrades(ctx, userID)
	if err != nil {
		return nil, err
	}

	attSummary, err := s.repo.GetStudentAttendanceSummary(ctx, studentID, classCtx.ClassID)
	if err != nil {
		return nil, err
	}

	homeroomNote, err := s.repo.GetLatestHomeroomNote(ctx, studentID, classCtx.ClassID)
	if err != nil {
		return nil, err
	}

	reportSubjects := make([]ReportCardSubjectDTO, 0, len(grades.Subjects))
	for _, sub := range grades.Subjects {
		desc := "Belum memenuhi capaian minimum KKM, perlu bimbingan lanjutan."
		if sub.IsAboveKKM {
			desc = fmt.Sprintf("Tuntas melampaui KKM dengan predikat %s.", sub.Predicate)
		}
		reportSubjects = append(reportSubjects, ReportCardSubjectDTO{
			SubjectCode: sub.SubjectCode,
			SubjectName: sub.SubjectName,
			KKM:         sub.KKM,
			FinalScore:  sub.AverageScore,
			Predicate:   sub.Predicate,
			IsPassing:   sub.IsAboveKKM,
			Description: desc,
		})
	}

	return &StudentReportCardResponse{
		StudentName:     classCtx.StudentName,
		NIS:             classCtx.NIS,
		ClassName:       classCtx.ClassName,
		MajorName:       classCtx.MajorName,
		AcademicYear:    classCtx.AcademicYear,
		Semester:        formatSemesterLabel(classCtx.Semester),
		HomeroomTeacher: classCtx.HomeroomTeacher,
		HomeroomNote:    homeroomNote,
		OverallAverage:  grades.OverallAverage,
		OverallGrade:    grades.Predicate,
		Attendance:      attSummary,
		Subjects:        reportSubjects,
	}, nil
}

// ==================== HELPERS ====================

func buildSubjectGradeSummaries(
	subjects []StudentSubjectClassDTO,
	rows []GradeAssessmentRow,
	kkm int,
	loc *time.Location,
) []SubjectGradeSummaryDTO {
	bySubject := make(map[string][]GradeAssessmentRow)
	for _, r := range rows {
		bySubject[r.SubjectID] = append(bySubject[r.SubjectID], r)
	}

	result := make([]SubjectGradeSummaryDTO, 0, len(subjects))
	for _, sub := range subjects {
		subRows := bySubject[sub.SubjectID]
		var tugasSum, kuisSum float64
		var tugasCount, kuisCount int
		var utsScore, uasScore *float64
		var totalSum float64
		var totalCount int

		items := make([]GradeAssessmentDTO, 0, len(subRows))
		for _, r := range subRows {
			if r.Score == nil {
				continue
			}
			val := round1(*r.Score)
			totalSum += val
			totalCount++

			switch r.Type {
			case "QUIZ":
				kuisSum += val
				kuisCount++
			case "UTS":
				v := val
				utsScore = &v
			case "UAS":
				v := val
				uasScore = &v
			default:
				tugasSum += val
				tugasCount++
			}

			dateText := "-"
			if r.GradedAt != nil {
				dateText = r.GradedAt.In(loc).Format("02 Jan 2006")
			} else if r.SubmissionDate != nil {
				dateText = r.SubmissionDate.In(loc).Format("02 Jan 2006")
			}

			items = append(items, GradeAssessmentDTO{
				ID:          r.AssignmentID,
				Title:       r.Title,
				Category:    r.Type,
				Date:        dateText,
				Score:       val,
				MaxScore:    r.MaxScore,
				TeacherNote: r.TeacherNote,
			})
		}

		tugasAvg := 0.0
		if tugasCount > 0 {
			tugasAvg = round1(tugasSum / float64(tugasCount))
		}
		kuisAvg := 0.0
		if kuisCount > 0 {
			kuisAvg = round1(kuisSum / float64(kuisCount))
		}
		avgScore := 0.0
		if totalCount > 0 {
			avgScore = round1(totalSum / float64(totalCount))
		}

		result = append(result, SubjectGradeSummaryDTO{
			SubjectID:    sub.SubjectID,
			SubjectCode:  sub.Code,
			SubjectName:  sub.SubjectName,
			TeacherName:  sub.TeacherName,
			KKM:          kkm,
			TugasAvg:     tugasAvg,
			KuisAvg:      kuisAvg,
			UTSScore:     utsScore,
			UASScore:     uasScore,
			AverageScore: avgScore,
			Predicate:    gradePredicate(avgScore),
			IsAboveKKM:   avgScore >= float64(kkm),
			Assessments:  items,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].SubjectName < result[j].SubjectName
	})
	return result
}

func gradePredicate(score float64) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 82:
		return "B+"
	case score >= 75:
		return "B"
	case score >= 68:
		return "C+"
	case score >= 60:
		return "C"
	default:
		return "D"
	}
}

func formatSemesterLabel(sem string) string {
	if strings.EqualFold(sem, "GENAP") {
		return "Genap"
	}
	return "Ganjil"
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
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
