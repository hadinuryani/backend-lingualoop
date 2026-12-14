package attendance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	GetStudentContextByUserID(ctx context.Context, userID string) (studentID string, classID string, err error)
	GetTeacherIDByUserID(ctx context.Context, userID string) (string, error)
	FindSessionByQRToken(ctx context.Context, token string) (*AttendanceSession, error)
	FindSessionByID(ctx context.Context, sessionID string) (*AttendanceSession, error)
	IsStudentEnrolledInClass(ctx context.Context, studentID, classID string) (bool, error)
	UpsertAttendanceRecord(ctx context.Context, rec AttendanceRecord) error
	GetStudentMeetingRecords(ctx context.Context, studentID, classID, subjectID string) ([]StudentMeetingRecordDTO, error)
	GetStudentLeaveRequests(ctx context.Context, studentID string) ([]LeaveRequest, error)
	CreateLeaveRequest(ctx context.Context, req LeaveRequest) (*LeaveRequest, error)
	CheckTeacherClassAccess(ctx context.Context, teacherID, classID, subjectID string) (resolvedSubjectID string, academicYearID string, err error)
	GetNextMeetingNumber(ctx context.Context, classID, subjectID, academicYearID string) (int, error)
	CreateSession(ctx context.Context, s AttendanceSession) (*AttendanceSession, error)
	GetClassSessions(ctx context.Context, classID, subjectID string) ([]SessionDetailDTO, error)
	UpdateSessionActive(ctx context.Context, sessionID string, isActive bool) (bool, error)
	BatchUpdateSessionRecords(ctx context.Context, sessionID string, items []UpdateRecordItemInput) error
	GetClassEnrolledStudents(ctx context.Context, classID string) ([]SessionStudentRecordDTO, error)
	GetClassLeaveRequests(ctx context.Context, classID string) ([]LeaveRequest, error)
	FindLeaveRequestByID(ctx context.Context, leaveID string) (*LeaveRequest, error)
	ReviewLeaveRequest(ctx context.Context, leaveID, teacherID, status string) (*LeaveRequest, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetStudentContextByUserID(ctx context.Context, userID string) (string, string, error) {
	var studentID string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM students WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&studentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", ErrStudentNotFound
		}
		return "", "", fmt.Errorf("gagal mengambil ID siswa: %w", err)
	}

	var classID string
	err = r.db.QueryRowContext(ctx, `
		SELECT sc.class_id
		FROM student_classes sc
		JOIN academic_years ay ON ay.id = sc.academic_year_id
		WHERE sc.student_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL
		  AND ay.status = 'Aktif' AND ay.deleted_at IS NULL
		LIMIT 1
	`, studentID).Scan(&classID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", "", fmt.Errorf("gagal mengambil kelas aktif siswa: %w", err)
	}

	return studentID, classID, nil
}

func (r *repository) GetTeacherIDByUserID(ctx context.Context, userID string) (string, error) {
	var teacherID string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&teacherID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrTeacherNotFound
		}
		return "", fmt.Errorf("gagal mengambil ID guru: %w", err)
	}
	return teacherID, nil
}

func (r *repository) FindSessionByQRToken(ctx context.Context, token string) (*AttendanceSession, error) {
	return r.findSessionByCondition(ctx, "ats.qr_token = ?", token)
}

func (r *repository) FindSessionByID(ctx context.Context, sessionID string) (*AttendanceSession, error) {
	return r.findSessionByCondition(ctx, "ats.id = ?", sessionID)
}

func (r *repository) findSessionByCondition(ctx context.Context, where string, arg any) (*AttendanceSession, error) {
	query := fmt.Sprintf(`
		SELECT
			ats.id, ats.class_id, ats.subject_id,
			COALESCE(tsc.id, ''),
			s.name, ats.teacher_id,
			COALESCE(t.full_name, 'Guru Mapel'),
			COALESCE(NULLIF(tsc.classroom, ''), NULLIF(c.classroom, ''), 'Ruang Kelas'),
			ats.academic_year_id,
			ats.meeting_number, ats.title, DATE_FORMAT(ats.session_date, '%%Y-%%m-%%d'),
			ats.start_time, ats.end_time, ats.qr_token, ats.is_active,
			ats.latitude, ats.longitude, ats.radius_meters, ats.created_at
		FROM attendance_sessions ats
		JOIN subjects s ON s.id = ats.subject_id
		LEFT JOIN teachers t ON t.id = ats.teacher_id
		LEFT JOIN classes c ON c.id = ats.class_id
		LEFT JOIN teacher_subject_classes tsc ON tsc.class_id = ats.class_id
			AND tsc.subject_id = ats.subject_id
			AND tsc.academic_year_id = ats.academic_year_id
			AND tsc.deleted_at IS NULL
		WHERE %s AND ats.deleted_at IS NULL
		LIMIT 1
	`, where)

	var s AttendanceSession
	var latNull, lngNull sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&s.ID, &s.ClassID, &s.SubjectID,
		&s.SubjectClassID,
		&s.SubjectName, &s.TeacherID,
		&s.TeacherName, &s.Room,
		&s.AcademicYearID,
		&s.MeetingNumber, &s.Title, &s.SessionDate,
		&s.StartTime, &s.EndTime, &s.QRToken, &s.IsActive,
		&latNull, &lngNull, &s.RadiusMeters, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("gagal mengambil sesi absensi: %w", err)
	}

	if latNull.Valid {
		v := latNull.Float64
		s.Latitude = &v
	}
	if lngNull.Valid {
		v := lngNull.Float64
		s.Longitude = &v
	}

	return &s, nil
}

func (r *repository) IsStudentEnrolledInClass(ctx context.Context, studentID, classID string) (bool, error) {
	var exists int
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM student_classes
			WHERE student_id = ? AND class_id = ? AND is_active = 1 AND deleted_at IS NULL
			LIMIT 1
		)
	`, studentID, classID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("gagal memverifikasi keanggotaan kelas siswa: %w", err)
	}
	return exists == 1, nil
}

func (r *repository) UpsertAttendanceRecord(ctx context.Context, rec AttendanceRecord) error {
	if rec.ID == "" {
		rec.ID = uuid.New().String()
	}
	query := `
		INSERT INTO attendance_records (id, session_id, student_id, status, source, distance_meters, scanned_at, note, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			status = VALUES(status),
			source = VALUES(source),
			distance_meters = VALUES(distance_meters),
			scanned_at = VALUES(scanned_at),
			note = COALESCE(VALUES(note), note),
			deleted_at = NULL,
			updated_at = NOW()
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		rec.ID, rec.SessionID, rec.StudentID, rec.Status, rec.Source,
		rec.DistanceMeters, rec.ScannedAt, rec.Note,
	)
	if err != nil {
		return fmt.Errorf("gagal menyimpan catatan kehadiran: %w", err)
	}
	return nil
}

func (r *repository) GetStudentMeetingRecords(ctx context.Context, studentID, classID, subjectID string) ([]StudentMeetingRecordDTO, error) {
	query := `
		SELECT
			ats.id, ats.class_id, ats.subject_id, s.name,
			ats.meeting_number, ats.title,
			DATE_FORMAT(ats.session_date, '%d %b %Y'),
			CONCAT(ats.start_time, ' - ', ats.end_time),
			CASE
				WHEN ar.status IS NOT NULL THEN ar.status
				WHEN ats.is_active = 1 THEN 'PENDING'
				ELSE 'A'
			END as status,
			COALESCE(ar.note, ''),
			COALESCE(DATE_FORMAT(ar.scanned_at, '%H:%i'), ''),
			ats.is_active
		FROM attendance_sessions ats
		JOIN subjects s ON s.id = ats.subject_id
		LEFT JOIN attendance_records ar ON ar.session_id = ats.id AND ar.student_id = ? AND ar.deleted_at IS NULL
		WHERE ats.class_id = ? AND ats.deleted_at IS NULL
	`
	args := []any{studentID, classID}
	if subjectID != "" {
		query += ` AND ats.subject_id = ?`
		args = append(args, subjectID)
	}
	query += ` ORDER BY ats.session_date DESC, ats.meeting_number DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query riwayat kehadiran siswa: %w", err)
	}
	defer rows.Close()

	list := []StudentMeetingRecordDTO{}
	for rows.Next() {
		var item StudentMeetingRecordDTO
		if err := rows.Scan(
			&item.SessionID, &item.ClassID, &item.SubjectID, &item.SubjectName,
			&item.MeetingNumber, &item.MeetingTitle, &item.DateText, &item.TimeText, &item.Status,
			&item.Note, &item.ScannedAt, &item.IsActive,
		); err != nil {
			return nil, fmt.Errorf("gagal scan riwayat kehadiran: %w", err)
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *repository) GetStudentLeaveRequests(ctx context.Context, studentID string) ([]LeaveRequest, error) {
	query := `
		SELECT
			id, student_id, class_id, leave_type,
			DATE_FORMAT(start_date, '%Y-%m-%d'),
			DATE_FORMAT(end_date, '%Y-%m-%d'),
			reason, COALESCE(attachment_url, ''), COALESCE(attachment_name, ''),
			approval_status, COALESCE(reviewed_by, ''), reviewed_at, created_at
		FROM attendance_leave_requests
		WHERE student_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC
	`
	return r.scanLeaveRows(ctx, query, studentID)
}

func (r *repository) GetClassLeaveRequests(ctx context.Context, classID string) ([]LeaveRequest, error) {
	query := `
		SELECT
			lr.id, lr.student_id, lr.class_id, lr.leave_type,
			DATE_FORMAT(lr.start_date, '%Y-%m-%d'),
			DATE_FORMAT(lr.end_date, '%Y-%m-%d'),
			lr.reason, COALESCE(lr.attachment_url, ''), COALESCE(lr.attachment_name, ''),
			lr.approval_status, COALESCE(lr.reviewed_by, ''), lr.reviewed_at, lr.created_at,
			st.full_name
		FROM attendance_leave_requests lr
		JOIN students st ON st.id = lr.student_id
		WHERE lr.class_id = ? AND lr.deleted_at IS NULL
		ORDER BY lr.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal query pengajuan izin kelas: %w", err)
	}
	defer rows.Close()

	list := []LeaveRequest{}
	for rows.Next() {
		var item LeaveRequest
		var reviewedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.StudentID, &item.ClassID, &item.LeaveType,
			&item.StartDate, &item.EndDate, &item.Reason,
			&item.AttachmentURL, &item.AttachmentName, &item.ApprovalStatus,
			&item.ReviewedBy, &reviewedAt, &item.CreatedAt, &item.StudentName,
		); err != nil {
			return nil, fmt.Errorf("gagal scan pengajuan izin kelas: %w", err)
		}
		if reviewedAt.Valid {
			t := reviewedAt.Time
			item.ReviewedAt = &t
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *repository) scanLeaveRows(ctx context.Context, query string, arg any) ([]LeaveRequest, error) {
	rows, err := r.db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("gagal query pengajuan izin: %w", err)
	}
	defer rows.Close()

	list := []LeaveRequest{}
	for rows.Next() {
		var item LeaveRequest
		var reviewedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.StudentID, &item.ClassID, &item.LeaveType,
			&item.StartDate, &item.EndDate, &item.Reason,
			&item.AttachmentURL, &item.AttachmentName, &item.ApprovalStatus,
			&item.ReviewedBy, &reviewedAt, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal scan pengajuan izin: %w", err)
		}
		if reviewedAt.Valid {
			t := reviewedAt.Time
			item.ReviewedAt = &t
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *repository) CreateLeaveRequest(ctx context.Context, req LeaveRequest) (*LeaveRequest, error) {
	if req.ID == "" {
		req.ID = uuid.New().String()
	}
	query := `
		INSERT INTO attendance_leave_requests
			(id, student_id, class_id, leave_type, start_date, end_date, reason, attachment_url, attachment_name, approval_status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), 'PENDING', NOW(), NOW())
	`
	if _, err := r.db.ExecContext(
		ctx, query,
		req.ID, req.StudentID, req.ClassID, req.LeaveType,
		req.StartDate, req.EndDate, req.Reason, req.AttachmentURL, req.AttachmentName,
	); err != nil {
		return nil, fmt.Errorf("gagal menyimpan pengajuan izin: %w", err)
	}
	req.ApprovalStatus = "PENDING"
	req.CreatedAt = time.Now()
	return &req, nil
}

func (r *repository) CheckTeacherClassAccess(ctx context.Context, teacherID, classID, subjectID string) (string, string, error) {
	query := `
		SELECT tsc.subject_id, tsc.academic_year_id
		FROM teacher_subject_classes tsc
		JOIN academic_years ay ON ay.id = tsc.academic_year_id
		WHERE tsc.teacher_id = ? AND tsc.class_id = ? AND tsc.deleted_at IS NULL
		  AND ay.status = 'Aktif' AND ay.deleted_at IS NULL
	`
	args := []any{teacherID, classID}
	if subjectID != "" {
		query += ` AND tsc.subject_id = ?`
		args = append(args, subjectID)
	}
	query += ` LIMIT 1`

	var resolvedSubjectID, academicYearID string
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&resolvedSubjectID, &academicYearID)
	if err == nil {
		return resolvedSubjectID, academicYearID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", "", fmt.Errorf("gagal verifikasi akses kelas guru: %w", err)
	}

	// Fallback: cek apakah guru adalah wali kelas pada tahun ajaran aktif
	var ayID string
	err = r.db.QueryRowContext(ctx, `
		SELECT c.academic_year_id
		FROM classes c
		JOIN academic_years ay ON ay.id = c.academic_year_id
		WHERE c.id = ? AND c.homeroom_teacher_id = ? AND ay.status = 'Aktif' AND ay.deleted_at IS NULL AND c.deleted_at IS NULL
		LIMIT 1
	`, classID, teacherID).Scan(&ayID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", ErrTeacherUnauthorized
		}
		return "", "", fmt.Errorf("gagal verifikasi wali kelas: %w", err)
	}

	if subjectID == "" {
		_ = r.db.QueryRowContext(ctx, `
			SELECT subject_id FROM teacher_subject_classes
			WHERE class_id = ? AND academic_year_id = ? AND deleted_at IS NULL LIMIT 1
		`, classID, ayID).Scan(&subjectID)
	}
	if subjectID == "" {
		return "", "", ErrTeacherUnauthorized
	}

	return subjectID, ayID, nil
}

func (r *repository) GetNextMeetingNumber(ctx context.Context, classID, subjectID, academicYearID string) (int, error) {
	var maxNum int
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(meeting_number), 0)
		FROM attendance_sessions
		WHERE class_id = ? AND subject_id = ? AND academic_year_id = ? AND deleted_at IS NULL
	`, classID, subjectID, academicYearID).Scan(&maxNum)
	if err != nil {
		return 0, fmt.Errorf("gagal menghitung nomor pertemuan: %w", err)
	}
	return maxNum + 1, nil
}

func (r *repository) CreateSession(ctx context.Context, s AttendanceSession) (*AttendanceSession, error) {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	query := `
		INSERT INTO attendance_sessions
			(id, class_id, subject_id, teacher_id, academic_year_id, meeting_number, title, session_date, start_time, end_time, qr_token, is_active, latitude, longitude, radius_meters, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`
	if _, err := r.db.ExecContext(
		ctx, query,
		s.ID, s.ClassID, s.SubjectID, s.TeacherID, s.AcademicYearID,
		s.MeetingNumber, s.Title, s.SessionDate, s.StartTime, s.EndTime,
		s.QRToken, s.IsActive, s.Latitude, s.Longitude, s.RadiusMeters,
	); err != nil {
		return nil, fmt.Errorf("gagal membuat sesi absensi: %w", err)
	}
	return r.FindSessionByID(ctx, s.ID)
}

func (r *repository) GetClassSessions(ctx context.Context, classID, subjectID string) ([]SessionDetailDTO, error) {
	query := `
		SELECT
			ats.id, ats.class_id, ats.subject_id, s.name,
			ats.meeting_number, ats.title, DATE_FORMAT(ats.session_date, '%Y-%m-%d'),
			ats.start_time, ats.end_time, ats.qr_token, ats.is_active, ats.radius_meters
		FROM attendance_sessions ats
		JOIN subjects s ON s.id = ats.subject_id
		WHERE ats.class_id = ? AND ats.deleted_at IS NULL
	`
	args := []any{classID}
	if subjectID != "" {
		query += ` AND ats.subject_id = ?`
		args = append(args, subjectID)
	}
	query += ` ORDER BY ats.meeting_number ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar sesi absensi: %w", err)
	}
	defer rows.Close()

	sessions := []SessionDetailDTO{}
	for rows.Next() {
		var sd SessionDetailDTO
		if err := rows.Scan(
			&sd.ID, &sd.ClassID, &sd.SubjectID, &sd.SubjectName,
			&sd.MeetingNumber, &sd.Title, &sd.SessionDate,
			&sd.StartTime, &sd.EndTime, &sd.QRToken, &sd.IsActive, &sd.RadiusMeters,
		); err != nil {
			return nil, fmt.Errorf("gagal scan sesi absensi: %w", err)
		}
		sd.Records = []SessionStudentRecordDTO{}
		sessions = append(sessions, sd)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(sessions) == 0 {
		return sessions, nil
	}

	enrolled, err := r.GetClassEnrolledStudents(ctx, classID)
	if err != nil {
		return nil, err
	}

	recQuery := `
		SELECT ar.session_id, ar.student_id, ar.status, ar.source, ar.distance_meters, DATE_FORMAT(ar.scanned_at, '%H:%i'), COALESCE(ar.note, '')
		FROM attendance_records ar
		JOIN attendance_sessions ats ON ats.id = ar.session_id
		WHERE ats.class_id = ? AND ats.deleted_at IS NULL AND ar.deleted_at IS NULL
	`
	recArgs := []any{classID}
	if subjectID != "" {
		recQuery += ` AND ats.subject_id = ?`
		recArgs = append(recArgs, subjectID)
	}
	recRows, err := r.db.QueryContext(ctx, recQuery, recArgs...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil catatan absensi kelas: %w", err)
	}
	defer recRows.Close()

	recMap := make(map[string]map[string]SessionStudentRecordDTO)
	for recRows.Next() {
		var sessID, stdID, status, source, note string
		var dist sql.NullFloat64
		var scanned sql.NullString
		if err := recRows.Scan(&sessID, &stdID, &status, &source, &dist, &scanned, &note); err != nil {
			return nil, fmt.Errorf("gagal scan catatan absensi: %w", err)
		}
		if recMap[sessID] == nil {
			recMap[sessID] = make(map[string]SessionStudentRecordDTO)
		}
		entry := SessionStudentRecordDTO{
			StudentID: stdID,
			Status:    status,
			Source:    source,
			Note:      note,
		}
		if dist.Valid {
			d := dist.Float64
			entry.DistanceMeters = &d
		}
		if scanned.Valid {
			entry.ScannedAt = scanned.String
		}
		recMap[sessID][stdID] = entry
	}
	if err := recRows.Err(); err != nil {
		return nil, err
	}

	for i := range sessions {
		sessID := sessions[i].ID
		for _, std := range enrolled {
			row := SessionStudentRecordDTO{
				StudentID:   std.StudentID,
				StudentName: std.StudentName,
				NIS:         std.NIS,
				Status:      "A",
				Source:      "MANUAL",
			}
			if saved, ok := recMap[sessID][std.StudentID]; ok {
				row.Status = saved.Status
				row.Source = saved.Source
				row.DistanceMeters = saved.DistanceMeters
				row.ScannedAt = saved.ScannedAt
				row.Note = saved.Note
			}
			sessions[i].Records = append(sessions[i].Records, row)
		}
	}

	return sessions, nil
}

func (r *repository) GetClassEnrolledStudents(ctx context.Context, classID string) ([]SessionStudentRecordDTO, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.full_name, s.nis
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id
		WHERE sc.class_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
		ORDER BY s.full_name ASC
	`, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar siswa kelas: %w", err)
	}
	defer rows.Close()

	list := []SessionStudentRecordDTO{}
	for rows.Next() {
		var s SessionStudentRecordDTO
		if err := rows.Scan(&s.StudentID, &s.StudentName, &s.NIS); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *repository) UpdateSessionActive(ctx context.Context, sessionID string, isActive bool) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE attendance_sessions SET is_active = ?, updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`, isActive, sessionID)
	if err != nil {
		return false, fmt.Errorf("gagal memperbarui status aktif sesi absensi: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return false, ErrSessionNotFound
	}
	return isActive, nil
}

func (r *repository) BatchUpdateSessionRecords(ctx context.Context, sessionID string, items []UpdateRecordItemInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi update absensi: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO attendance_records (id, session_id, student_id, status, source, note, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'MANUAL', NULLIF(?, ''), NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			status = VALUES(status),
			source = 'MANUAL',
			note = COALESCE(VALUES(note), note),
			deleted_at = NULL,
			updated_at = NOW()
	`
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, query, uuid.New().String(), sessionID, item.StudentID, item.Status, item.Note); err != nil {
			return fmt.Errorf("gagal menyimpan absensi siswa %s: %w", item.StudentID, err)
		}
	}

	return tx.Commit()
}

func (r *repository) FindLeaveRequestByID(ctx context.Context, leaveID string) (*LeaveRequest, error) {
	items, err := r.scanLeaveRows(ctx, `
		SELECT
			id, student_id, class_id, leave_type,
			DATE_FORMAT(start_date, '%Y-%m-%d'),
			DATE_FORMAT(end_date, '%Y-%m-%d'),
			reason, COALESCE(attachment_url, ''), COALESCE(attachment_name, ''),
			approval_status, COALESCE(reviewed_by, ''), reviewed_at, created_at
		FROM attendance_leave_requests
		WHERE id = ? AND deleted_at IS NULL
		LIMIT 1
	`, leaveID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrLeaveRequestNotFound
	}
	return &items[0], nil
}

func (r *repository) ReviewLeaveRequest(ctx context.Context, leaveID, teacherID, status string) (*LeaveRequest, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE attendance_leave_requests
		SET approval_status = ?, reviewed_by = ?, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`, status, teacherID, leaveID)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui status pengajuan izin: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, ErrLeaveRequestNotFound
	}

	return r.FindLeaveRequestByID(ctx, leaveID)
}
