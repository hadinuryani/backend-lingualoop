package student_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (r *repository) GetStudentGradeAssessments(ctx context.Context, studentID, classID, academicYearID, semester string) ([]GradeAssessmentRow, error) {
	query := `
		SELECT
			a.id,
			a.subject_id,
			sub.name,
			sub.code,
			t.full_name,
			a.title,
			a.type,
			sa.total_score,
			a.max_score,
			a.passing_score,
			COALESCE(sa.teacher_notes, ''),
			sa.graded_at,
			sa.submitted_at
		FROM assignment_classes ac
		JOIN assignments a ON a.id = ac.assignment_id
		JOIN subjects sub ON sub.id = a.subject_id
		JOIN teachers t ON t.id = a.teacher_id
		JOIN student_assignments sa ON sa.assignment_id = a.id AND sa.student_id = ? AND sa.deleted_at IS NULL
		WHERE ac.class_id = ?
		  AND ac.deleted_at IS NULL
		  AND a.academic_year_id = ?
		  AND a.semester = ?
		  AND a.deleted_at IS NULL
		  AND sa.total_score IS NOT NULL
		ORDER BY sub.name ASC, COALESCE(sa.graded_at, sa.submitted_at, a.created_at) DESC
	`

	rows, err := r.db.QueryContext(ctx, query, studentID, classID, academicYearID, semester)
	if err != nil {
		return nil, fmt.Errorf("gagal query nilai penilaian siswa: %w", err)
	}
	defer rows.Close()

	list := []GradeAssessmentRow{}
	for rows.Next() {
		var row GradeAssessmentRow
		var scoreNull sql.NullFloat64
		var gradedAt, submittedAt sql.NullTime
		if err := rows.Scan(
			&row.AssignmentID, &row.SubjectID, &row.SubjectName, &row.SubjectCode,
			&row.TeacherName, &row.Title, &row.Type, &scoreNull,
			&row.MaxScore, &row.PassingScore, &row.TeacherNote, &gradedAt, &submittedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal scan nilai siswa: %w", err)
		}
		if scoreNull.Valid {
			v := scoreNull.Float64
			row.Score = &v
		}
		if gradedAt.Valid {
			t := gradedAt.Time
			row.GradedAt = &t
		}
		if submittedAt.Valid {
			t := submittedAt.Time
			row.SubmissionDate = &t
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *repository) GetStudentAttendanceSummary(ctx context.Context, studentID, classID string) (ReportCardAttendanceDTO, error) {
	var summary ReportCardAttendanceDTO
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN COALESCE(ar.status, 'A') = 'H' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN ar.status = 'I' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN ar.status = 'S' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN COALESCE(ar.status, 'A') = 'A' THEN 1 ELSE 0 END), 0)
		FROM attendance_sessions ats
		LEFT JOIN attendance_records ar ON ar.session_id = ats.id AND ar.student_id = ? AND ar.deleted_at IS NULL
		WHERE ats.class_id = ? AND ats.deleted_at IS NULL
	`, studentID, classID).Scan(&summary.Hadir, &summary.Izin, &summary.Sakit, &summary.Alpha)
	if err != nil {
		return summary, fmt.Errorf("gagal query rekap absensi rapor: %w", err)
	}
	return summary, nil
}

func (r *repository) GetLatestHomeroomNote(ctx context.Context, studentID, classID string) (string, error) {
	var notes string
	err := r.db.QueryRowContext(ctx, `
		SELECT notes
		FROM homeroom_feedbacks
		WHERE student_id = ? AND class_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
	`, studentID, classID).Scan(&notes)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "Terus tingkatkan kedisiplinan dan keaktifan belajar di kelas.", nil
		}
		return "", fmt.Errorf("gagal mengambil catatan wali kelas: %w", err)
	}
	return notes, nil
}
