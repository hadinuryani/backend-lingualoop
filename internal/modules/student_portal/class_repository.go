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
			t.id,
			t.full_name,
			COALESCE(NULLIF(t.photo, ''), NULLIF(tu.avatar_url, ''), '') as teacher_photo,
			COALESCE(tu.email, ''),
			COALESCE(t.phone, ''),
			COALESCE(t.nip, ''),
			c.class_name,
			COALESCE(NULLIF(tsc.classroom, ''), NULLIF(c.classroom, ''), 'Ruang Kelas') as room,
			COALESCE((
				SELECT sch.day FROM schedules sch
				WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.academic_year_id = tsc.academic_year_id AND sch.deleted_at IS NULL
				ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
				LIMIT 1
			), '-') as schedule_day,
			COALESCE((
				SELECT sch.period FROM schedules sch
				WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.academic_year_id = tsc.academic_year_id AND sch.deleted_at IS NULL
				ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
				LIMIT 1
			), 0) as schedule_period,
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
		LEFT JOIN users tu ON tu.id = t.user_id AND tu.deleted_at IS NULL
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
		var teacherPhoto string
		if err := rows.Scan(
			&item.ID, &item.ClassID, &item.SubjectID, &item.Code, &item.SubjectName,
			&item.TeacherID, &item.TeacherName, &teacherPhoto, &item.TeacherEmail,
			&item.TeacherPhone, &item.TeacherNIP, &item.ClassName, &item.Room,
			&item.ScheduleDay, &item.SchedulePeriod, &item.ActiveTasksCount, &item.UnreadMaterials,
		); err != nil {
			return nil, fmt.Errorf("gagal scan kelas mapel siswa: %w", err)
		}
		if teacherPhoto != "" {
			p := teacherPhoto
			item.TeacherPhoto = &p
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
			t.id,
			t.full_name,
			COALESCE(NULLIF(t.photo, ''), NULLIF(tu.avatar_url, ''), '') as teacher_photo,
			COALESCE(tu.email, ''),
			COALESCE(t.phone, ''),
			COALESCE(t.nip, ''),
			c.class_name,
			COALESCE(NULLIF(tsc.classroom, ''), NULLIF(c.classroom, ''), 'Ruang Kelas') as room,
			COALESCE((
				SELECT sch.day FROM schedules sch
				WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.academic_year_id = tsc.academic_year_id AND sch.deleted_at IS NULL
				ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
				LIMIT 1
			), '-') as schedule_day,
			COALESCE((
				SELECT sch.period FROM schedules sch
				WHERE sch.class_id = tsc.class_id AND sch.subject_id = tsc.subject_id AND sch.academic_year_id = tsc.academic_year_id AND sch.deleted_at IS NULL
				ORDER BY FIELD(sch.day, 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'), sch.period ASC
				LIMIT 1
			), 0) as schedule_period,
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
		LEFT JOIN users tu ON tu.id = t.user_id AND tu.deleted_at IS NULL
		JOIN classes c ON c.id = tsc.class_id
		WHERE (tsc.id = ? OR tsc.subject_id = ?) AND tsc.class_id = ? AND tsc.deleted_at IS NULL
		LIMIT 1
	`

	var item StudentSubjectClassDTO
	var teacherPhoto string
	err := r.db.QueryRowContext(ctx, query, studentID, subjectClassID, subjectClassID, classID).Scan(
		&item.ID, &item.ClassID, &item.SubjectID, &item.Code, &item.SubjectName,
		&item.TeacherID, &item.TeacherName, &teacherPhoto, &item.TeacherEmail,
		&item.TeacherPhone, &item.TeacherNIP, &item.ClassName, &item.Room,
		&item.ScheduleDay, &item.SchedulePeriod, &item.ActiveTasksCount, &item.UnreadMaterials,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotEnrolled
		}
		return nil, fmt.Errorf("gagal mengambil detail kelas mapel: %w", err)
	}
	if teacherPhoto != "" {
		p := teacherPhoto
		item.TeacherPhoto = &p
	}
	item.HomeroomTeacher = homeroomTeacher
	return &item, nil
}

func (r *repository) GetClassMembers(ctx context.Context, studentID, classID, subjectClassID string) (*ClassMembersResponse, error) {
	teacherQuery := `
		SELECT
			tsc.class_id,
			tsc.academic_year_id,
			t.id,
			t.full_name,
			COALESCE(t.nip, ''),
			COALESCE(tu.email, ''),
			COALESCE(t.phone, ''),
			COALESCE(NULLIF(t.photo, ''), NULLIF(tu.avatar_url, ''), ''),
			c.class_name,
			sub.name,
			COALESCE(c.homeroom_teacher_id, '')
		FROM teacher_subject_classes tsc
		JOIN teachers t ON t.id = tsc.teacher_id
		LEFT JOIN users tu ON tu.id = t.user_id AND tu.deleted_at IS NULL
		JOIN subjects sub ON sub.id = tsc.subject_id
		JOIN classes c ON c.id = tsc.class_id
		WHERE (tsc.id = ? OR tsc.subject_id = ?)
		  AND tsc.class_id = ?
		  AND tsc.deleted_at IS NULL
		  AND t.deleted_at IS NULL
		LIMIT 1
	`

	var teacher ClassTeacherMemberDTO
	var resolvedClassID, academicYearID, teacherPhoto, className, subjectName, homeroomID string
	err := r.db.QueryRowContext(ctx, teacherQuery, subjectClassID, subjectClassID, classID).Scan(
		&resolvedClassID,
		&academicYearID,
		&teacher.ID,
		&teacher.FullName,
		&teacher.NIP,
		&teacher.Email,
		&teacher.Phone,
		&teacherPhoto,
		&className,
		&subjectName,
		&homeroomID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotEnrolled
		}
		return nil, fmt.Errorf("gagal mengambil guru pengampu kelas: %w", err)
	}
	if teacherPhoto != "" {
		p := teacherPhoto
		teacher.Photo = &p
	}
	teacher.Subject = subjectName
	if homeroomID != "" && homeroomID == teacher.ID {
		teacher.RoleLabel = "Guru Pengampu · Wali Kelas"
	} else {
		teacher.RoleLabel = "Guru Pengampu"
	}

	teachers := []ClassTeacherMemberDTO{teacher}
	if homeroomID != "" && homeroomID != teacher.ID {
		var hTeacher ClassTeacherMemberDTO
		var hPhoto string
		err := r.db.QueryRowContext(ctx, `
			SELECT
				t.id,
				t.full_name,
				COALESCE(t.nip, ''),
				COALESCE(tu.email, ''),
				COALESCE(t.phone, ''),
				COALESCE(NULLIF(t.photo, ''), NULLIF(tu.avatar_url, ''), '')
			FROM teachers t
			LEFT JOIN users tu ON tu.id = t.user_id AND tu.deleted_at IS NULL
			WHERE t.id = ? AND t.deleted_at IS NULL
			LIMIT 1
		`, homeroomID).Scan(
			&hTeacher.ID, &hTeacher.FullName, &hTeacher.NIP,
			&hTeacher.Email, &hTeacher.Phone, &hPhoto,
		)
		if err == nil && hTeacher.ID != "" {
			if hPhoto != "" {
				p := hPhoto
				hTeacher.Photo = &p
			}
			hTeacher.RoleLabel = "Wali Kelas"
			teachers = append(teachers, hTeacher)
		}
	}

	studentsQuery := `
		SELECT
			st.id,
			st.full_name,
			COALESCE(st.nis, ''),
			COALESCE(st.gender, 'L'),
			COALESCE(NULLIF(st.photo, ''), NULLIF(u.avatar_url, ''), '')
		FROM student_classes sc
		JOIN students st ON st.id = sc.student_id
		LEFT JOIN users u ON u.id = st.user_id AND u.deleted_at IS NULL
		WHERE sc.class_id = ?
		  AND sc.academic_year_id = ?
		  AND sc.is_active = 1
		  AND sc.deleted_at IS NULL
		  AND st.deleted_at IS NULL
		ORDER BY st.full_name ASC
	`

	rows, err := r.db.QueryContext(ctx, studentsQuery, resolvedClassID, academicYearID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar anggota siswa kelas: %w", err)
	}
	defer rows.Close()

	students := []ClassStudentMemberDTO{}
	for rows.Next() {
		var s ClassStudentMemberDTO
		var photo string
		if err := rows.Scan(&s.ID, &s.FullName, &s.NIS, &s.Gender, &photo); err != nil {
			return nil, fmt.Errorf("gagal scan anggota siswa kelas: %w", err)
		}
		if photo != "" {
			p := photo
			s.Photo = &p
		}
		s.IsMe = s.ID == studentID
		students = append(students, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &ClassMembersResponse{
		ClassID:     resolvedClassID,
		ClassName:   className,
		SubjectName: subjectName,
		Teachers:    teachers,
		Students:    students,
	}, nil
}
