package teacher_portal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
)

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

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

func (r *repository) GetHomeroomDashboard(ctx context.Context, teacherID, requestedClassID string) (*HomeroomDashboardResponse, error) {
	histQuery := `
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
	rows, err := r.db.QueryContext(ctx, histQuery, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kelas wali: %w", err)
	}
	defer rows.Close()

	type homeroomClassMeta struct {
		ID            string
		AcademicYear  string
		Semester      string
		ClassName     string
		Major         string
		AYStatus      string
		TeacherName   string
		TotalStudents int
	}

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

	if len(classMetas) == 0 {
		return &HomeroomDashboardResponse{
			HasHomeroom:     false,
			History:         []HomeroomHistoryDTO{},
			SubjectTeachers: []HomeroomSubjectTeacherDTO{},
			Students:        []HomeroomStudentDTO{},
			FeedbackLogs:    []HomeroomFeedbackDTO{},
		}, nil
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

	history := make([]HomeroomHistoryDTO, 0, len(classMetas))
	for _, m := range classMetas {
		st := "Selesai"
		notes := "Riwayat wali kelas pada tahun ajaran sebelumnya."
		if m.AYStatus == "Aktif" {
			st = "Aktif"
			notes = "Tahun ajaran berjalan. Wali kelas aktif saat ini."
		}
		history = append(history, HomeroomHistoryDTO{
			ID:            m.ID,
			AcademicYear:  m.AcademicYear,
			Semester:      m.Semester,
			ClassName:     m.ClassName,
			Major:         m.Major,
			TotalStudents: m.TotalStudents,
			ClassAverage:  0,
			PassRate:      100,
			Status:        st,
			Notes:         notes,
			Achievements:  []string{},
		})
	}

	// 1. Students in selected homeroom class
	studQuery := `
		SELECT s.id, COALESCE(s.nis, ''), s.full_name, COALESCE(s.gender, 'L'), COALESCE(s.photo, '')
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id AND s.deleted_at IS NULL
		WHERE sc.class_id = ? AND sc.is_active = TRUE AND sc.deleted_at IS NULL
		ORDER BY s.full_name ASC
	`
	sRows, err := r.db.QueryContext(ctx, studQuery, selected.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil siswa wali kelas: %w", err)
	}
	defer sRows.Close()

	type studentCore struct {
		ID     string
		NIS    string
		Name   string
		Gender string
		Avatar string
	}
	var studentsCore []studentCore
	studentByID := make(map[string]studentCore)
	for sRows.Next() {
		var sc studentCore
		if err := sRows.Scan(&sc.ID, &sc.NIS, &sc.Name, &sc.Gender, &sc.Avatar); err != nil {
			return nil, err
		}
		studentsCore = append(studentsCore, sc)
		studentByID[sc.ID] = sc
	}
	if err := sRows.Err(); err != nil {
		return nil, err
	}

	// 2. Subject teachers in selected homeroom class
	subQuery := `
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
	subRows, err := r.db.QueryContext(ctx, subQuery, selected.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil guru mapel kelas wali: %w", err)
	}
	defer subRows.Close()

	subjectTeachers := []HomeroomSubjectTeacherDTO{}
	subjectIndexByID := make(map[string]int)
	for subRows.Next() {
		var st HomeroomSubjectTeacherDTO
		if err := subRows.Scan(
			&st.ID, &st.SubjectID, &st.SubjectCode, &st.SubjectName,
			&st.TeacherName, &st.NIP, &st.Email, &st.Phone, &st.Avatar, &st.HoursPerWeek,
		); err != nil {
			return nil, err
		}
		st.Assignments = []HomeroomAssignmentDTO{}
		st.StudentRosterMapel = []HomeroomRosterStudentDTO{}
		subjectIndexByID[st.SubjectID] = len(subjectTeachers)
		subjectTeachers = append(subjectTeachers, st)
	}
	if err := subRows.Err(); err != nil {
		return nil, err
	}

	// 3. Assignments in selected class
	asgQuery := `
		SELECT a.id, a.subject_id, a.title, a.type, COALESCE(DATE_FORMAT(a.deadline_at, '%Y-%m-%d %H:%i'), '-')
		FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		WHERE ac.class_id = ? AND a.deleted_at IS NULL AND a.status <> 'DRAFT'
		ORDER BY a.created_at ASC
	`
	asgRows, err := r.db.QueryContext(ctx, asgQuery, selected.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil tugas kelas wali: %w", err)
	}
	defer asgRows.Close()

	type assignmentMeta struct {
		ID        string
		SubjectID string
		Title     string
		Type      string
		Deadline  string
	}
	var assignments []assignmentMeta
	asgByID := make(map[string]assignmentMeta)
	for asgRows.Next() {
		var am assignmentMeta
		if err := asgRows.Scan(&am.ID, &am.SubjectID, &am.Title, &am.Type, &am.Deadline); err != nil {
			return nil, err
		}
		assignments = append(assignments, am)
		asgByID[am.ID] = am
	}
	if err := asgRows.Err(); err != nil {
		return nil, err
	}

	// 4. Student submissions for those assignments
	submMap := make(map[string]map[string]struct {
		Status string
		Score  float64
		Time   string
		IsLate bool
	})
	if len(assignments) > 0 {
		saQuery := `
			SELECT sa.assignment_id, sa.student_id, sa.status, COALESCE(sa.total_score, 0), COALESCE(DATE_FORMAT(sa.submitted_at, '%Y-%m-%d %H:%i'), '-'), COALESCE(sa.is_late, FALSE)
			FROM student_assignments sa
			JOIN assignment_classes ac ON ac.assignment_id = sa.assignment_id
			WHERE ac.class_id = ?
		`
		saRows, err := r.db.QueryContext(ctx, saQuery, selected.ID)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil nilai pengumpulan siswa: %w", err)
		}
		defer saRows.Close()
		for saRows.Next() {
			var asgID, studID, status, submittedTime string
			var score float64
			var isLate bool
			if err := saRows.Scan(&asgID, &studID, &status, &score, &submittedTime, &isLate); err != nil {
				return nil, err
			}
			if submMap[asgID] == nil {
				submMap[asgID] = make(map[string]struct {
					Status string
					Score  float64
					Time   string
					IsLate bool
				})
			}
			submMap[asgID][studID] = struct {
				Status string
				Score  float64
				Time   string
				IsLate bool
			}{Status: status, Score: score, Time: submittedTime, IsLate: isLate}
		}
		if err := saRows.Err(); err != nil {
			return nil, err
		}
	}

	// Build subject-level assignments, student grades matrix, late/missing counts
	studentSubjectScores := make(map[string]map[string][]float64)
	studentLateCount := make(map[string]int)
	studentMissingCount := make(map[string]int)
	totalLateAll := 0
	totalMissingAll := 0
	totalPossibleSubmissions := len(assignments) * len(studentsCore)
	totalCompletedSubmissions := 0

	for _, am := range assignments {
		subIdx, hasSubject := subjectIndexByID[am.SubjectID]
		submittedCount := 0
		lateCount := 0
		missingCount := 0
		subList := make([]HomeroomSubmissionDTO, 0, len(studentsCore))

		for _, sc := range studentsCore {
			entry, found := submMap[am.ID][sc.ID]
			if found && (entry.Status == "SUBMITTED" || entry.Status == "GRADED") {
				submittedCount++
				totalCompletedSubmissions++
				statusLabel := "Tepat Waktu"
				if entry.IsLate {
					statusLabel = "Terlambat"
					lateCount++
					studentLateCount[sc.ID]++
					totalLateAll++
				}
				subList = append(subList, HomeroomSubmissionDTO{
					Name:   sc.Name,
					Status: statusLabel,
					Time:   entry.Time,
					Score:  entry.Score,
				})
				if entry.Status == "GRADED" {
					if studentSubjectScores[sc.ID] == nil {
						studentSubjectScores[sc.ID] = make(map[string][]float64)
					}
					studentSubjectScores[sc.ID][am.SubjectID] = append(studentSubjectScores[sc.ID][am.SubjectID], entry.Score)
				}
			} else {
				missingCount++
				studentMissingCount[sc.ID]++
				totalMissingAll++
				subList = append(subList, HomeroomSubmissionDTO{
					Name:   sc.Name,
					Status: "Belum Mengumpulkan",
					Time:   "-",
					Score:  0,
				})
			}
		}

		if hasSubject {
			subjectTeachers[subIdx].Assignments = append(subjectTeachers[subIdx].Assignments, HomeroomAssignmentDTO{
				ID:                 am.ID,
				Title:              am.Title,
				ShortTitle:         am.Title,
				Deadline:           am.Deadline,
				TotalSubmitted:     submittedCount,
				LateCount:          lateCount,
				MissingCount:       missingCount,
				StudentSubmissions: subList,
			})
		}
	}

	// Build students list + subject teacher stats
	students := make([]HomeroomStudentDTO, 0, len(studentsCore))
	classScoreSum := 0.0
	classScoreCount := 0
	studentsNeedAttention := 0

	for _, sc := range studentsCore {
		gradesBySubjectName := make(map[string]float64)
		var allAvgs []float64

		for _, st := range subjectTeachers {
			scores := studentSubjectScores[sc.ID][st.SubjectID]
			if len(scores) > 0 {
				sum := 0.0
				for _, v := range scores {
					sum += v
				}
				avg := round1(sum / float64(len(scores)))
				gradesBySubjectName[st.SubjectName] = avg
				allAvgs = append(allAvgs, avg)
			} else {
				gradesBySubjectName[st.SubjectName] = 0
			}
		}

		overallAvg := 0.0
		if len(allAvgs) > 0 {
			sum := 0.0
			for _, v := range allAvgs {
				sum += v
			}
			overallAvg = round1(sum / float64(len(allAvgs)))
			classScoreSum += overallAvg
			classScoreCount++
		}

		late := studentLateCount[sc.ID]
		missing := studentMissingCount[sc.ID]
		status := "Baik"
		if (len(allAvgs) > 0 && overallAvg < 65) || missing >= 3 {
			status = "Risiko Kritis"
			studentsNeedAttention++
		} else if (len(allAvgs) > 0 && overallAvg < 75) || missing > 0 || late >= 3 {
			status = "Perlu Perhatian"
			studentsNeedAttention++
		}

		students = append(students, HomeroomStudentDTO{
			ID:             sc.ID,
			NISN:           sc.NIS,
			Name:           sc.Name,
			Gender:         sc.Gender,
			Avatar:         sc.Avatar,
			OverallAverage: overallAvg,
			Status:         status,
			MissingCount:   missing,
			LateCount:      late,
			Grades:         gradesBySubjectName,
			RecentNote:     "",
		})
	}

	// Rank students descending by overallAverage
	rankedIdx := make([]int, len(students))
	for i := range students {
		rankedIdx[i] = i
	}
	sort.Slice(rankedIdx, func(i, j int) bool {
		return students[rankedIdx[i]].OverallAverage > students[rankedIdx[j]].OverallAverage
	})
	for rPos, idx := range rankedIdx {
		students[idx].Rank = rPos + 1
	}

	// Populate SubjectTeacher aggregate metrics & roster
	for i := range subjectTeachers {
		st := &subjectTeachers[i]
		st.TotalAssignments = len(st.Assignments)
		var sumAvg float64
		var cntAvg int
		for _, sc := range studentsCore {
			scores := studentSubjectScores[sc.ID][st.SubjectID]
			avg := 0.0
			if len(scores) > 0 {
				s := 0.0
				for _, v := range scores {
					s += v
				}
				avg = round1(s / float64(len(scores)))
				sumAvg += avg
				cntAvg++
			}
			statusText := "Aman"
			if len(scores) > 0 && avg < 75 {
				statusText = "Perlu Perhatian"
			}
			st.StudentRosterMapel = append(st.StudentRosterMapel, HomeroomRosterStudentDTO{
				Name:       sc.Name,
				NISN:       sc.NIS,
				Tugas:      avg,
				UTS:        avg,
				UAS:        avg,
				Avg:        avg,
				StatusText: statusText,
			})
		}
		if cntAvg > 0 {
			st.AverageGrade = round1(sumAvg / float64(cntAvg))
		}
		if st.TotalAssignments > 0 && len(studentsCore) > 0 {
			subTotal := 0
			for _, a := range st.Assignments {
				subTotal += a.TotalSubmitted
			}
			st.CompletionRate = round1(float64(subTotal) * 100 / float64(st.TotalAssignments*len(studentsCore)))
		}
	}

	// 5. Feedback logs from homeroom_feedbacks
	fbQuery := `
		SELECT hf.id, hf.student_id, s.full_name, DATE_FORMAT(hf.created_at, '%Y-%m-%d'), hf.category, hf.notes
		FROM homeroom_feedbacks hf
		JOIN students s ON s.id = hf.student_id
		WHERE hf.class_id = ? AND hf.deleted_at IS NULL
		ORDER BY hf.created_at DESC
	`
	fbRows, err := r.db.QueryContext(ctx, fbQuery, selected.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil catatan wali kelas: %w", err)
	}
	defer fbRows.Close()

	feedbackLogs := []HomeroomFeedbackDTO{}
	recentNoteByStudent := make(map[string]string)
	for fbRows.Next() {
		var fb HomeroomFeedbackDTO
		if err := fbRows.Scan(&fb.ID, &fb.StudentID, &fb.StudentName, &fb.Date, &fb.Category, &fb.HomeroomNotes); err != nil {
			return nil, err
		}
		fb.Priority = "Normal"
		fb.Status = "Tersimpan"
		feedbackLogs = append(feedbackLogs, fb)
		if _, exists := recentNoteByStudent[fb.StudentID]; !exists {
			recentNoteByStudent[fb.StudentID] = fb.HomeroomNotes
		}
	}
	for i := range students {
		if note, ok := recentNoteByStudent[students[i].ID]; ok {
			students[i].RecentNote = note
		}
	}

	classAverage := 0.0
	if classScoreCount > 0 {
		classAverage = round1(classScoreSum / float64(classScoreCount))
	}
	completionRate := 0.0
	if totalPossibleSubmissions > 0 {
		completionRate = round1(float64(totalCompletedSubmissions) * 100 / float64(totalPossibleSubmissions))
	}

	if len(history) > 0 {
		for i := range history {
			if history[i].ID == selected.ID {
				history[i].ClassAverage = classAverage
				break
			}
		}
	}

	return &HomeroomDashboardResponse{
		HasHomeroom: true,
		RombelInfo: &HomeroomRombelInfoDTO{
			ID:                       selected.ID,
			ClassName:                selected.ClassName,
			Major:                    selected.Major,
			HomeroomTeacher:          selected.TeacherName,
			AcademicYear:             fmt.Sprintf("%s - Semester %s", selected.AcademicYear, selected.Semester),
			TotalStudents:            len(students),
			ClassAverage:             classAverage,
			AssignmentCompletionRate: completionRate,
			TotalLateAssignments:     totalLateAll,
			TotalMissingAssignments:  totalMissingAll,
			StudentsNeedAttention:    studentsNeedAttention,
		},
		History:         history,
		SubjectTeachers: subjectTeachers,
		Students:        students,
		FeedbackLogs:    feedbackLogs,
	}, nil
}

func (r *repository) CreateHomeroomFeedback(ctx context.Context, teacherID, classID string, req CreateHomeroomFeedbackRequest) (*HomeroomFeedbackDTO, error) {
	var exists int
	err := r.db.QueryRowContext(ctx, `SELECT 1 FROM classes WHERE id = ? AND homeroom_teacher_id = ? AND deleted_at IS NULL LIMIT 1`, classID, teacherID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTeacherNotFound
		}
		return nil, err
	}

	var studentName string
	if err := r.db.QueryRowContext(ctx, `SELECT full_name FROM students WHERE id = ? AND deleted_at IS NULL LIMIT 1`, req.StudentID).Scan(&studentName); err != nil {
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
