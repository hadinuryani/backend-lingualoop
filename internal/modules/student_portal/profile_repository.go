package student_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (r *repository) GetProfileByUserID(ctx context.Context, userID string) (*StudentProfileDTO, error) {
	query := `
		SELECT
			st.id, st.user_id, COALESCE(st.photo, ''), st.nis, st.full_name,
			COALESCE(st.gender, 'L'), COALESCE(st.birth_place, ''), COALESCE(DATE_FORMAT(st.birth_date, '%Y-%m-%d'), ''),
			COALESCE(st.phone, ''), COALESCE(st.address_region, ''), COALESCE(st.address_detail, ''),
			st.status, u.email, u.username,
			COALESCE(NULLIF(st.class_level, ''), c.level_id, ''),
			COALESCE(c.class_name, '-'), COALESCE(m.name, 'Umum'),
			COALESCE(ay.year, ''),
			CASE
				WHEN ay.id IS NULL THEN ''
				WHEN ay.sem_genap_status IN ('Aktif', 'Masa Penilaian', 'Siap Ditutup', 'Terkunci') THEN 'Genap'
				ELSE 'Ganjil'
			END,
			COALESCE(ht.full_name, '-')
		FROM students st
		JOIN users u ON u.id = st.user_id
		LEFT JOIN student_classes sc ON sc.student_id = st.id AND sc.is_active = 1 AND sc.deleted_at IS NULL
		LEFT JOIN classes c ON c.id = sc.class_id AND c.deleted_at IS NULL
		LEFT JOIN academic_years ay ON ay.id = COALESCE(sc.academic_year_id, c.academic_year_id) AND ay.deleted_at IS NULL
		LEFT JOIN teachers ht ON ht.id = c.homeroom_teacher_id AND ht.deleted_at IS NULL
		LEFT JOIN majors m ON m.id = COALESCE(c.major_id, st.major_id)
		WHERE st.user_id = ? AND st.deleted_at IS NULL AND u.deleted_at IS NULL
		LIMIT 1
	`

	var p StudentProfileDTO
	var photo sql.NullString
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&p.ID, &p.UserID, &photo, &p.NIS, &p.FullName,
		&p.Gender, &p.BirthPlace, &p.BirthDate,
		&p.Phone, &p.AddressRegion, &p.AddressDetail,
		&p.Status, &p.Email, &p.Username,
		&p.ClassLevel, &p.ClassName, &p.MajorName,
		&p.AcademicYear, &p.Semester, &p.HomeroomTeacher,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, fmt.Errorf("gagal mengambil profil siswa: %w", err)
	}

	if photo.Valid && photo.String != "" {
		p.Photo = &photo.String
	}

	return &p, nil
}

func (r *repository) UpdateProfileByUserID(ctx context.Context, userID string, req UpdateStudentProfileRequest) (*StudentProfileDTO, error) {
	var res sql.Result
	var err error

	if req.Photo != nil {
		res, err = r.db.ExecContext(ctx, `
			UPDATE students
			SET photo = NULLIF(?, ''),
			    phone = ?,
			    birth_place = ?,
			    birth_date = NULLIF(?, ''),
			    address_region = ?,
			    address_detail = ?,
			    updated_at = NOW()
			WHERE user_id = ? AND deleted_at IS NULL
		`, *req.Photo, req.Phone, req.BirthPlace, req.BirthDate, req.AddressRegion, req.AddressDetail, userID)
	} else {
		res, err = r.db.ExecContext(ctx, `
			UPDATE students
			SET phone = ?,
			    birth_place = ?,
			    birth_date = NULLIF(?, ''),
			    address_region = ?,
			    address_detail = ?,
			    updated_at = NOW()
			WHERE user_id = ? AND deleted_at IS NULL
		`, req.Phone, req.BirthPlace, req.BirthDate, req.AddressRegion, req.AddressDetail, userID)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui profil siswa: %w", err)
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		if _, err := r.GetStudentIDByUserID(ctx, userID); err != nil {
			return nil, err
		}
	}

	return r.GetProfileByUserID(ctx, userID)
}

func (r *repository) GetPasswordHashByUserID(ctx context.Context, userID string) (string, error) {
	var passwordHash string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT password_hash FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrStudentNotFound
		}
		return "", fmt.Errorf("gagal mengambil password hash siswa: %w", err)
	}
	return passwordHash, nil
}

func (r *repository) ChangePassword(ctx context.Context, userID, newPasswordHash string) error {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE users SET password_hash = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`,
		newPasswordHash, userID,
	)
	if err != nil {
		return fmt.Errorf("gagal memperbarui kata sandi: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrStudentNotFound
	}
	return nil
}
