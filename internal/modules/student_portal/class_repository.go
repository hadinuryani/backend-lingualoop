package student_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (r *repository) GetEnrolledSubjectClasses(ctx context.Context, studentID, classID, academicYearID, homeroomTeacher string) ([]StudentSubjectClassDTO, error) {
	query := `
		SELECT
			tsc.id,
			tsc.class_id,
			tsc.subject_id,
			sub.code,
			sub.name,
			t.full_name,
			c.class_name,
			COALESCE(NULLIF(tsc.classroom, ''), NULLIF(c.classroom, ''), 'Ruang Kelas') as room,
			COALESCE((
				SELECT sch.day FROM schedules sch
				WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.academic_year_id = tsc.academic_year_id AND sch.deleted_at IS NULL
				ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
				LIMIT 1
			), '-') as schedule_day,
			COALESCE((
				SELECT COUNT(*)
				FROM assignment_classes ac
				JOIN assignments a ON a.id = ac.assignment_id
				LEFT JOIN student_assignments sa ON sa.assignment_id = a.id AND sa.student_id = ? AND sa.deleted_at IS NULL
				WHERE ac.class_id = tsc.class_id
				  AND ac.deleted_at IS NULL
				  AND a.subject_id = tsc.subject_id
				  AND a.academic_year_id = tsc.academic_year_id
				  AND a.status = 'PUBLISHED'
				  AND a.deleted_at IS NULL
				  AND (sa.id IS NULL OR sa.status IN ('PENDING', 'IN_PROGRESS'))
			), 0) as active_tasks_count,
			COALESCE((
				SELECT COUNT(*)
				FROM material_classes mc
				JOIN materials m ON m.id = mc.material_id
				WHERE mc.class_id = tsc.class_id
				  AND mc.deleted_at IS NULL
				  AND m.subject_id = tsc.subject_id
				  AND m.academic_year_id = tsc.academic_year_id
				  AND m.status = 'PUBLISHED'
				  AND m.deleted_at IS NULL
			), 0) as material_count
		FROM teacher_subject_classes tsc
		JOIN subjects sub ON sub.id = tsc.subject_id
		JOIN teachers t ON t.id = tsc.teacher_id
		JOIN classes c ON c.id = tsc.class_id
		WHERE tsc.class_id = ?
		  AND tsc.academic_year_id = ?
		  AND tsc.status = 'Aktif'
		  AND tsc.deleted_at IS NULL
		  AND sub.deleted_at IS NULL
		ORDER BY sub.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, studentID, classID, academicYearID)
	if err != nil {
		return nil, fmt.Errorf("gagal query daftar kelas mapel siswa: %w", err)
	}
	defer rows.Close()

	list := []StudentSubjectClassDTO{}
	for rows.Next() {
		var item StudentSubjectClassDTO
		if err := rows.Scan(
			&item.ID, &item.ClassID, &item.SubjectID, &item.Code, &item.SubjectName,
			&item.TeacherName, &item.ClassName, &item.Room, &item.ScheduleDay,
			&item.ActiveTasksCount, &item.UnreadMaterials,
		); err != nil {
			return nil, fmt.Errorf("gagal scan kelas mapel siswa: %w", err)
		}
		item.HomeroomTeacher = homeroomTeacher
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *repository) GetEnrolledSubjectClassByID(ctx context.Context, studentID, classID, subjectClassID, homeroomTeacher string) (*StudentSubjectClassDTO, error) {
	query := `
		SELECT
			tsc.id,
			tsc.class_id,
			tsc.subject_id,
			sub.code,
			sub.name,
			t.full_name,
			c.class_name,
			COALESCE(NULLIF(tsc.classroom, ''), NULLIF(c.classroom, ''), 'Ruang Kelas') as room,
			COALESCE((
				SELECT sch.day FROM schedules sch
				WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.academic_year_id = tsc.academic_year_id AND sch.deleted_at IS NULL
				ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
				LIMIT 1
			), '-') as schedule_day,
			COALESCE((
				SELECT COUNT(*)
				FROM assignment_classes ac
				JOIN assignments a ON a.id = ac.assignment_id
				LEFT JOIN student_assignments sa ON sa.assignment_id = a.id AND sa.student_id = ? AND sa.deleted_at IS NULL
				WHERE ac.class_id = tsc.class_id
				  AND ac.deleted_at IS NULL
				  AND a.subject_id = tsc.subject_id
				  AND a.academic_year_id = tsc.academic_year_id
				  AND a.status = 'PUBLISHED'
				  AND a.deleted_at IS NULL
				  AND (sa.id IS NULL OR sa.status IN ('PENDING', 'IN_PROGRESS'))
			), 0) as active_tasks_count,
			COALESCE((
				SELECT COUNT(*)
				FROM material_classes mc
				JOIN materials m ON m.id = mc.material_id
				WHERE mc.class_id = tsc.class_id
				  AND mc.deleted_at IS NULL
				  AND m.subject_id = tsc.subject_id
				  AND m.academic_year_id = tsc.academic_year_id
				  AND m.status = 'PUBLISHED'
				  AND m.deleted_at IS NULL
			), 0) as material_count
		FROM teacher_subject_classes tsc
		JOIN subjects sub ON sub.id = tsc.subject_id
		JOIN teachers t ON t.id = tsc.teacher_id
		JOIN classes c ON c.id = tsc.class_id
		WHERE tsc.id = ? AND tsc.class_id = ? AND tsc.deleted_at IS NULL
		LIMIT 1
	`

	var item StudentSubjectClassDTO
	err := r.db.QueryRowContext(ctx, query, studentID, subjectClassID, classID).Scan(
		&item.ID, &item.ClassID, &item.SubjectID, &item.Code, &item.SubjectName,
		&item.TeacherName, &item.ClassName, &item.Room, &item.ScheduleDay,
		&item.ActiveTasksCount, &item.UnreadMaterials,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotEnrolled
		}
		return nil, fmt.Errorf("gagal mengambil detail kelas mapel: %w", err)
	}
	item.HomeroomTeacher = homeroomTeacher
	return &item, nil
}
