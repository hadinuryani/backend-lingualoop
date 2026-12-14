package teacher_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (r *repository) enrichProfileFlags(ctx context.Context, p *TeacherProfileDTO) {
	var hasHomeroom int
	_ = r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM classes WHERE homeroom_teacher_id = ? AND deleted_at IS NULL LIMIT 1)`, p.ID).Scan(&hasHomeroom)
	p.IsHomeroomTeacher = hasHomeroom == 1

	var pendingCount int
	_ = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM student_assignments sa
		JOIN assignments a ON a.id = sa.assignment_id
		WHERE a.teacher_id = ? AND a.deleted_at IS NULL AND sa.status = 'SUBMITTED'
	`, p.ID).Scan(&pendingCount)
	p.PendingGradingCount = pendingCount
}

func (r *repository) GetHomeroomData(ctx context.Context, teacherID, requestedClassID string) (*homeroomRawData, error) {
	classMetas, err := r.fetchHomeroomClassMetas(ctx, teacherID)
	if err != nil {
		return nil, err
	}
	if len(classMetas) == 0 {
		return &homeroomRawData{ClassMetas: classMetas}, nil
	}

	selected := classMetas[0]
	if requestedClassID != "" {
		for _, m := range classMetas {
			if m.ID == requestedClassID {
				selected = m
				break
			}
		}
	}

	students, err := r.fetchHomeroomStudents(ctx, selected.ID)
	if err != nil {
		return nil, err
	}
	subjectTeachers, err := r.fetchHomeroomSubjectTeachers(ctx, selected.ID)
	if err != nil {
		return nil, err
	}
	assignments, err := r.fetchHomeroomAssignments(ctx, selected.ID)
	if err != nil {
		return nil, err
	}

	var submissions []homeroomSubmissionRow
	if len(assignments) > 0 {
		submissions, err = r.fetchHomeroomSubmissions(ctx, selected.ID)
		if err != nil {
			return nil, err
		}
	}

	feedbacks, err := r.fetchHomeroomFeedbacks(ctx, selected.ID)
	if err != nil {
		return nil, err
	}

	return &homeroomRawData{
		ClassMetas:      classMetas,
		Selected:        &selected,
		Students:        students,
		SubjectTeachers: subjectTeachers,
		Assignments:     assignments,
		Submissions:     submissions,
		Feedbacks:       feedbacks,
	}, nil
}

func (r *repository) fetchHomeroomClassMetas(ctx context.Context, teacherID string) ([]homeroomClassMeta, error) {
	query := `
		SELECT
			c.id,
			ay.year,
			CASE WHEN ay.sem_genap_status IN ('Aktif', 'Masa Penilaian', 'Siap Ditutup', 'Terkunci') THEN 'Genap' ELSE 'Ganjil' END as semester,
			c.class_name,
			COALESCE(m.name, 'Umum') as major_name,
			ay.status,
			t.full_name as teacher_name,
			(SELECT COUNT(*) FROM student_classes sc WHERE sc.class_id = c.id AND sc.is_active = TRUE AND sc.deleted_at IS NULL) as total_students
		FROM classes c
		JOIN academic_years ay ON ay.id = c.academic_year_id
		JOIN teachers t ON t.id = c.homeroom_teacher_id
		LEFT JOIN majors m ON m.id = c.major_id
		WHERE c.homeroom_teacher_id = ? AND c.deleted_at IS NULL
		ORDER BY CASE WHEN ay.status = 'Aktif' THEN 0 ELSE 1 END, ay.year DESC, c.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kelas wali: %w", err)
	}
	defer rows.Close()

	var classMetas []homeroomClassMeta
	for rows.Next() {
		var m homeroomClassMeta
		if err := rows.Scan(&m.ID, &m.AcademicYear, &m.Semester, &m.ClassName, &m.Major, &m.AYStatus, &m.TeacherName, &m.TotalStudents); err != nil {
			return nil, fmt.Errorf("gagal scan kelas wali: %w", err)
		}
		classMetas = append(classMetas, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return classMetas, nil
}

func (r *repository) fetchHomeroomStudents(ctx context.Context, classID string) ([]homeroomStudentCore, error) {
	query := `
		SELECT s.id, COALESCE(s.nis, ''), s.full_name, COALESCE(s.gender, 'L'), COALESCE(s.photo, '')
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id AND s.deleted_at IS NULL
		WHERE sc.class_id = ? AND sc.is_active = TRUE AND sc.deleted_at IS NULL
		ORDER BY s.full_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil siswa wali kelas: %w", err)
	}
	defer rows.Close()

	var students []homeroomStudentCore
	for rows.Next() {
		var sc homeroomStudentCore
		if err := rows.Scan(&sc.ID, &sc.NIS, &sc.Name, &sc.Gender, &sc.Avatar); err != nil {
			return nil, err
		}
		students = append(students, sc)
	}
	return students, rows.Err()
}

func (r *repository) fetchHomeroomSubjectTeachers(ctx context.Context, classID string) ([]HomeroomSubjectTeacherDTO, error) {
	query := `
		SELECT
			tsc.id,
			sub.id,
			COALESCE(sub.code, ''),
			sub.name,
			t.full_name,
			COALESCE(t.nip, ''),
			COALESCE(u.email, ''),
			COALESCE(t.phone, ''),
			COALESCE(t.photo, ''),
			(SELECT COUNT(*) FROM schedules sch WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.teacher_id = tsc.teacher_id AND sch.deleted_at IS NULL) as weekly_hours
		FROM teacher_subject_classes tsc
		JOIN subjects sub ON sub.id = tsc.subject_id
		JOIN teachers t ON t.id = tsc.teacher_id
		LEFT JOIN users u ON u.id = t.user_id
		WHERE tsc.class_id = ? AND tsc.deleted_at IS NULL
		ORDER BY sub.name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil guru mapel kelas wali: %w", err)
	}
	defer rows.Close()

	teachers := []HomeroomSubjectTeacherDTO{}
	for rows.Next() {
		var st HomeroomSubjectTeacherDTO
		if err := rows.Scan(
			&st.ID, &st.SubjectID, &st.SubjectCode, &st.SubjectName,
			&st.TeacherName, &st.NIP, &st.Email, &st.Phone, &st.Avatar, &st.HoursPerWeek,
		); err != nil {
			return nil, err
		}
		teachers = append(teachers, st)
	}
	return teachers, rows.Err()
}

func (r *repository) fetchHomeroomAssignments(ctx context.Context, classID string) ([]homeroomAssignmentMeta, error) {
	query := `
		SELECT a.id, a.subject_id, a.title, a.type, COALESCE(DATE_FORMAT(a.deadline_at, '%Y-%m-%d %H:%i'), '-')
		FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		WHERE ac.class_id = ? AND a.deleted_at IS NULL AND a.status <> 'DRAFT'
		ORDER BY a.created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil tugas kelas wali: %w", err)
	}
	defer rows.Close()

	var assignments []homeroomAssignmentMeta
	for rows.Next() {
		var am homeroomAssignmentMeta
		if err := rows.Scan(&am.ID, &am.SubjectID, &am.Title, &am.Type, &am.Deadline); err != nil {
			return nil, err
		}
		assignments = append(assignments, am)
	}
	return assignments, rows.Err()
}

func (r *repository) fetchHomeroomSubmissions(ctx context.Context, classID string) ([]homeroomSubmissionRow, error) {
	query := `
		SELECT sa.assignment_id, sa.student_id, sa.status, COALESCE(sa.total_score, 0), COALESCE(DATE_FORMAT(sa.submitted_at, '%Y-%m-%d %H:%i'), '-'), COALESCE(sa.is_late, FALSE)
		FROM student_assignments sa
		JOIN assignment_classes ac ON ac.assignment_id = sa.assignment_id
		WHERE ac.class_id = ?
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil nilai pengumpulan siswa: %w", err)
	}
	defer rows.Close()

	var submissions []homeroomSubmissionRow
	for rows.Next() {
		var row homeroomSubmissionRow
		if err := rows.Scan(&row.AssignmentID, &row.StudentID, &row.Status, &row.Score, &row.Time, &row.IsLate); err != nil {
			return nil, err
		}
		submissions = append(submissions, row)
	}
	return submissions, rows.Err()
}

func (r *repository) fetchHomeroomFeedbacks(ctx context.Context, classID string) ([]homeroomFeedbackRow, error) {
	query := `
		SELECT hf.id, hf.student_id, s.full_name, DATE_FORMAT(hf.created_at, '%Y-%m-%d'), hf.category, hf.notes
		FROM homeroom_feedbacks hf
		JOIN students s ON s.id = hf.student_id
		WHERE hf.class_id = ? AND hf.deleted_at IS NULL
		ORDER BY hf.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil catatan wali kelas: %w", err)
	}
	defer rows.Close()

	var feedbacks []homeroomFeedbackRow
	for rows.Next() {
		var row homeroomFeedbackRow
		if err := rows.Scan(&row.ID, &row.StudentID, &row.StudentName, &row.Date, &row.Category, &row.Notes); err != nil {
			return nil, err
		}
		feedbacks = append(feedbacks, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi catatan wali kelas: %w", err)
	}
	return feedbacks, nil
}

func (r *repository) CreateHomeroomFeedback(ctx context.Context, teacherID, classID string, req CreateHomeroomFeedbackRequest) (*HomeroomFeedbackDTO, error) {
	var exists int
	err := r.db.QueryRowContext(ctx, `
		SELECT 1
		FROM classes c
		JOIN academic_years ay ON ay.id = c.academic_year_id
		WHERE c.id = ? AND c.homeroom_teacher_id = ? AND ay.status = 'Aktif' AND ay.deleted_at IS NULL AND c.deleted_at IS NULL
		LIMIT 1
	`, classID, teacherID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTeacherNotFound
		}
		return nil, err
	}

	var studentName string
	if err := r.db.QueryRowContext(ctx, `
		SELECT st.full_name
		FROM students st
		JOIN student_classes sc ON sc.student_id = st.id
		WHERE st.id = ? AND sc.class_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND st.deleted_at IS NULL
		LIMIT 1
	`, req.StudentID, classID).Scan(&studentName); err != nil {
		return nil, ErrTeacherNotFound
	}

	cat := req.Category
	if cat == "" {
		cat = "Akademik"
	}

	id := uuid.New().String()
	now := time.Now()
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO homeroom_feedbacks (id, class_id, teacher_id, student_id, category, notes, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, classID, teacherID, req.StudentID, cat, req.HomeroomNotes, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan catatan wali kelas: %w", err)
	}

	return &HomeroomFeedbackDTO{
		ID:            id,
		StudentID:     req.StudentID,
		StudentName:   studentName,
		Date:          now.Format("2006-01-02"),
		Category:      cat,
		Priority:      "Normal",
		HomeroomNotes: req.HomeroomNotes,
		Status:        "Tersimpan",
	}, nil
}

func (r *repository) GetNotificationPreferences(ctx context.Context, teacherID string) (*NotificationPreferencesDTO, error) {
	prefs := &NotificationPreferencesDTO{
		EmailAssignments: true,
		EmailMessages:    true,
		PushReminders:    true,
		WeeklyDigest:     false,
	}
	err := r.db.QueryRowContext(ctx, `
		SELECT email_assignments, email_messages, push_reminders, weekly_digest
		FROM teacher_notification_preferences
		WHERE teacher_id = ?
	`, teacherID).Scan(&prefs.EmailAssignments, &prefs.EmailMessages, &prefs.PushReminders, &prefs.WeeklyDigest)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return prefs, nil
		}
		return nil, err
	}
	return prefs, nil
}

func (r *repository) UpdateNotificationPreferences(ctx context.Context, teacherID string, req NotificationPreferencesDTO) (*NotificationPreferencesDTO, error) {
	query := `
		INSERT INTO teacher_notification_preferences (teacher_id, email_assignments, email_messages, push_reminders, weekly_digest, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE
			email_assignments = VALUES(email_assignments),
			email_messages = VALUES(email_messages),
			push_reminders = VALUES(push_reminders),
			weekly_digest = VALUES(weekly_digest),
			updated_at = NOW()
	`
	if _, err := r.db.ExecContext(ctx, query, teacherID, req.EmailAssignments, req.EmailMessages, req.PushReminders, req.WeeklyDigest); err != nil {
		return nil, fmt.Errorf("gagal menyimpan preferensi notifikasi: %w", err)
	}
	return &req, nil
}
