package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"backend-lingualoop/pkg/security"
	"github.com/google/uuid"
)

type demoStudentSeed struct {
	Email    string
	Username string
	FullName string
	NIS      string
	Gender   string
	ClassKey string // "XI IPA 1" or "XI IPA 2"
}

type demoTeacherSeed struct {
	Email    string
	Username string
	FullName string
	NIP      string
	Gender   string
}

// SeedDemoData menyuntikkan data uji coba lintas modul yang konsisten antara Guru, Admin, dan Siswa:
// - @teacher (Guru LinguaLoop) sebagai guru mapel Biologi (XI IPA 1 & XI IPA 2) + Wali Kelas XI IPA 1
// - Guru pendamping untuk Kimia, Matematika, dan Bahasa Inggris di XI IPA 1
// - @student (Siswa LinguaLoop) + teman sekelas di XI IPA 1 & XI IPA 2
// - Jadwal tanpa bentrok, pengumuman + polling + komentar, materi, tugas/kuis + soal + nilai + rapor,
//   bank soal guru, catatan wali kelas, serta 1 kelas arsip (2025/2026).
func SeedDemoData(ctx context.Context, db *sql.DB) error {
	slog.Info("Memulai injeksi data simulasi lintas modul (konsisten Guru & Siswa)...")

	if err := SeedDefaultTestUsers(ctx, db); err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi demo seed: %w", err)
	}
	defer tx.Rollback()

	// 1. Ambil akun @teacher (Guru LinguaLoop)
	var teacherID, teacherUserID string
	err = tx.QueryRowContext(ctx, `
		SELECT t.id, u.id
		FROM teachers t
		JOIN users u ON u.id = t.user_id
		WHERE (u.username = 'teacher' OR u.email = 'teacher@lingualoop.com')
		  AND t.deleted_at IS NULL AND u.deleted_at IS NULL
		LIMIT 1
	`).Scan(&teacherID, &teacherUserID)
	if err != nil {
		return fmt.Errorf("akun @teacher tidak ditemukan: %w", err)
	}

	// 2. Pastikan Tahun Akademik Aktif (2026/2027) dan Arsip (2025/2026) tersedia
	academicYearID, err := ensureActiveAcademicYear(ctx, tx)
	if err != nil {
		return err
	}
	archivedYearID, err := ensureArchivedAcademicYear(ctx, tx)
	if err != nil {
		return err
	}

	// 3. Pastikan Jurusan IPA tersedia
	ipaMajorID, err := ensureMajor(ctx, tx, "IPA", "Ilmu Pengetahuan Alam", "Program peminatan sains dan biologi")
	if err != nil {
		return err
	}

	// 4. Pastikan Mata Pelajaran tersedia
	bioSubjectID, err := ensureSubject(ctx, tx, "BIO-11", "Biologi", "Biologi sel, jaringan, dan sistem organ tingkat XI", &ipaMajorID, "lvl-11")
	if err != nil {
		return err
	}
	kimSubjectID, err := ensureSubject(ctx, tx, "KIM-11", "Kimia", "Struktur atom, laju reaksi, dan larutan", &ipaMajorID, "lvl-11")
	if err != nil {
		return err
	}
	matSubjectID, err := ensureSubject(ctx, tx, "MAT-11", "Matematika", "Matriks, transformasi geometri, dan kalkulus dasar", &ipaMajorID, "lvl-11")
	if err != nil {
		return err
	}
	ingSubjectID, err := ensureSubject(ctx, tx, "ING-11", "Bahasa Inggris", "Academic English & Presentation", nil, "lvl-11")
	if err != nil {
		return err
	}
	bio10SubjectID, err := ensureSubject(ctx, tx, "BIO-10", "Biologi X", "Keanekaragaman hayati dan ekosistem tingkat X", &ipaMajorID, "lvl-10")
	if err != nil {
		return err
	}

	// 5. Pastikan guru pendamping untuk mapel non-Biologi di XI IPA 1
	kimTeacherID, _, err := ensureDemoTeacher(ctx, tx, demoTeacherSeed{
		Email: "ratna.kimia@lingualoop.com", Username: "ratnakimia",
		FullName: "Ratna Dewi, S.Pd.", NIP: "T-10002", Gender: "P",
	})
	if err != nil {
		return err
	}
	matTeacherID, _, err := ensureDemoTeacher(ctx, tx, demoTeacherSeed{
		Email: "budi.mat@lingualoop.com", Username: "budimat",
		FullName: "Budi Hartono, M.Pd.", NIP: "T-10003", Gender: "L",
	})
	if err != nil {
		return err
	}
	ingTeacherID, _, err := ensureDemoTeacher(ctx, tx, demoTeacherSeed{
		Email: "siti.eng@lingualoop.com", Username: "sitieng",
		FullName: "Siti Aminah, S.Pd.", NIP: "T-10004", Gender: "P",
	})
	if err != nil {
		return err
	}

	// 6. Pastikan Kelas Aktif (XI IPA 1, XI IPA 2) dan Kelas Arsip (X IPA 1) tersedia
	class1ID, err := ensureClass(ctx, tx, academicYearID, ipaMajorID, "lvl-11", 11, 1, "XI IPA 1", "Lab Biologi", 36, &teacherID, true)
	if err != nil {
		return err
	}
	class2ID, err := ensureClass(ctx, tx, academicYearID, ipaMajorID, "lvl-11", 11, 2, "XI IPA 2", "R. 203", 36, &kimTeacherID, true)
	if err != nil {
		return err
	}
	archivedClassID, err := ensureClass(ctx, tx, archivedYearID, ipaMajorID, "lvl-10", 10, 1, "X IPA 1", "Lab Biologi", 36, &teacherID, false)
	if err != nil {
		return err
	}

	// 7. Penugasan Guru <-> Mapel <-> Kelas
	assignmentsTSC := []struct {
		TeacherID string
		SubjectID string
		ClassID   string
		YearID    string
		Room      string
	}{
		{teacherID, bioSubjectID, class1ID, academicYearID, "Lab Biologi"},
		{teacherID, bioSubjectID, class2ID, academicYearID, "R. 203"},
		{kimTeacherID, kimSubjectID, class1ID, academicYearID, "Lab Kimia"},
		{matTeacherID, matSubjectID, class1ID, academicYearID, "R. 201"},
		{ingTeacherID, ingSubjectID, class1ID, academicYearID, "R. 102"},
		{teacherID, bio10SubjectID, archivedClassID, archivedYearID, "Lab Biologi"},
	}
	for _, item := range assignmentsTSC {
		if err := ensureTeacherSubjectClass(ctx, tx, item.TeacherID, item.SubjectID, item.ClassID, item.YearID, item.Room); err != nil {
			return err
		}
	}

	// 8. Jadwal Mingguan Tanpa Bentrok
	_, _ = tx.ExecContext(ctx, `
		INSERT IGNORE INTO schedule_configs (id, periods_per_day, period_duration, start_time, break_after_periods, break_durations, active_days)
		VALUES (1, 10, 45, '07:00', '[3,6]', '[15,15]', '["Senin","Selasa","Rabu","Kamis","Jumat"]')
	`)
	scheduleSlots := []struct {
		ClassID   string
		SubjectID string
		TeacherID string
		Day       string
		Period    int
	}{
		// XI IPA 1 (Senin-Jumat penuh & konsisten untuk @student)
		{class1ID, bioSubjectID, teacherID, "Senin", 1},
		{class1ID, bioSubjectID, teacherID, "Senin", 2},
		{class1ID, matSubjectID, matTeacherID, "Senin", 3},
		{class1ID, kimSubjectID, kimTeacherID, "Selasa", 1},
		{class1ID, kimSubjectID, kimTeacherID, "Selasa", 4},
		{class1ID, ingSubjectID, ingTeacherID, "Rabu", 1},
		{class1ID, ingSubjectID, ingTeacherID, "Rabu", 2},
		{class1ID, bioSubjectID, teacherID, "Rabu", 3},
		{class1ID, kimSubjectID, kimTeacherID, "Kamis", 2},
		{class1ID, matSubjectID, matTeacherID, "Jumat", 1},
		{class1ID, ingSubjectID, ingTeacherID, "Jumat", 2},
		// XI IPA 2 (tidak bentrok dengan slot Guru LinguaLoop di XI IPA 1)
		{class2ID, bioSubjectID, teacherID, "Selasa", 2},
		{class2ID, bioSubjectID, teacherID, "Selasa", 3},
		{class2ID, bioSubjectID, teacherID, "Kamis", 1},
	}
	for _, slot := range scheduleSlots {
		if err := ensureScheduleSlot(ctx, tx, academicYearID, slot.ClassID, slot.SubjectID, slot.TeacherID, slot.Day, slot.Period); err != nil {
			return err
		}
	}

	// 9. Enroll @student (Siswa LinguaLoop) + 11 siswa uji coba ke XI IPA 1 & XI IPA 2
	defaultStudentID, defaultStudentUserID, err := ensureDefaultStudentInClass(ctx, tx, academicYearID, class1ID, ipaMajorID)
	if err != nil {
		return err
	}

	demoStudents := []demoStudentSeed{
		{Email: "ahmad.fauzi@lingualoop.com", Username: "ahmadfauzi", FullName: "Ahmad Fauzi", NIS: "20261101", Gender: "L", ClassKey: "XI IPA 1"},
		{Email: "siti.rahma@lingualoop.com", Username: "sitirahma", FullName: "Siti Rahmawati", NIS: "20261102", Gender: "P", ClassKey: "XI IPA 1"},
		{Email: "budi.pratama@lingualoop.com", Username: "budipratama", FullName: "Budi Pratama", NIS: "20261103", Gender: "L", ClassKey: "XI IPA 1"},
		{Email: "nadia.kusuma@lingualoop.com", Username: "nadiakusuma", FullName: "Nadia Kusuma", NIS: "20261104", Gender: "P", ClassKey: "XI IPA 1"},
		{Email: "raka.wijaya@lingualoop.com", Username: "rakawijaya", FullName: "Raka Wijaya", NIS: "20261105", Gender: "L", ClassKey: "XI IPA 1"},
		{Email: "dewi.lestari@lingualoop.com", Username: "dewilestari", FullName: "Dewi Lestari", NIS: "20261106", Gender: "P", ClassKey: "XI IPA 1"},
		{Email: "fajar.hidayat@lingualoop.com", Username: "fajarhidayat", FullName: "Fajar Hidayat", NIS: "20261107", Gender: "L", ClassKey: "XI IPA 1"},
		{Email: "citra.kirana@lingualoop.com", Username: "citrakirana", FullName: "Citra Kirana", NIS: "20261108", Gender: "P", ClassKey: "XI IPA 2"},
		{Email: "dimas.saputra@lingualoop.com", Username: "dimassaputra", FullName: "Dimas Saputra", NIS: "20261109", Gender: "L", ClassKey: "XI IPA 2"},
		{Email: "eka.putri@lingualoop.com", Username: "ekaputri", FullName: "Eka Putri", NIS: "20261110", Gender: "P", ClassKey: "XI IPA 2"},
		{Email: "galih.permana@lingualoop.com", Username: "galihpermana", FullName: "Galih Permana", NIS: "20261111", Gender: "L", ClassKey: "XI IPA 2"},
	}

	class1StudentIDs := []string{}
	if defaultStudentID != "" {
		class1StudentIDs = append(class1StudentIDs, defaultStudentID)
		// Daftarkan @student di riwayat kelas arsip X IPA 1 juga agar rapor/arsip konsisten
		_ = ensureStudentInClass(ctx, tx, defaultStudentID, archivedClassID, archivedYearID, false)
	}
	for _, s := range demoStudents {
		targetClassID := class1ID
		if s.ClassKey == "XI IPA 2" {
			targetClassID = class2ID
		}
		sid, err := ensureDemoStudent(ctx, tx, s, academicYearID, targetClassID, ipaMajorID)
		if err != nil {
			return err
		}
		if s.ClassKey == "XI IPA 1" {
			class1StudentIDs = append(class1StudentIDs, sid)
			_ = ensureStudentInClass(ctx, tx, sid, archivedClassID, archivedYearID, false)
		}
	}

	// 10. Pengumuman, Polling, Vote & Komentar di XI IPA 1
	if err := ensureDemoAnnouncements(ctx, tx, class1ID, teacherUserID, defaultStudentUserID); err != nil {
		return err
	}

	// 11. Materi Lintas Mapel (Biologi, Kimia, Matematika)
	if err := ensureDemoMaterials(ctx, tx, teacherID, bioSubjectID, kimTeacherID, kimSubjectID, matTeacherID, matSubjectID, academicYearID, class1ID, class2ID); err != nil {
		return err
	}

	// 12. Tugas, Kuis, Soal, Jawaban Siswa, Komentar & Kelas Arsip
	if err := ensureDemoAssignmentsAndGrades(
		ctx, tx,
		teacherID, teacherUserID, bioSubjectID,
		kimTeacherID, kimSubjectID,
		matTeacherID, matSubjectID,
		ingTeacherID, ingSubjectID,
		bio10SubjectID,
		academicYearID, archivedYearID,
		class1ID, class2ID, archivedClassID,
		class1StudentIDs, defaultStudentUserID,
	); err != nil {
		return err
	}

	// 13. Komponen Nilai, Nilai Akhir (Rapor), dan Catatan Wali Kelas
	if err := ensureGradeComponentsAndFinalGrades(
		ctx, tx,
		teacherID, kimTeacherID, matTeacherID, ingTeacherID,
		bioSubjectID, kimSubjectID, matSubjectID, ingSubjectID,
		academicYearID, class1ID, class1StudentIDs,
	); err != nil {
		return err
	}

	// 14. Bank Soal Biologi untuk @teacher
	if err := ensureQuestionBank(ctx, tx, teacherID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal commit transaksi demo seed: %w", err)
	}

	slog.Info("Data simulasi lintas modul berhasil disuntikkan!",
		"teacher", "teacher@lingualoop.com (Biologi • Wali Kelas XI IPA 1)",
		"student", "student@lingualoop.com (Siswa XI IPA 1)",
		"xi_ipa_1_students", len(class1StudentIDs),
	)
	return nil
}

func ensureActiveAcademicYear(ctx context.Context, tx *sql.Tx) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM academic_years WHERE status = 'Aktif' AND deleted_at IS NULL LIMIT 1
	`).Scan(&id)
	if err == nil {
		return id, nil
	}

	err = tx.QueryRowContext(ctx, `
		SELECT id FROM academic_years WHERE year = '2026/2027' AND deleted_at IS NULL LIMIT 1
	`).Scan(&id)
	if err == nil {
		_, _ = tx.ExecContext(ctx, `UPDATE academic_years SET status = 'Aktif', sem_ganjil_status = 'Aktif' WHERE id = ?`, id)
		return id, nil
	}

	id = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO academic_years (
			id, year, start_date, end_date, status,
			sem_ganjil_start_date, sem_ganjil_end_kbm, sem_ganjil_end_assessment, sem_ganjil_status,
			sem_genap_start_date, sem_genap_end_kbm, sem_genap_end_assessment, sem_genap_status
		) VALUES (?, '2026/2027', '2026-07-13', '2027-06-18', 'Aktif',
			'2026-07-13', '2026-12-04', '2026-12-18', 'Aktif',
			'2027-01-04', '2027-06-04', '2027-06-18', 'Belum Aktif')
	`, id)
	if err != nil {
		return "", fmt.Errorf("gagal membuat tahun akademik aktif: %w", err)
	}
	return id, nil
}

func ensureArchivedAcademicYear(ctx context.Context, tx *sql.Tx) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM academic_years WHERE year = '2025/2026' AND deleted_at IS NULL LIMIT 1
	`).Scan(&id)
	if err == nil {
		return id, nil
	}

	id = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO academic_years (
			id, year, start_date, end_date, status,
			sem_ganjil_start_date, sem_ganjil_end_kbm, sem_ganjil_end_assessment, sem_ganjil_status,
			sem_genap_start_date, sem_genap_end_kbm, sem_genap_end_assessment, sem_genap_status
		) VALUES (?, '2025/2026', '2025-07-14', '2026-06-19', 'Selesai',
			'2025-07-14', '2025-12-05', '2025-12-19', 'Terkunci',
			'2026-01-05', '2026-06-05', '2026-06-19', 'Terkunci')
	`, id)
	if err != nil {
		return "", fmt.Errorf("gagal membuat tahun akademik arsip: %w", err)
	}
	return id, nil
}

func ensureMajor(ctx context.Context, tx *sql.Tx, code, name, desc string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM majors WHERE (code = ? OR name = ?) AND deleted_at IS NULL LIMIT 1
	`, code, name).Scan(&id)
	if err == nil {
		return id, nil
	}

	id = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO majors (id, code, name, description) VALUES (?, ?, ?, ?)
	`, id, code, name, desc)
	if err != nil {
		return "", fmt.Errorf("gagal membuat jurusan %s: %w", code, err)
	}
	return id, nil
}

func ensureSubject(ctx context.Context, tx *sql.Tx, code, name, desc string, majorID *string, levelID string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM subjects WHERE (code = ? OR name = ?) AND deleted_at IS NULL LIMIT 1
	`, code, name).Scan(&id)
	if err == nil {
		return id, nil
	}

	id = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO subjects (id, code, name, description, major_id, level_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, code, name, desc, majorID, levelID)
	if err != nil {
		return "", fmt.Errorf("gagal membuat mapel %s: %w", name, err)
	}
	return id, nil
}

func ensureDemoTeacher(ctx context.Context, tx *sql.Tx, t demoTeacherSeed) (string, string, error) {
	var teacherID, userID string
	err := tx.QueryRowContext(ctx, `
		SELECT t.id, u.id FROM teachers t
		JOIN users u ON u.id = t.user_id
		WHERE (u.email = ? OR t.nip = ?) AND t.deleted_at IS NULL
		LIMIT 1
	`, t.Email, t.NIP).Scan(&teacherID, &userID)
	if err == nil {
		return teacherID, userID, nil
	}

	hashedPassword, _ := security.HashPassword("teacher123")
	userID = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO users (id, email, username, password_hash, full_name, role, is_active)
		VALUES (?, ?, ?, ?, ?, 'teacher', 1)
	`, userID, t.Email, t.Username, hashedPassword, t.FullName)
	if err != nil {
		return "", "", fmt.Errorf("gagal insert user guru %s: %w", t.FullName, err)
	}

	teacherID = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO teachers (id, user_id, nip, full_name, gender, status)
		VALUES (?, ?, ?, ?, ?, 'ACTIVE')
	`, teacherID, userID, t.NIP, t.FullName, t.Gender)
	if err != nil {
		return "", "", fmt.Errorf("gagal insert profil guru %s: %w", t.FullName, err)
	}
	return teacherID, userID, nil
}

func ensureClass(ctx context.Context, tx *sql.Tx, academicYearID, majorID, levelID string, gradeLevel, classNum int, className, classroom string, capacity int, homeroomTeacherID *string, isActive bool) (string, error) {
	var id string
	var existingHomeroom sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT id, homeroom_teacher_id FROM classes
		WHERE class_name = ? AND academic_year_id = ? AND deleted_at IS NULL
		LIMIT 1
	`, className, academicYearID).Scan(&id, &existingHomeroom)
	if err == nil {
		if !existingHomeroom.Valid && homeroomTeacherID != nil {
			_, _ = tx.ExecContext(ctx, `UPDATE classes SET homeroom_teacher_id = ? WHERE id = ?`, *homeroomTeacherID, id)
		}
		return id, nil
	}

	id = uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO classes (
			id, academic_year_id, major_id, level_id, class_name, classroom,
			capacity, homeroom_teacher_id, is_active, grade_level, class_number
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, academicYearID, majorID, levelID, className, classroom, capacity, homeroomTeacherID, isActive, gradeLevel, classNum)
	if err != nil {
		return "", fmt.Errorf("gagal membuat kelas %s: %w", className, err)
	}
	return id, nil
}

func ensureTeacherSubjectClass(ctx context.Context, tx *sql.Tx, teacherID, subjectID, classID, academicYearID, classroom string) error {
	var existingID string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM teacher_subject_classes
		WHERE subject_id = ? AND class_id = ? AND academic_year_id = ?
		LIMIT 1
	`, subjectID, classID, academicYearID).Scan(&existingID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE teacher_subject_classes
			SET teacher_id = ?, classroom = ?, status = 'Aktif', deleted_at = NULL
			WHERE id = ?
		`, teacherID, classroom, existingID)
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO teacher_subject_classes (id, teacher_id, subject_id, class_id, academic_year_id, classroom, status)
		VALUES (?, ?, ?, ?, ?, ?, 'Aktif')
	`, uuid.New().String(), teacherID, subjectID, classID, academicYearID, classroom)
	if err != nil {
		return fmt.Errorf("gagal assign guru ke kelas: %w", err)
	}
	return nil
}

func ensureScheduleSlot(ctx context.Context, tx *sql.Tx, academicYearID, classID, subjectID, teacherID, day string, period int) error {
	var existingID string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM schedules
		WHERE academic_year_id = ? AND class_id = ? AND day = ? AND period = ?
		LIMIT 1
	`, academicYearID, classID, day, period).Scan(&existingID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE schedules SET subject_id = ?, teacher_id = ?, deleted_at = NULL WHERE id = ?
		`, subjectID, teacherID, existingID)
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO schedules (id, academic_year_id, class_id, subject_id, teacher_id, day, period)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, uuid.New().String(), academicYearID, classID, subjectID, teacherID, day, period)
	if err != nil {
		return fmt.Errorf("gagal membuat jadwal (%s jam %d): %w", day, period, err)
	}
	return nil
}

func ensureStudentInClass(ctx context.Context, tx *sql.Tx, studentID, classID, academicYearID string, isActive bool) error {
	var scID string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM student_classes WHERE student_id = ? AND academic_year_id = ? LIMIT 1
	`, studentID, academicYearID).Scan(&scID)
	if err == nil {
		return nil
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO student_classes (id, student_id, class_id, academic_year_id, is_active)
		VALUES (?, ?, ?, ?, ?)
	`, uuid.New().String(), studentID, classID, academicYearID, isActive)
	return err
}

func ensureDefaultStudentInClass(ctx context.Context, tx *sql.Tx, academicYearID, classID, majorID string) (string, string, error) {
	var studentID, userID string
	err := tx.QueryRowContext(ctx, `
		SELECT s.id, u.id FROM students s
		JOIN users u ON u.id = s.user_id
		WHERE (u.username = 'student' OR u.email = 'student@lingualoop.com')
		  AND s.deleted_at IS NULL AND u.deleted_at IS NULL
		LIMIT 1
	`).Scan(&studentID, &userID)
	if err != nil {
		return "", "", nil
	}

	_, _ = tx.ExecContext(ctx, `
		UPDATE students SET major_id = COALESCE(major_id, ?), class_level = COALESCE(class_level, 'lvl-11') WHERE id = ?
	`, majorID, studentID)

	if err := ensureStudentInClass(ctx, tx, studentID, classID, academicYearID, true); err != nil {
		return "", "", fmt.Errorf("gagal mendaftarkan @student ke kelas: %w", err)
	}
	return studentID, userID, nil
}

func ensureDemoStudent(ctx context.Context, tx *sql.Tx, s demoStudentSeed, academicYearID, classID, majorID string) (string, error) {
	var studentID string
	err := tx.QueryRowContext(ctx, `
		SELECT s.id FROM students s
		JOIN users u ON u.id = s.user_id
		WHERE (u.email = ? OR s.nis = ?) AND s.deleted_at IS NULL
		LIMIT 1
	`, s.Email, s.NIS).Scan(&studentID)
	if err != nil {
		hashedPassword, _ := security.HashPassword("student123")
		userID := uuid.New().String()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO users (id, email, username, password_hash, full_name, role, is_active)
			VALUES (?, ?, ?, ?, ?, 'student', 1)
		`, userID, s.Email, s.Username, hashedPassword, s.FullName)
		if err != nil {
			return "", fmt.Errorf("gagal insert user siswa %s: %w", s.FullName, err)
		}

		studentID = uuid.New().String()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO students (id, user_id, nis, full_name, gender, major_id, class_level, status)
			VALUES (?, ?, ?, ?, ?, ?, 'lvl-11', 'ACTIVE')
		`, studentID, userID, s.NIS, s.FullName, s.Gender, majorID)
		if err != nil {
			return "", fmt.Errorf("gagal insert profil siswa %s: %w", s.FullName, err)
		}
	}

	if err := ensureStudentInClass(ctx, tx, studentID, classID, academicYearID, true); err != nil {
		return "", fmt.Errorf("gagal enroll siswa %s ke kelas: %w", s.FullName, err)
	}

	return studentID, nil
}

func ensureDemoAnnouncements(ctx context.Context, tx *sql.Tx, classID, teacherUserID, studentUserID string) error {
	var count int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM class_announcements WHERE class_id = ? AND deleted_at IS NULL
	`, classID).Scan(&count)
	if count > 0 {
		return nil
	}

	ann1ID := uuid.New().String()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO class_announcements (id, class_id, author_user_id, content, is_pinned)
		VALUES (?, ?, ?, ?, 1)
	`, ann1ID, classID, teacherUserID, "Selamat datang di kelas Biologi XI IPA 1! Minggu depan kita akan mengadakan praktikum pengamatan sel epidermis bawang merah di Lab Biologi. Jangan lupa bawa jas lab ya.")
	if err != nil {
		return fmt.Errorf("gagal insert pengumuman biologi 1: %w", err)
	}

	pollID := uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO announcement_polls (id, announcement_id, question)
		VALUES (?, ?, ?)
	`, pollID, ann1ID, "Pilih jadwal sesi asistensi sebelum kuis Bab 1:")
	if err != nil {
		return fmt.Errorf("gagal insert polling biologi: %w", err)
	}

	pollOptions := []string{"Rabu, 14:30 - 15:15 WIB", "Kamis, 14:30 - 15:15 WIB", "Jumat, 13:30 - 14:15 WIB"}
	var opt1ID string
	for idx, opt := range pollOptions {
		optID := uuid.New().String()
		if idx == 0 {
			opt1ID = optID
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO announcement_poll_options (id, poll_id, option_text, option_order)
			VALUES (?, ?, ?, ?)
		`, optID, pollID, opt, idx)
		if err != nil {
			return fmt.Errorf("gagal insert opsi polling: %w", err)
		}
	}

	if studentUserID != "" && opt1ID != "" {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO announcement_poll_votes (id, poll_id, option_id, user_id)
			VALUES (?, ?, ?, ?)
		`, uuid.New().String(), pollID, opt1ID, studentUserID)
	}

	if studentUserID != "" {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO announcement_comments (id, announcement_id, author_user_id, content)
			VALUES (?, ?, ?, ?)
		`, uuid.New().String(), ann1ID, studentUserID, "Siap Bu/Pak, jas lab dan preparat sudah disiapkan.")
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO announcement_comments (id, announcement_id, author_user_id, content)
		VALUES (?, ?, ?, ?)
	`, uuid.New().String(), ann1ID, teacherUserID, "Bagus, pastikan datang 10 menit sebelum jam praktikum di Lab Biologi.")

	ann2ID := uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO class_announcements (id, class_id, author_user_id, content, is_pinned)
		VALUES (?, ?, ?, ?, 0)
	`, ann2ID, classID, teacherUserID, "Materi Bab 1 (Struktur Sel & Transpor Membran) sudah dipublikasikan di tab Materi. Pelajari sebelum mengerjakan Kuis Biologi minggu ini.")
	if err != nil {
		return fmt.Errorf("gagal insert pengumuman biologi 2: %w", err)
	}
	return nil
}

func ensureDemoMaterials(
	ctx context.Context, tx *sql.Tx,
	bioTeacherID, bioSubjectID,
	kimTeacherID, kimSubjectID,
	matTeacherID, matSubjectID,
	academicYearID, class1ID, class2ID string,
) error {
	var bioCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		WHERE mc.class_id = ? AND m.subject_id = ? AND m.deleted_at IS NULL
	`, class1ID, bioSubjectID).Scan(&bioCount)
	if bioCount == 0 {
		bioMaterials := []struct {
			Title       string
			Topic       string
			Description string
			ContentText string
			SortOrder   int
		}{
			{
				Title:       "Struktur Sel Prokariotik & Eukariotik",
				Topic:       "Bab 1 • Sel & Organel",
				Description: "Perbandingan struktur dasar sel prokariotik (bakteri) dan sel eukariotik (tumbuhan & hewan) beserta fungsi tiap organel.",
				ContentText: "<p>Sel adalah unit struktural dan fungsional terkecil makhluk hidup. Organel utama meliputi nukleus, mitokondria, retikulum endoplasma, badan golgi, ribosom, dan kloroplas pada tumbuhan.</p>",
				SortOrder:   1,
			},
			{
				Title:       "Mekanisme Transpor Membran (Difusi & Osmosis)",
				Topic:       "Bab 1 • Sel & Organel",
				Description: "Pembahasan transpor pasif (difusi, difusi terfasilitasi, osmosis) dan transpor aktif melalui membran fosfolipid bilayer.",
				ContentText: "<p>Osmosis adalah perpindahan molekul air dari larutan hipotonis menuju larutan hipertonis melalui membran selektif permeabel.</p>",
				SortOrder:   2,
			},
			{
				Title:       "Anatomi Jaringan Meristem & Permanen",
				Topic:       "Bab 2 • Jaringan Tumbuhan",
				Description: "Klasifikasi jaringan meristem apikal, interkalar, lateral serta jaringan epidermis, parenkim, pengangkut (xilem & floem).",
				ContentText: "<p>Jaringan meristem tersusun atas sel-sel yang aktif membelah secara mitosis untuk pertumbuhan primer dan sekunder tumbuhan.</p>",
				SortOrder:   3,
			},
		}

		for _, mat := range bioMaterials {
			if err := insertMaterialForClasses(ctx, tx, bioTeacherID, bioSubjectID, academicYearID, mat.Title, mat.Topic, mat.Description, mat.ContentText, mat.SortOrder, []string{class1ID, class2ID}); err != nil {
				return err
			}
		}
	}

	// Materi mapel pendamping di XI IPA 1 agar halaman siswa lengkap
	var kimCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		WHERE mc.class_id = ? AND m.subject_id = ? AND m.deleted_at IS NULL
	`, class1ID, kimSubjectID).Scan(&kimCount)
	if kimCount == 0 {
		if err := insertMaterialForClasses(ctx, tx, kimTeacherID, kimSubjectID, academicYearID,
			"Konfigurasi Elektron & Sistem Periodik Unsur", "Bab 1 • Struktur Atom",
			"Penentuan bilangan kuantum, aturan Aufbau, Hund, dan letak unsur dalam tabel periodik.",
			"<p>Elektron mengisi orbital mulai dari tingkat energi terendah ke tingkat energi lebih tinggi sesuai prinsip Aufbau.</p>",
			1, []string{class1ID}); err != nil {
			return err
		}
	}

	var matCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		WHERE mc.class_id = ? AND m.subject_id = ? AND m.deleted_at IS NULL
	`, class1ID, matSubjectID).Scan(&matCount)
	if matCount == 0 {
		if err := insertMaterialForClasses(ctx, tx, matTeacherID, matSubjectID, academicYearID,
			"Operasi Matriks & Determinan Ordo 2x2 / 3x3", "Bab 1 • Matriks",
			"Penjumlahan, perkalian skalar, perkalian dua matriks, dan penghitungan determinan dengan metode Sarrus.",
			"<p>Determinan matriks 2x2 A = [[a,b],[c,d]] dirumuskan sebagai ad - bc.</p>",
			1, []string{class1ID}); err != nil {
			return err
		}
	}

	return nil
}

func insertMaterialForClasses(
	ctx context.Context, tx *sql.Tx,
	teacherID, subjectID, academicYearID,
	title, topic, description, contentText string,
	sortOrder int, classIDs []string,
) error {
	matID := uuid.New().String()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO materials (
			id, teacher_id, subject_id, academic_year_id, semester,
			title, topic, description, content_type, content_text,
			sort_order, status, published_at
		) VALUES (?, ?, ?, ?, 'GANJIL', ?, ?, ?, 'TEXT', ?, ?, 'PUBLISHED', NOW())
	`, matID, teacherID, subjectID, academicYearID, title, topic, description, contentText, sortOrder)
	if err != nil {
		return fmt.Errorf("gagal insert materi %s: %w", title, err)
	}

	for _, cid := range classIDs {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO material_classes (id, material_id, class_id) VALUES (?, ?, ?)
		`, uuid.New().String(), matID, cid)
		if err != nil {
			return fmt.Errorf("gagal link materi ke kelas: %w", err)
		}
	}
	return nil
}

func ensureDemoAssignmentsAndGrades(
	ctx context.Context, tx *sql.Tx,
	bioTeacherID, bioTeacherUserID, bioSubjectID,
	kimTeacherID, kimSubjectID,
	matTeacherID, matSubjectID,
	ingTeacherID, ingSubjectID,
	bio10SubjectID,
	academicYearID, archivedYearID,
	class1ID, class2ID, archivedClassID string,
	class1StudentIDs []string,
	defaultStudentUserID string,
) error {
	// A. Evaluasi Biologi XI IPA 1 & XI IPA 2
	var bioAsgCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		WHERE ac.class_id = ? AND a.subject_id = ? AND a.deleted_at IS NULL
	`, class1ID, bioSubjectID).Scan(&bioAsgCount)

	if bioAsgCount == 0 {
		deadlineQuiz := time.Now().Add(48 * time.Hour)
		quizID := uuid.New().String()
		_, err := tx.ExecContext(ctx, `
			INSERT INTO assignments (
				id, teacher_id, subject_id, academic_year_id, semester,
				title, description, type, question_mode, submission_type,
				deadline_mode, deadline_at, max_score, passing_score, status, published_at
			) VALUES (?, ?, ?, ?, 'GANJIL',
				'Kuis Biologi: Struktur & Fungsi Organel Sel',
				'Kerjakan soal pilihan ganda mengenai organel sel dan transpor membran.',
				'QUIZ', 'STATIC', 'QUIZ', 'SOFT', ?, 100, 75, 'PUBLISHED', NOW())
		`, quizID, bioTeacherID, bioSubjectID, academicYearID, deadlineQuiz)
		if err != nil {
			return fmt.Errorf("gagal insert kuis biologi: %w", err)
		}

		for _, cid := range []string{class1ID, class2ID} {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO assignment_classes (id, assignment_id, class_id) VALUES (?, ?, ?)
			`, uuid.New().String(), quizID, cid)
			if err != nil {
				return fmt.Errorf("gagal link kuis ke kelas: %w", err)
			}
		}

		questions := []struct {
			Text    string
			Options []map[string]string
			Answer  string
			Points  int
		}{
			{
				Text: "Organel sel yang berfungsi sebagai tempat respirasi seluler dan penghasil ATP utama adalah...",
				Options: []map[string]string{
					{"key": "A", "text": "Ribosom"},
					{"key": "B", "text": "Mitokondria"},
					{"key": "C", "text": "Lisosom"},
					{"key": "D", "text": "Badan Golgi"},
				},
				Answer: "B",
				Points: 35,
			},
			{
				Text: "Perpindahan molekul air melalui membran semipermeabel dari konsentrasi pelarut tinggi ke rendah disebut...",
				Options: []map[string]string{
					{"key": "A", "text": "Osmosis"},
					{"key": "B", "text": "Endositosis"},
					{"key": "C", "text": "Eksositosis"},
					{"key": "D", "text": "Transpor Aktif"},
				},
				Answer: "A",
				Points: 35,
			},
			{
				Text: "Organel yang hanya dimiliki sel tumbuhan dan berperan dalam fotosintesis adalah...",
				Options: []map[string]string{
					{"key": "A", "text": "Sentriol"},
					{"key": "B", "text": "Lisosom"},
					{"key": "C", "text": "Kloroplas"},
					{"key": "D", "text": "Peroksisom"},
				},
				Answer: "C",
				Points: 30,
			},
		}

		questionIDs := make([]string, 0, len(questions))
		for idx, q := range questions {
			qid := uuid.New().String()
			questionIDs = append(questionIDs, qid)
			optBytes, _ := json.Marshal(q.Options)
			_, err = tx.ExecContext(ctx, `
				INSERT INTO questions (id, assignment_id, question_type, question_text, options, correct_answer, points, sort_order)
				VALUES (?, ?, 'MULTIPLE_CHOICE', ?, ?, ?, ?, ?)
			`, qid, quizID, q.Text, string(optBytes), q.Answer, q.Points, idx+1)
			if err != nil {
				return fmt.Errorf("gagal insert soal biologi: %w", err)
			}
		}

		// Komentar pada kuis Biologi
		if defaultStudentUserID != "" {
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO assignment_comments (id, assignment_id, author_user_id, content)
				VALUES (?, ?, ?, ?)
			`, uuid.New().String(), quizID, defaultStudentUserID, "Apakah kuis ini bisa dikerjakan dari rumah sebelum batas waktu?")
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO assignment_comments (id, assignment_id, author_user_id, content)
			VALUES (?, ?, ?, ?)
		`, uuid.New().String(), quizID, bioTeacherUserID, "Bisa, silakan kerjakan dengan teliti sebelum tenggat waktu berakhir.")

		// Tugas Praktikum Laporan Mikroskop
		deadlinePrak := time.Now().Add(5 * 24 * time.Hour)
		prakID := uuid.New().String()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO assignments (
				id, teacher_id, subject_id, academic_year_id, semester,
				title, description, type, question_mode, submission_type,
				deadline_mode, deadline_at, max_score, passing_score, status, published_at
			) VALUES (?, ?, ?, ?, 'GANJIL',
				'Laporan Praktikum Pengamatan Sel Bawang Merah',
				'Unggah laporan hasil pengamatan mikroskop (PDF) beserta gambar sketsa bagian sel.',
				'PRAKTIK', 'STATIC', 'FILE', 'SOFT', ?, 100, 75, 'PUBLISHED', NOW())
		`, prakID, bioTeacherID, bioSubjectID, academicYearID, deadlinePrak)
		if err != nil {
			return fmt.Errorf("gagal insert tugas praktikum biologi: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO assignment_classes (id, assignment_id, class_id) VALUES (?, ?, ?)
		`, uuid.New().String(), prakID, class1ID)
		if err != nil {
			return fmt.Errorf("gagal link praktikum ke kelas: %w", err)
		}

		// UTS Biologi (sudah dinilai untuk semua siswa termasuk @student agar rapor konsisten)
		utsBioID := uuid.New().String()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO assignments (
				id, teacher_id, subject_id, academic_year_id, semester,
				title, description, type, question_mode, submission_type,
				deadline_mode, deadline_at, max_score, passing_score, status, published_at
			) VALUES (?, ?, ?, ?, 'GANJIL',
				'UTS Biologi Bab Sel & Jaringan',
				'Penilaian Tengah Semester Ganjil mata pelajaran Biologi.',
				'UTS', 'STATIC', 'QUIZ', 'HARD', DATE_SUB(NOW(), INTERVAL 7 DAY), 100, 75, 'CLOSED', DATE_SUB(NOW(), INTERVAL 10 DAY))
		`, utsBioID, bioTeacherID, bioSubjectID, academicYearID)
		if err != nil {
			return fmt.Errorf("gagal insert UTS biologi: %w", err)
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO assignment_classes (id, assignment_id, class_id) VALUES (?, ?, ?)
		`, uuid.New().String(), utsBioID, class1ID)

		sampleScores := []float64{90, 88, 78, 95, 72, 84, 90, 85}
		for idx, sid := range class1StudentIDs {
			score := sampleScores[idx%len(sampleScores)]

			// UTS Biologi semua punya nilai
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_at, total_score, graded_by, graded_at, teacher_notes)
				VALUES (?, ?, ?, 'GRADED', DATE_SUB(NOW(), INTERVAL 7 DAY), ?, ?, DATE_SUB(NOW(), INTERVAL 5 DAY), 'Pemahaman materi sel sudah baik.')
			`, uuid.New().String(), utsBioID, sid, score, bioTeacherID)

			if idx == 0 {
				// @student: kuis dibiarkan PENDING supaya bisa dicoba kerjakan di app siswa; praktikum sudah dinilai 92
				_, _ = tx.ExecContext(ctx, `
					INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_file_name, submitted_at, total_score, graded_by, graded_at, teacher_notes)
					VALUES (?, ?, ?, 'GRADED', 'Laporan_Sel_Bawang_Siswa.pdf', NOW(), 92.00, ?, NOW(), 'Gambar sketsa dinding sel dan nukleus sangat jelas.')
				`, uuid.New().String(), prakID, sid, bioTeacherID)
				continue
			}

			saQuizID := uuid.New().String()
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_at, total_score, graded_by, graded_at, teacher_notes)
				VALUES (?, ?, ?, 'GRADED', NOW(), ?, ?, NOW(), 'Bagus, pertahankan pemahaman materi sel!')
			`, saQuizID, quizID, sid, score, bioTeacherID)

			// Seed detail jawaban per soal (student_answers) untuk kuis
			for qIdx, qid := range questionIDs {
				ans := questions[qIdx].Answer
				pts := float64(questions[qIdx].Points)
				isCorrect := true
				if idx%4 == 0 && qIdx == 2 {
					ans = "A"
					pts = 0
					isCorrect = false
				}
				_, _ = tx.ExecContext(ctx, `
					INSERT INTO student_answers (id, student_assignment_id, question_id, selected_option, is_correct, score)
					VALUES (?, ?, ?, ?, ?, ?)
				`, uuid.New().String(), saQuizID, qid, ans, isCorrect, pts)
			}

			if idx <= 4 {
				if idx == 3 {
					_, _ = tx.ExecContext(ctx, `
						INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_file_name, submitted_at)
						VALUES (?, ?, ?, 'SUBMITTED', 'Laporan_Praktikum_Sel.pdf', NOW())
					`, uuid.New().String(), prakID, sid)
				} else {
					_, _ = tx.ExecContext(ctx, `
						INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_file_name, submitted_at, total_score, graded_by, graded_at)
						VALUES (?, ?, ?, 'GRADED', 'Laporan_Praktikum_Sel.pdf', NOW(), ?, ?, NOW())
					`, uuid.New().String(), prakID, sid, score, bioTeacherID)
				}
			}
		}
	}

	// B. Evaluasi mapel pendamping di XI IPA 1 (Kimia, Matematika, Bahasa Inggris)
	otherSubjects := []struct {
		TeacherID string
		SubjectID string
		Title     string
		Type      string
		ScoreBase float64
	}{
		{kimTeacherID, kimSubjectID, "Latihan Konfigurasi Elektron", "TUGAS_HARIAN", 86},
		{matTeacherID, matSubjectID, "Kuis Determinan Matriks", "QUIZ", 84},
		{ingTeacherID, ingSubjectID, "Presentation Outline Task", "TUGAS_HARIAN", 89},
	}
	for _, os := range otherSubjects {
		var cnt int
		_ = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM assignments a
			JOIN assignment_classes ac ON ac.assignment_id = a.id
			WHERE ac.class_id = ? AND a.subject_id = ? AND a.deleted_at IS NULL
		`, class1ID, os.SubjectID).Scan(&cnt)
		if cnt > 0 {
			continue
		}

		aid := uuid.New().String()
		_, err := tx.ExecContext(ctx, `
			INSERT INTO assignments (
				id, teacher_id, subject_id, academic_year_id, semester,
				title, description, type, question_mode, submission_type,
				deadline_mode, deadline_at, max_score, passing_score, status, published_at
			) VALUES (?, ?, ?, ?, 'GANJIL', ?, 'Tugas terstruktur semester ganjil.', ?, 'STATIC', 'FILE', 'SOFT', DATE_ADD(NOW(), INTERVAL 3 DAY), 100, 75, 'PUBLISHED', NOW())
		`, aid, os.TeacherID, os.SubjectID, academicYearID, os.Title, os.Type)
		if err != nil {
			return fmt.Errorf("gagal insert tugas mapel lain: %w", err)
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO assignment_classes (id, assignment_id, class_id) VALUES (?, ?, ?)
		`, uuid.New().String(), aid, class1ID)

		for idx, sid := range class1StudentIDs {
			sc := os.ScoreBase - float64(idx%5)*2
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_at, total_score, graded_by, graded_at)
				VALUES (?, ?, ?, 'GRADED', NOW(), ?, ?, NOW())
			`, uuid.New().String(), aid, sid, sc, os.TeacherID)
		}
	}

	// C. Evaluasi untuk Kelas Arsip X IPA 1 (2025/2026) agar menu Arsip Guru ada isinya
	var archCnt int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		WHERE ac.class_id = ? AND a.deleted_at IS NULL
	`, archivedClassID).Scan(&archCnt)
	if archCnt == 0 {
		archAsgID := uuid.New().String()
		_, err := tx.ExecContext(ctx, `
			INSERT INTO assignments (
				id, teacher_id, subject_id, academic_year_id, semester,
				title, description, type, question_mode, submission_type,
				deadline_mode, deadline_at, max_score, passing_score, status, published_at
			) VALUES (?, ?, ?, ?, 'GENAP',
				'UAS Biologi X: Ekosistem & Keanekaragaman Hayati',
				'Ujian Akhir Semester Genap Tahun Ajaran 2025/2026.',
				'UAS', 'STATIC', 'QUIZ', 'HARD', '2026-06-10 10:00:00', 100, 75, 'ARCHIVED', '2026-06-01 07:00:00')
		`, archAsgID, bioTeacherID, bio10SubjectID, archivedYearID)
		if err != nil {
			return fmt.Errorf("gagal insert evaluasi arsip: %w", err)
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO assignment_classes (id, assignment_id, class_id) VALUES (?, ?, ?)
		`, uuid.New().String(), archAsgID, archivedClassID)

		for idx, sid := range class1StudentIDs {
			sc := 82.0 + float64(idx%4)*4
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_at, total_score, graded_by, graded_at)
				VALUES (?, ?, ?, 'GRADED', '2026-06-10 09:30:00', ?, ?, '2026-06-12 14:00:00')
			`, uuid.New().String(), archAsgID, sid, sc, bioTeacherID)
		}
	}

	return nil
}

func ensureGradeComponentsAndFinalGrades(
	ctx context.Context, tx *sql.Tx,
	bioTeacherID, kimTeacherID, matTeacherID, ingTeacherID,
	bioSubjectID, kimSubjectID, matSubjectID, ingSubjectID,
	academicYearID, class1ID string,
	class1StudentIDs []string,
) error {
	subjectsMeta := []struct {
		SubjectID string
		TeacherID string
		BaseScore float64
		Note      string
	}{
		{bioSubjectID, bioTeacherID, 90.0, "Sangat aktif saat pengamatan praktikum Biologi."},
		{kimSubjectID, kimTeacherID, 85.5, "Memahami konsep struktur atom dengan baik."},
		{matSubjectID, matTeacherID, 83.0, "Teliti dalam perhitungan matriks, pertahankan."},
		{ingSubjectID, ingTeacherID, 88.5, "Kemampuan presentasi dan kosa kata ilmiah baik."},
	}

	components := []struct {
		Name   string
		Type   string
		Weight float64
	}{
		{"Tugas & Praktik", "TUGAS_HARIAN", 30.00},
		{"Kuis", "QUIZ", 30.00},
		{"UTS", "UTS", 40.00},
	}

	for _, sm := range subjectsMeta {
		for _, comp := range components {
			var existingID string
			err := tx.QueryRowContext(ctx, `
				SELECT id FROM grade_components
				WHERE subject_id = ? AND class_id = ? AND academic_year_id = ? AND semester = 'GANJIL' AND assignment_type = ?
				LIMIT 1
			`, sm.SubjectID, class1ID, academicYearID, comp.Type).Scan(&existingID)
			if err != nil {
				_, _ = tx.ExecContext(ctx, `
					INSERT INTO grade_components (id, subject_id, class_id, academic_year_id, semester, component_name, assignment_type, weight_percentage)
					VALUES (?, ?, ?, ?, 'GANJIL', ?, ?, ?)
				`, uuid.New().String(), sm.SubjectID, class1ID, academicYearID, comp.Name, comp.Type, comp.Weight)
			}
		}

		for idx, sid := range class1StudentIDs {
			var existingGradeID string
			err := tx.QueryRowContext(ctx, `
				SELECT id FROM student_final_grades
				WHERE student_id = ? AND subject_id = ? AND academic_year_id = ? AND semester = 'GANJIL'
				LIMIT 1
			`, sid, sm.SubjectID, academicYearID).Scan(&existingGradeID)
			if err == nil {
				continue
			}

			finalScore := sm.BaseScore - float64(idx%4)*3.0
			if idx == 4 && sm.SubjectID == matSubjectID {
				finalScore = 72.0 // 1 siswa simulasi di bawah KKM untuk tampilan Homeroom wali kelas
			}
			letter := "A"
			if finalScore < 90 && finalScore >= 85 {
				letter = "B+"
			} else if finalScore < 85 && finalScore >= 75 {
				letter = "B"
			} else if finalScore < 75 {
				letter = "C"
			}
			isPassing := finalScore >= 75

			compJSON, _ := json.Marshal(map[string]float64{
				"TUGAS_HARIAN": finalScore + 2,
				"QUIZ":         finalScore - 1,
				"UTS":          finalScore,
			})

			_, _ = tx.ExecContext(ctx, `
				INSERT INTO student_final_grades (
					id, student_id, subject_id, class_id, academic_year_id, semester,
					component_scores, final_score, grade_letter, is_passing, teacher_notes, finalized_by, finalized_at
				) VALUES (?, ?, ?, ?, ?, 'GANJIL', ?, ?, ?, ?, ?, ?, NOW())
			`, uuid.New().String(), sid, sm.SubjectID, class1ID, academicYearID,
				string(compJSON), finalScore, letter, isPassing, sm.Note, sm.TeacherID)
		}
	}

	// Catatan Wali Kelas untuk @student dan teman sekelas
	var hfCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM homeroom_feedbacks WHERE class_id = ? AND deleted_at IS NULL
	`, class1ID).Scan(&hfCount)
	if hfCount == 0 && len(class1StudentIDs) > 0 {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO homeroom_feedbacks (id, class_id, teacher_id, student_id, category, notes)
			VALUES (?, ?, ?, ?, 'Akademik', 'Perkembangan belajar di XI IPA 1 sangat baik dan aktif dalam praktikum Biologi.')
		`, uuid.New().String(), class1ID, bioTeacherID, class1StudentIDs[0])

		if len(class1StudentIDs) > 4 {
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO homeroom_feedbacks (id, class_id, teacher_id, student_id, category, notes)
				VALUES (?, ?, ?, ?, 'Pendampingan', 'Perlu pendampingan tambahan pada materi hitungan Matematika menjelang akhir semester.')
			`, uuid.New().String(), class1ID, bioTeacherID, class1StudentIDs[4])
		}
	}

	return nil
}

func ensureQuestionBank(ctx context.Context, tx *sql.Tx, teacherID string) error {
	var topicCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM question_bank_topics WHERE teacher_id = ? AND deleted_at IS NULL
	`, teacherID).Scan(&topicCount)
	if topicCount > 0 {
		return nil
	}

	topic1ID := uuid.New().String()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO question_bank_topics (id, teacher_id, name) VALUES (?, ?, 'Biologi Sel & Organel')
	`, topic1ID, teacherID)
	if err != nil {
		return fmt.Errorf("gagal insert topik bank soal 1: %w", err)
	}

	topic2ID := uuid.New().String()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO question_bank_topics (id, teacher_id, name) VALUES (?, ?, 'Transpor Membran Sel')
	`, topic2ID, teacherID)
	if err != nil {
		return fmt.Errorf("gagal insert topik bank soal 2: %w", err)
	}

	opts1, _ := json.Marshal([]map[string]string{
		{"key": "A", "text": "Nukleus"},
		{"key": "B", "text": "Mitokondria"},
		{"key": "C", "text": "Ribosom"},
		{"key": "D", "text": "Vakuola"},
	})
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO question_bank_items (id, teacher_id, topic_id, question_type, question_text, options, correct_answer, points)
		VALUES (?, ?, ?, 'MULTIPLE_CHOICE', 'Organel yang berperan utama dalam sintesis protein di dalam sel adalah...', ?, 'C', 10)
	`, uuid.New().String(), teacherID, topic1ID, string(opts1))

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO question_bank_items (id, teacher_id, topic_id, question_type, question_text, answer_guide, points)
		VALUES (?, ?, ?, 'ESSAY', 'Jelaskan perbedaan mendasar antara sel hewan dan sel tumbuhan dari segi organel penyusunnya!', 'Sebutkan dinding sel, kloroplas, sentriol, dan ukuran vakuola.', 20)
	`, uuid.New().String(), teacherID, topic1ID)

	opts2, _ := json.Marshal([]map[string]string{
		{"key": "A", "text": "Memerlukan energi ATP"},
		{"key": "B", "text": "Melawan gradien konsentrasi"},
		{"key": "C", "text": "Perpindahan zat terlarut dari konsentrasi tinggi ke rendah"},
		{"key": "D", "text": "Hanya terjadi pada sel mati"},
	})
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO question_bank_items (id, teacher_id, topic_id, question_type, question_text, options, correct_answer, points)
		VALUES (?, ?, ?, 'MULTIPLE_CHOICE', 'Ciri utama peristiwa difusi sederhana melalui membran sel adalah...', ?, 'C', 10)
	`, uuid.New().String(), teacherID, topic2ID, string(opts2))

	return nil
}
