package teacher_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	DefaultPeriodsPerDay  = 8
	DefaultPeriodDuration = 45
	DefaultStartTime      = "07:00"
)

type Scanner interface {
	Scan(dest ...any) error
}

type Repository interface {
	GetTeacherIDByUserID(ctx context.Context, userID string) (string, error)
	GetClassesByTeacherID(ctx context.Context, teacherID string) ([]TeacherClass, error)
	GetArchivedClassesByTeacherID(ctx context.Context, teacherID string) ([]ArchivedClassDTO, error)
	GetSchedulesByTeacherID(ctx context.Context, teacherID string) ([]TeacherSchedule, error)
	GetScheduleConfig(ctx context.Context) (*ScheduleConfig, error)
	GetProfileByUserID(ctx context.Context, userID string) (*TeacherProfileDTO, error)
	UpdateProfileByUserID(ctx context.Context, userID string, req UpdateTeacherProfileRequest) (*TeacherProfileDTO, error)
	GetPasswordHashByUserID(ctx context.Context, userID string) (string, error)
	ChangePassword(ctx context.Context, userID, newPasswordHash string) error
	GetHomeroomDashboard(ctx context.Context, teacherID, requestedClassID string) (*HomeroomDashboardResponse, error)
	CreateHomeroomFeedback(ctx context.Context, teacherID, classID string, req CreateHomeroomFeedbackRequest) (*HomeroomFeedbackDTO, error)
	GetNotificationPreferences(ctx context.Context, teacherID string) (*NotificationPreferencesDTO, error)
	UpdateNotificationPreferences(ctx context.Context, teacherID string, req NotificationPreferencesDTO) (*NotificationPreferencesDTO, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetTeacherIDByUserID(ctx context.Context, userID string) (string, error) {
	var teacherID string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM teachers WHERE (user_id = ? OR id = ?) AND deleted_at IS NULL LIMIT 1`, userID, userID).Scan(&teacherID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrTeacherNotFound
		}
		return "", fmt.Errorf("gagal mengambil ID guru dari user_id: %w", err)
	}
	return teacherID, nil
}

func scanTeacherClass(scanner Scanner) (TeacherClass, error) {
	var c TeacherClass
	err := scanner.Scan(
		&c.ID,
		&c.TeacherSubjectClassID,
		&c.SubjectID,
		&c.Name,
		&c.Major,
		&c.Capacity,
		&c.Subject,
		&c.Room,
		&c.Enrolled,
		&c.LogoFileID,
		&c.LogoPath,
		&c.ScheduleDay,
		&c.SchedulePeriod,
	)
	if err != nil {
		return c, fmt.Errorf("gagal scan data kelas guru: %w", err)
	}
	return c, nil
}

func scanTeacherSchedule(scanner Scanner) (TeacherSchedule, error) {
	var s TeacherSchedule
	err := scanner.Scan(
		&s.ID,
		&s.Day,
		&s.Period,
		&s.ClassID,
		&s.ClassName,
		&s.Room,
		&s.Subject,
		&s.Major,
	)
	if err != nil {
		return s, fmt.Errorf("gagal scan data jadwal mengajar: %w", err)
	}
	return s, nil
}

func scanArchivedClass(scanner Scanner) (ArchivedClassDTO, error) {
	var dto ArchivedClassDTO
	err := scanner.Scan(
		&dto.ID, &dto.SubjectID, &dto.Name, &dto.Subject, &dto.AcademicYear, &dto.Semester,
		&dto.Major, &dto.Enrolled, &dto.HomeroomTeacher,
		&dto.ClassAverage, &dto.TopGrade, &dto.PassRate, &dto.ArchivedDate,
	)
	if err != nil {
		return dto, fmt.Errorf("gagal scan data arsip kelas: %w", err)
	}
	return dto, nil
}

func (r *repository) GetScheduleConfig(ctx context.Context) (*ScheduleConfig, error) {
	query := `SELECT periods_per_day, period_duration, start_time FROM schedule_configs WHERE id = 1 LIMIT 1`
	var c ScheduleConfig
	err := r.db.QueryRowContext(ctx, query).Scan(
		&c.PeriodsPerDay,
		&c.PeriodDuration,
		&c.StartTime,
	)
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

func (r *repository) GetClassesByTeacherID(ctx context.Context, teacherID string) ([]TeacherClass, error) {
	query := `
		SELECT DISTINCT
			c.id,
			tsc.id as teacher_subject_class_id,
			s.id as subject_id,
			c.class_name,
			COALESCE(m.name, 'Umum') as major_name,
			c.capacity,
			s.name as subject_name,
			COALESCE(tsc.classroom, c.classroom, 'R. Kelas') as classroom,
			COALESCE(sc_counts.total_enrolled, 0) as enrolled_count,
			COALESCE(m.logo_file_id, '') as logo_file_id,
			COALESCE(f.storage_path, '') as logo_path,
			COALESCE(sch.day, '') as schedule_day,
			COALESCE(sch.period, 0) as schedule_period
		FROM teacher_subject_classes tsc
		JOIN classes c ON tsc.class_id = c.id
		JOIN subjects s ON tsc.subject_id = s.id
		LEFT JOIN academic_years ay ON tsc.academic_year_id = ay.id AND ay.deleted_at IS NULL
		LEFT JOIN majors m ON c.major_id = m.id AND m.deleted_at IS NULL
		LEFT JOIN files f ON m.logo_file_id = f.id AND f.deleted_at IS NULL
		LEFT JOIN (
			SELECT s1.class_id, s1.teacher_id, s1.subject_id, s1.day, s1.period
			FROM schedules s1
			INNER JOIN (
				SELECT class_id, teacher_id, subject_id, MIN(id) as min_id
				FROM schedules
				WHERE deleted_at IS NULL
				GROUP BY class_id, teacher_id, subject_id
			) s2 ON s1.id = s2.min_id
		) sch ON sch.class_id = c.id AND sch.teacher_id = tsc.teacher_id AND sch.subject_id = tsc.subject_id
		LEFT JOIN (
			SELECT class_id, COUNT(*) as total_enrolled
			FROM student_classes
			WHERE is_active = 1 AND deleted_at IS NULL
			GROUP BY class_id
		) sc_counts ON sc_counts.class_id = c.id
		WHERE tsc.teacher_id = ?
		AND tsc.deleted_at IS NULL
		AND s.deleted_at IS NULL
		AND c.is_active = 1
		AND c.deleted_at IS NULL
		ORDER BY c.class_name ASC, s.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal query daftar kelas guru: %w", err)
	}
	defer rows.Close()

	var classes []TeacherClass
	for rows.Next() {
		cls, err := scanTeacherClass(rows)
		if err != nil {
			return nil, err
		}
		classes = append(classes, cls)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi baris kelas guru: %w", err)
	}

	if classes == nil {
		classes = []TeacherClass{}
	}

	return classes, nil
}

func (r *repository) GetSchedulesByTeacherID(ctx context.Context, teacherID string) ([]TeacherSchedule, error) {
	query := `
		SELECT 
			sch.id,
			sch.day,
			sch.period,
			c.id as class_id,
			c.class_name,
			tsc.classroom,
			s.name as subject_name,
			COALESCE(m.name, 'Umum') as major_name
		FROM schedules sch
		JOIN classes c ON sch.class_id = c.id
		JOIN subjects s ON sch.subject_id = s.id
		JOIN academic_years ay ON sch.academic_year_id = ay.id
		LEFT JOIN majors m ON c.major_id = m.id
		LEFT JOIN teacher_subject_classes tsc ON tsc.class_id = c.id 
			AND tsc.subject_id = s.id 
			AND tsc.teacher_id = sch.teacher_id 
			AND tsc.academic_year_id = sch.academic_year_id
			AND tsc.deleted_at IS NULL
		WHERE sch.teacher_id = ?
		AND ay.status = 'Aktif'
		AND ay.deleted_at IS NULL
		AND sch.deleted_at IS NULL
		ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
	`

	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal query jadwal guru: %w", err)
	}
	defer rows.Close()

	var schedules []TeacherSchedule
	for rows.Next() {
		s, err := scanTeacherSchedule(rows)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi baris jadwal guru: %w", err)
	}

	if schedules == nil {
		schedules = []TeacherSchedule{}
	}

	return schedules, nil
}

func (r *repository) GetArchivedClassesByTeacherID(ctx context.Context, teacherID string) ([]ArchivedClassDTO, error) {
	query := `
		SELECT 
			c.id, 
			s.id as subject_id,
			c.class_name, 
			s.name as subject_name,
			ay.year as academic_year,
			CASE WHEN ay.sem_genap_status <> 'Belum Aktif' THEN 'Genap' ELSE 'Ganjil' END as semester,
			COALESCE(m.name, 'Umum') as major_name,
			COALESCE(sc_counts.total_enrolled, 0) as enrolled_count,
			COALESCE(t_hr.full_name, '-') as homeroom_teacher,
			COALESCE(stats.avg_score, 0.0) as class_average,
			COALESCE(stats.max_score, 0.0) as top_grade,
			CASE 
				WHEN COALESCE(stats.total_graded, 0) = 0 THEN '0%'
				ELSE CONCAT(ROUND((COALESCE(stats.passed_subs, 0) / stats.total_graded) * 100, 1), '%')
			END as pass_rate,
			DATE_FORMAT(ay.updated_at, '%d %M %Y') as archived_date
		FROM teacher_subject_classes tsc
		JOIN classes c ON tsc.class_id = c.id
		JOIN subjects s ON tsc.subject_id = s.id
		JOIN academic_years ay ON tsc.academic_year_id = ay.id
		LEFT JOIN majors m ON c.major_id = m.id
		LEFT JOIN teachers t_hr ON c.homeroom_teacher_id = t_hr.id
		LEFT JOIN (
			SELECT class_id, COUNT(*) as total_enrolled 
			FROM student_classes 
			WHERE is_active = 1 AND deleted_at IS NULL 
			GROUP BY class_id
		) sc_counts ON sc_counts.class_id = c.id
		LEFT JOIN (
			SELECT 
				ac.class_id,
				a.subject_id,
				a.academic_year_id,
				AVG(CASE WHEN sa.status = 'GRADED' THEN sa.total_score END) as avg_score,
				MAX(CASE WHEN sa.status = 'GRADED' THEN sa.total_score END) as max_score,
				COUNT(CASE WHEN sa.status = 'GRADED' THEN sa.id END) as total_graded,
				SUM(CASE WHEN sa.status = 'GRADED' AND sa.total_score >= 70 THEN 1 ELSE 0 END) as passed_subs
			FROM assignment_classes ac
			JOIN assignments a ON a.id = ac.assignment_id AND a.deleted_at IS NULL
			JOIN student_assignments sa ON sa.assignment_id = ac.assignment_id AND sa.deleted_at IS NULL
			WHERE ac.deleted_at IS NULL
			GROUP BY ac.class_id, a.subject_id, a.academic_year_id
		) stats ON stats.class_id = c.id 
			AND stats.subject_id = tsc.subject_id 
			AND stats.academic_year_id = tsc.academic_year_id
		WHERE tsc.teacher_id = ? 
		AND ay.status IN ('Selesai', 'Inaktif')
		AND ay.deleted_at IS NULL
		AND tsc.deleted_at IS NULL
		AND c.deleted_at IS NULL
		ORDER BY ay.created_at DESC, c.class_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal query arsip kelas guru: %w", err)
	}
	defer rows.Close()

	var list []ArchivedClassDTO
	for rows.Next() {
		dto, err := scanArchivedClass(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, dto)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi baris arsip kelas guru: %w", err)
	}

	if list == nil {
		list = []ArchivedClassDTO{}
	}

	return list, nil
}

func (r *repository) GetProfileByUserID(ctx context.Context, userID string) (*TeacherProfileDTO, error) {
	query := `
		SELECT 
			t.id, t.user_id, COALESCE(t.photo, ''), COALESCE(t.nip, ''), t.full_name,
			COALESCE(t.gender, 'L'), COALESCE(t.birth_place, ''), COALESCE(DATE_FORMAT(t.birth_date, '%Y-%m-%d'), ''),
			COALESCE(t.phone, ''), COALESCE(t.address_region, ''), COALESCE(t.address_detail, ''),
			t.status, u.email, u.username
		FROM teachers t
		JOIN users u ON t.user_id = u.id
		WHERE t.user_id = ? AND t.deleted_at IS NULL AND u.deleted_at IS NULL
		LIMIT 1
	`
	var p TeacherProfileDTO
	var photo sql.NullString

	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&p.ID, &p.UserID, &photo, &p.NIP, &p.FullName,
		&p.Gender, &p.BirthPlace, &p.BirthDate,
		&p.Phone, &p.AddressRegion, &p.AddressDetail,
		&p.Status, &p.Email, &p.Username,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTeacherNotFound
		}
		return nil, fmt.Errorf("gagal mengambil profil guru: %w", err)
	}

	if photo.Valid && photo.String != "" {
		p.Photo = &photo.String
	}
	r.enrichProfileFlags(ctx, &p)

	return &p, nil
}

func (r *repository) UpdateProfileByUserID(ctx context.Context, userID string, req UpdateTeacherProfileRequest) (*TeacherProfileDTO, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal transaksi update profil guru: %w", err)
	}
	defer tx.Rollback()

	var teacherID string
	err = tx.QueryRowContext(ctx, `SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, userID).Scan(&teacherID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTeacherNotFound
		}
		return nil, fmt.Errorf("gagal verifikasi profil guru: %w", err)
	}

	updateQuery := `
		UPDATE teachers SET 
			photo = ?, nip = ?, full_name = ?, gender = ?, birth_place = ?,
			birth_date = NULLIF(?, ''), phone = ?, address_region = ?, address_detail = ?, updated_at = NOW()
		WHERE id = ? AND user_id = ? AND deleted_at IS NULL
	`
	_, err = tx.ExecContext(ctx, updateQuery,
		req.Photo, req.NIP, req.FullName, req.Gender, req.BirthPlace,
		req.BirthDate, req.Phone, req.AddressRegion, req.AddressDetail,
		teacherID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui data profil guru: %w", err)
	}

	_, err = tx.ExecContext(ctx, `UPDATE users SET full_name = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`, req.FullName, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui nama di tabel users: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi update profil: %w", err)
	}

	return r.GetProfileByUserID(ctx, userID)
}

func (r *repository) GetPasswordHashByUserID(ctx context.Context, userID string) (string, error) {
	var passwordHash string
	err := r.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, userID).Scan(&passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrTeacherNotFound
		}
		return "", fmt.Errorf("gagal mengambil password hash user: %w", err)
	}
	return passwordHash, nil
}

func (r *repository) ChangePassword(ctx context.Context, userID, newPasswordHash string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`, newPasswordHash, userID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui password: %w", err)
	}

	rowsAff, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal verifikasi status update password: %w", err)
	}
	if rowsAff == 0 {
		return ErrTeacherNotFound
	}

	return nil
}
