package student_portal

import (
	"context"
	"fmt"
)

func (r *repository) GetSchedulesByClassID(ctx context.Context, classID, academicYearID string) ([]StudentScheduleRow, error) {
	query := `
		SELECT
			sch.id,
			sch.day,
			sch.period,
			sub.name as subject_name,
			COALESCE(t.full_name, '-') as teacher_name,
			COALESCE(NULLIF(tsc.classroom, ''), NULLIF(c.classroom, ''), 'Ruang Kelas') as room
		FROM schedules sch
		JOIN subjects sub ON sub.id = sch.subject_id
		JOIN classes c ON c.id = sch.class_id
		LEFT JOIN teachers t ON t.id = sch.teacher_id
		LEFT JOIN teacher_subject_classes tsc ON tsc.class_id = sch.class_id
			AND tsc.subject_id = sch.subject_id
			AND tsc.academic_year_id = sch.academic_year_id
			AND tsc.deleted_at IS NULL
		WHERE sch.class_id = ?
		  AND sch.academic_year_id = ?
		  AND sch.deleted_at IS NULL
		ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
	`

	rows, err := r.db.QueryContext(ctx, query, classID, academicYearID)
	if err != nil {
		return nil, fmt.Errorf("gagal query jadwal siswa: %w", err)
	}
	defer rows.Close()

	list := []StudentScheduleRow{}
	for rows.Next() {
		var row StudentScheduleRow
		if err := rows.Scan(&row.ID, &row.Day, &row.Period, &row.SubjectName, &row.TeacherName, &row.Room); err != nil {
			return nil, fmt.Errorf("gagal scan jadwal siswa: %w", err)
		}
		list = append(list, row)
	}
	return list, rows.Err()
}
