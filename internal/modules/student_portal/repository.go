package student_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	DefaultPeriodsPerDay  = 10
	DefaultPeriodDuration = 45
	DefaultStartTime      = "07:00"
	DefaultPassingGrade   = 75
)

type Repository interface {
	GetStudentIDByUserID(ctx context.Context, userID string) (string, error)
	GetActiveClassContext(ctx context.Context, studentID string) (*StudentClassContext, error)
	GetScheduleConfig(ctx context.Context) (*ScheduleConfig, error)

	// Fitur 1: Profil & Kata Sandi
	GetProfileByUserID(ctx context.Context, userID string) (*StudentProfileDTO, error)
	UpdateProfileByUserID(ctx context.Context, userID string, req UpdateStudentProfileRequest) (*StudentProfileDTO, error)
	GetPasswordHashByUserID(ctx context.Context, userID string) (string, error)
	ChangePassword(ctx context.Context, userID, newPasswordHash string) error

	// Fitur 2: Dashboard / Beranda
	CountEnrolledSubjects(ctx context.Context, classID, academicYearID string) (int, error)
	GetAttendanceRatePercent(ctx context.Context, studentID, classID string) (int, error)
	GetUpcomingTasksForClass(ctx context.Context, studentID, classID, academicYearID string) ([]DashboardTaskRow, error)
	GetRecentAnnouncementsForClass(ctx context.Context, classID, academicYearID string) ([]DashboardAnnouncementRow, error)

	// Fitur 3: Jadwal Pelajaran
	GetSchedulesByClassID(ctx context.Context, classID, academicYearID string) ([]StudentScheduleRow, error)

	// Fitur 4: Kelas & Mapel
	GetEnrolledSubjectClasses(ctx context.Context, studentID, classID, academicYearID, homeroomTeacher string) ([]StudentSubjectClassDTO, error)
	GetEnrolledSubjectClassByID(ctx context.Context, studentID, classID, subjectClassID, homeroomTeacher string) (*StudentSubjectClassDTO, error)
	GetClassMembers(ctx context.Context, studentID, classID, subjectClassID string) (*ClassMembersResponse, error)

	// Fitur 5: Nilai & Rapor
	GetStudentGradeAssessments(ctx context.Context, studentID, classID, academicYearID, semester string) ([]GradeAssessmentRow, error)
	GetStudentAttendanceSummary(ctx context.Context, studentID, classID string) (ReportCardAttendanceDTO, error)
	GetLatestHomeroomNote(ctx context.Context, studentID, classID string) (string, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetStudentIDByUserID(ctx context.Context, userID string) (string, error) {
	var studentID string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM students WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&studentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrStudentNotFound
		}
		return "", fmt.Errorf("gagal mengambil ID siswa dari user_id: %w", err)
	}
	return studentID, nil
}

func (r *repository) GetActiveClassContext(ctx context.Context, studentID string) (*StudentClassContext, error) {
	query := `
		SELECT
			st.id,
			st.full_name,
			st.nis,
			c.id,
			c.class_name,
			COALESCE(m.name, 'Umum') as major_name,
			ay.id,
			ay.year,
			CASE WHEN ay.sem_genap_status IN ('Aktif', 'Masa Penilaian', 'Siap Ditutup', 'Terkunci') THEN 'GENAP' ELSE 'GANJIL' END as semester,
			COALESCE(t.full_name, '-') as homeroom_teacher
		FROM student_classes sc
		JOIN students st ON st.id = sc.student_id
		JOIN classes c ON c.id = sc.class_id
		JOIN academic_years ay ON ay.id = sc.academic_year_id
		LEFT JOIN majors m ON m.id = c.major_id
		LEFT JOIN teachers t ON t.id = c.homeroom_teacher_id
		WHERE sc.student_id = ?
		  AND sc.is_active = 1
		  AND sc.deleted_at IS NULL
		  AND st.deleted_at IS NULL
		  AND c.deleted_at IS NULL
		  AND ay.status = 'Aktif'
		  AND ay.deleted_at IS NULL
		LIMIT 1
	`

	var ctxData StudentClassContext
	err := r.db.QueryRowContext(ctx, query, studentID).Scan(
		&ctxData.StudentID,
		&ctxData.StudentName,
		&ctxData.NIS,
		&ctxData.ClassID,
		&ctxData.ClassName,
		&ctxData.MajorName,
		&ctxData.AcademicYearID,
		&ctxData.AcademicYear,
		&ctxData.Semester,
		&ctxData.HomeroomTeacher,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoActiveAcademicYear
		}
		return nil, fmt.Errorf("gagal mengambil konteks kelas aktif siswa: %w", err)
	}

	ctxData.PassingGrade = DefaultPassingGrade
	var kkm int
	if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(passing_grade, 75) FROM school_settings WHERE id = 1 LIMIT 1`).Scan(&kkm); err == nil && kkm > 0 {
		ctxData.PassingGrade = kkm
	}

	return &ctxData, nil
}

func (r *repository) GetScheduleConfig(ctx context.Context) (*ScheduleConfig, error) {
	var c ScheduleConfig
	err := r.db.QueryRowContext(
		ctx,
		`SELECT periods_per_day, period_duration, start_time FROM schedule_configs WHERE id = 1 LIMIT 1`,
	).Scan(&c.PeriodsPerDay, &c.PeriodDuration, &c.StartTime)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &ScheduleConfig{
				PeriodsPerDay:  DefaultPeriodsPerDay,
				PeriodDuration: DefaultPeriodDuration,
				StartTime:      DefaultStartTime,
			}, nil
		}
		return nil, fmt.Errorf("gagal mengambil konfigurasi jadwal: %w", err)
	}
	return &c, nil
}
