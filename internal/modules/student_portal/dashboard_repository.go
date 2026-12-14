package student_portal

import (
	"context"
	"database/sql"
	"fmt"
	"math"
)

func (r *repository) CountEnrolledSubjects(ctx context.Context, classID, academicYearID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM teacher_subject_classes
		WHERE class_id = ? AND academic_year_id = ? AND status = 'Aktif' AND deleted_at IS NULL
	`, classID, academicYearID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("gagal menghitung jumlah mapel siswa: %w", err)
	}
	return count, nil
}

func (r *repository) GetAttendanceRatePercent(ctx context.Context, studentID, classID string) (int, error) {
	var totalSessions, hadirCount int
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(ats.id),
			COALESCE(SUM(CASE WHEN ar.status = 'H' THEN 1 ELSE 0 END), 0)
		FROM attendance_sessions ats
		LEFT JOIN attendance_records ar ON ar.session_id = ats.id AND ar.student_id = ? AND ar.deleted_at IS NULL
		WHERE ats.class_id = ? AND ats.deleted_at IS NULL
	`, studentID, classID).Scan(&totalSessions, &hadirCount)
	if err != nil {
		return 0, fmt.Errorf("gagal menghitung persentase kehadiran siswa: %w", err)
	}
	if totalSessions == 0 {
		return 100, nil
	}
	return int(math.Round(float64(hadirCount) / float64(totalSessions) * 100)), nil
}

func (r *repository) GetUpcomingTasksForClass(ctx context.Context, studentID, classID, academicYearID string) ([]DashboardTaskRow, error) {
	query := `
		SELECT
			a.id,
			ac.class_id,
			a.subject_id,
			sub.name,
			a.title,
			a.type,
			COALESCE(a.submission_type, 'FILE'),
			COALESCE((
				SELECT COUNT(*)
				FROM questions aq
				WHERE aq.assignment_id = a.id AND aq.deleted_at IS NULL
			), 0),
			a.deadline_at
		FROM assignment_classes ac
		JOIN assignments a ON a.id = ac.assignment_id
		JOIN subjects sub ON sub.id = a.subject_id
		LEFT JOIN student_assignments sa ON sa.assignment_id = a.id AND sa.student_id = ? AND sa.deleted_at IS NULL
		WHERE ac.class_id = ?
		  AND ac.deleted_at IS NULL
		  AND a.academic_year_id = ?
		  AND a.status = 'PUBLISHED'
		  AND a.deleted_at IS NULL
		  AND (sa.id IS NULL OR sa.status IN ('PENDING', 'IN_PROGRESS'))
		ORDER BY a.deadline_at IS NULL ASC, a.deadline_at ASC, a.created_at DESC
		LIMIT 10
	`

	rows, err := r.db.QueryContext(ctx, query, studentID, classID, academicYearID)
	if err != nil {
		return nil, fmt.Errorf("gagal query tugas aktif siswa: %w", err)
	}
	defer rows.Close()

	list := []DashboardTaskRow{}
	for rows.Next() {
		var row DashboardTaskRow
		var dlNull sql.NullTime
		if err := rows.Scan(
			&row.AssignmentID,
			&row.ClassID,
			&row.SubjectID,
			&row.SubjectName,
			&row.Title,
			&row.TypeLabel,
			&row.SubmissionType,
			&row.QuestionsCount,
			&dlNull,
		); err != nil {
			return nil, fmt.Errorf("gagal scan tugas aktif siswa: %w", err)
		}
		row.ID = row.AssignmentID
		if dlNull.Valid {
			t := dlNull.Time
			row.DeadlineAt = &t
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *repository) GetRecentAnnouncementsForClass(ctx context.Context, classID, academicYearID string) ([]DashboardAnnouncementRow, error) {
	query := `
		SELECT
			ca.id,
			ca.class_id,
			COALESCE((
				SELECT tsc.subject_id
				FROM teacher_subject_classes tsc
				JOIN teachers t ON t.id = tsc.teacher_id
				WHERE tsc.class_id = ca.class_id AND t.user_id = u.id AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
				LIMIT 1
			), '') as subject_id,
			COALESCE((
				SELECT tsc.id
				FROM teacher_subject_classes tsc
				JOIN teachers t ON t.id = tsc.teacher_id
				WHERE tsc.class_id = ca.class_id AND t.user_id = u.id AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
				LIMIT 1
			), '') as subject_class_id,
			COALESCE(u.full_name, 'Guru Mapel') as teacher_name,
			COALESCE((
				SELECT sub.name
				FROM teacher_subject_classes tsc
				JOIN teachers t ON t.id = tsc.teacher_id
				JOIN subjects sub ON sub.id = tsc.subject_id
				WHERE tsc.class_id = ca.class_id AND t.user_id = u.id AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
				LIMIT 1
			), 'Informasi Kelas') as subject_name,
			ca.content,
			ca.created_at
		FROM class_announcements ca
		LEFT JOIN users u ON u.id = ca.author_user_id
		WHERE ca.class_id = ? AND ca.deleted_at IS NULL
		ORDER BY ca.is_pinned DESC, ca.created_at DESC
		LIMIT 5
	`

	rows, err := r.db.QueryContext(ctx, query, academicYearID, academicYearID, academicYearID, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal query pengumuman terbaru kelas: %w", err)
	}
	defer rows.Close()

	list := []DashboardAnnouncementRow{}
	for rows.Next() {
		var item DashboardAnnouncementRow
		if err := rows.Scan(
			&item.ID,
			&item.ClassID,
			&item.SubjectID,
			&item.SubjectClassID,
			&item.TeacherName,
			&item.SubjectName,
			&item.Content,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal scan pengumuman kelas: %w", err)
		}
		list = append(list, item)
	}
	return list, rows.Err()
}
