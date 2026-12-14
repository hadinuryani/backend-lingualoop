package gradebook

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error)
	CheckAssignmentAccess(ctx context.Context, userID string, userRole UserRole, assignmentID string) (bool, error)
	GetClassGradebook(ctx context.Context, classID, userID string, userRole UserRole, subjectID ...string) (*ClassGradebookResponse, error)
	GetAssignmentSubmissions(ctx context.Context, assignmentID, userID string, userRole UserRole, pagination Pagination, statusFilter string) ([]SubmissionDetailResponse, int, error)
	GetSubmissionByID(ctx context.Context, submissionID, userID string, userRole UserRole) (*SubmissionDetailResponse, error)

	GradeSubmission(ctx context.Context, submissionID, teacherUserID string, userRole UserRole, req GradeSubmissionRequest) (*SubmissionDetailResponse, error)
	SubmitAssignment(ctx context.Context, assignmentID, studentUserID string, req SubmitAssignmentRequest) (*SubmissionDetailResponse, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	if userRole == RoleAdmin {
		var exists int
		err := r.db.QueryRowContext(ctx, `SELECT 1 FROM classes WHERE id = ? AND deleted_at IS NULL`, classID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	if userRole == RoleTeacher {
		query := `
			SELECT 1 FROM classes c 
			WHERE c.id = ? AND c.deleted_at IS NULL AND (
				EXISTS (
					SELECT 1 FROM teachers t
					JOIN academic_years ay_h ON ay_h.id = c.academic_year_id
					WHERE t.id = c.homeroom_teacher_id AND t.user_id = ? AND ay_h.status = 'Aktif' AND ay_h.deleted_at IS NULL AND t.deleted_at IS NULL
				)
				OR EXISTS (
					SELECT 1 FROM teacher_subject_classes tsc
					JOIN teachers t2 ON t2.id = tsc.teacher_id
					JOIN academic_years ay ON ay.id = tsc.academic_year_id
					WHERE tsc.class_id = c.id AND t2.user_id = ? AND ay.status = 'Aktif' AND tsc.deleted_at IS NULL AND t2.deleted_at IS NULL AND ay.deleted_at IS NULL
				)
			)
			LIMIT 1
		`
		var exists int
		err := r.db.QueryRowContext(ctx, query, classID, userID, userID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	if userRole == RoleStudent {
		query := `
			SELECT 1 FROM student_classes sc
			JOIN students s ON s.id = sc.student_id
			WHERE s.user_id = ? AND sc.class_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
			LIMIT 1
		`
		var exists int
		err := r.db.QueryRowContext(ctx, query, userID, classID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	return false, nil
}

func (r *repository) CheckAssignmentAccess(ctx context.Context, userID string, userRole UserRole, assignmentID string) (bool, error) {
	if userRole == RoleAdmin {
		var exists int
		err := r.db.QueryRowContext(ctx, `SELECT 1 FROM assignments WHERE id = ? AND deleted_at IS NULL`, assignmentID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	if userRole == RoleTeacher {
		query := `
			SELECT 1 FROM assignments a
			JOIN assignment_classes ac ON ac.assignment_id = a.id
			JOIN classes c ON c.id = ac.class_id
			WHERE a.id = ? AND a.deleted_at IS NULL AND ac.deleted_at IS NULL AND (
				EXISTS (
					SELECT 1 FROM teachers t
					JOIN academic_years ay_h ON ay_h.id = c.academic_year_id
					WHERE t.id = c.homeroom_teacher_id AND t.user_id = ? AND ay_h.status = 'Aktif' AND ay_h.deleted_at IS NULL AND t.deleted_at IS NULL
				)
				OR EXISTS (
					SELECT 1 FROM teacher_subject_classes tsc 
					JOIN teachers t2 ON t2.id = tsc.teacher_id 
					JOIN academic_years ay ON ay.id = tsc.academic_year_id
					WHERE tsc.class_id = c.id AND tsc.subject_id = a.subject_id AND t2.user_id = ? AND ay.status = 'Aktif' AND tsc.deleted_at IS NULL AND t2.deleted_at IS NULL AND ay.deleted_at IS NULL
				)
			)
			LIMIT 1
		`
		var exists int
		err := r.db.QueryRowContext(ctx, query, assignmentID, userID, userID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	if userRole == RoleStudent {
		query := `
			SELECT 1 FROM assignments a
			JOIN assignment_classes ac ON ac.assignment_id = a.id
			JOIN student_classes sc ON sc.class_id = ac.class_id
			JOIN students s ON s.id = sc.student_id
			WHERE a.id = ? AND s.user_id = ? AND sc.is_active = 1 AND a.status IN ('PUBLISHED', 'CLOSED')
			  AND a.deleted_at IS NULL AND ac.deleted_at IS NULL AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
			LIMIT 1
		`
		var exists int
		err := r.db.QueryRowContext(ctx, query, assignmentID, userID).Scan(&exists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return exists == 1, nil
	}

	return false, nil
}

func (r *repository) GetClassGradebook(ctx context.Context, classID, userID string, userRole UserRole, subjectID ...string) (*ClassGradebookResponse, error) {
	subjFilter := ""
	if len(subjectID) > 0 {
		subjFilter = strings.TrimSpace(subjectID[0])
	}
	// 1. Fetch Class Info
	var className string
	err := r.db.QueryRowContext(ctx, `SELECT class_name FROM classes WHERE id = ? AND deleted_at IS NULL`, classID).Scan(&className)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrGradebookClassNotFound
		}
		return nil, fmt.Errorf("gagal mengambil info kelas: %w", err)
	}

	// 2. Fetch Assignments in Class (scoped by subject_id if provided)
	queryAss := `
		SELECT 
			a.id, a.title, COALESCE(subj.name, 'Tugas Umum') as subject_name,
			a.max_score, a.passing_score, a.deadline_at, a.status, a.created_at
		FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		LEFT JOIN subjects subj ON a.subject_id = subj.id
		WHERE ac.class_id = ? AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
	`
	assArgs := []any{classID}
	if subjFilter != "" {
		queryAss += ` AND a.subject_id = ?`
		assArgs = append(assArgs, subjFilter)
	}
	queryAss += ` ORDER BY a.created_at ASC`

	rowsAss, err := r.db.QueryContext(ctx, queryAss, assArgs...)
	if err != nil {
		return nil, fmt.Errorf("gagal query assignments gradebook: %w", err)
	}
	defer rowsAss.Close()

	var assignments []AssignmentHeaderDTO
	for rowsAss.Next() {
		var ass AssignmentHeaderDTO
		var dlNull sql.NullTime
		if err := rowsAss.Scan(&ass.ID, &ass.Title, &ass.SubjectName, &ass.MaxScore, &ass.PassingScore, &dlNull, &ass.Status, &ass.CreatedAt); err != nil {
			return nil, fmt.Errorf("gagal scan assignment header: %w", err)
		}
		if dlNull.Valid {
			ass.DeadlineStr = dlNull.Time.Format("02 Jan 2006 15:04")
		}
		assignments = append(assignments, ass)
	}
	if err := rowsAss.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi assignment headers: %w", err)
	}

	// 3. Fetch Enrolled Students in Class (for students, restrict to own row only to prevent IDOR)
	queryStud := `
		SELECT s.id, u.full_name, COALESCE(s.nis, ''), ''
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id
		JOIN users u ON s.user_id = u.id
		WHERE sc.class_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
	`
	studArgs := []any{classID}
	if userRole == RoleStudent {
		queryStud += ` AND s.user_id = ?`
		studArgs = append(studArgs, userID)
	}
	queryStud += ` ORDER BY u.full_name ASC`
	rowsStud, err := r.db.QueryContext(ctx, queryStud, studArgs...)
	if err != nil {
		return nil, fmt.Errorf("gagal query siswa gradebook: %w", err)
	}
	defer rowsStud.Close()

	var students []StudentSummaryDTO
	studentMap := make(map[string]*StudentSummaryDTO)
	for rowsStud.Next() {
		var st StudentSummaryDTO
		if err := rowsStud.Scan(&st.StudentID, &st.StudentName, &st.NISN, &st.NIPD); err != nil {
			return nil, fmt.Errorf("gagal scan student summary: %w", err)
		}
		st.TotalAssignments = len(assignments)
		students = append(students, st)
	}
	if err := rowsStud.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi students: %w", err)
	}

	for i := range students {
		studentMap[students[i].StudentID] = &students[i]
	}

	// 4. Fetch All Existing Submissions into Map (Key: "StudentID:AssignmentID")
	type existingSub struct {
		SubmissionID string
		Status       string
		Score        *float64
		IsLate       bool
		SubmittedAt  *time.Time
		SubmittedStr string
	}
	existingMap := make(map[string]existingSub)

	querySub := `
		SELECT 
			sa.id, sa.assignment_id, sa.student_id, sa.status, sa.total_score, sa.is_late, sa.submitted_at
		FROM student_assignments sa
		JOIN assignments a ON a.id = sa.assignment_id
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		JOIN students s ON s.id = sa.student_id
		WHERE ac.class_id = ? AND sa.deleted_at IS NULL AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
	`
	subArgs := []any{classID}
	if userRole == RoleStudent {
		querySub += ` AND s.user_id = ?`
		subArgs = append(subArgs, userID)
	}
	rowsSub, err := r.db.QueryContext(ctx, querySub, subArgs...)
	if err != nil {
		return nil, fmt.Errorf("gagal query matrix student assignments: %w", err)
	}
	defer rowsSub.Close()

	totalClassScore := 0.0
	totalGradedCells := 0
	totalSubmissionsCount := 0

	for rowsSub.Next() {
		var subID, assID, stID, status string
		var scoreNull sql.NullFloat64
		var isLate bool
		var subNull sql.NullTime

		if err := rowsSub.Scan(&subID, &assID, &stID, &status, &scoreNull, &isLate, &subNull); err != nil {
			return nil, fmt.Errorf("gagal scan submission: %w", err)
		}

		var scorePtr *float64
		if scoreNull.Valid {
			v := scoreNull.Float64
			scorePtr = &v
			totalClassScore += v
			totalGradedCells++
		}

		var subTimePtr *time.Time
		subStr := ""
		if subNull.Valid {
			tVal := subNull.Time
			subTimePtr = &tVal
			subStr = tVal.Format("02 Jan 2006 15:04")
			totalSubmissionsCount++
		}

		if st, ok := studentMap[stID]; ok {
			if status == string(StatusSubmitted) || status == string(StatusGraded) || status == string(StatusLate) {
				st.SubmittedCount++
			}
			if status == string(StatusGraded) && scorePtr != nil {
				st.GradedCount++
			}
		}

		key := fmt.Sprintf("%s:%s", stID, assID)
		existingMap[key] = existingSub{
			SubmissionID: subID,
			Status:       status,
			Score:        scorePtr,
			IsLate:       isLate,
			SubmittedAt:  subTimePtr,
			SubmittedStr: subStr,
		}
	}
	if err := rowsSub.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi matrix: %w", err)
	}

	// 5. Build Complete Students x Assignments Matrix (including PENDING/NOT_SUBMITTED cells)
	var matrix []StudentGradeCellDTO
	for _, st := range students {
		for _, ass := range assignments {
			key := fmt.Sprintf("%s:%s", st.StudentID, ass.ID)
			if sub, ok := existingMap[key]; ok {
				matrix = append(matrix, StudentGradeCellDTO{
					StudentID:    st.StudentID,
					AssignmentID: ass.ID,
					SubmissionID: sub.SubmissionID,
					Status:       sub.Status,
					Score:        sub.Score,
					IsLate:       sub.IsLate,
					SubmittedAt:  sub.SubmittedAt,
					SubmittedStr: sub.SubmittedStr,
				})
			} else {
				matrix = append(matrix, StudentGradeCellDTO{
					StudentID:    st.StudentID,
					AssignmentID: ass.ID,
					Status:       "PENDING",
				})
			}
		}
	}

	classAvg := 0.0
	if totalGradedCells > 0 {
		classAvg = totalClassScore / float64(totalGradedCells)
	}

	totalPossibleSubmissions := len(students) * len(assignments)
	submissionRate := 0.0
	if totalPossibleSubmissions > 0 {
		submissionRate = (float64(totalSubmissionsCount) / float64(totalPossibleSubmissions)) * 100.0
	}

	type scoreStats struct {
		sum   float64
		count int
	}
	scoreMap := make(map[string]scoreStats)

	for _, cell := range matrix {
		if cell.Score != nil {
			stats := scoreMap[cell.StudentID]
			stats.sum += *cell.Score
			stats.count++
			scoreMap[cell.StudentID] = stats
		}
	}

	for i := range students {
		stID := students[i].StudentID
		if stats, ok := scoreMap[stID]; ok && stats.count > 0 {
			students[i].AverageScore = stats.sum / float64(stats.count)
		}
	}

	if assignments == nil {
		assignments = []AssignmentHeaderDTO{}
	}
	if students == nil {
		students = []StudentSummaryDTO{}
	}
	if matrix == nil {
		matrix = []StudentGradeCellDTO{}
	}

	return &ClassGradebookResponse{
		ClassID:           classID,
		ClassName:         className,
		TotalStudents:     len(students),
		TotalAssignments:  len(assignments),
		ClassAverageScore: classAvg,
		SubmissionRate:    submissionRate,
		Assignments:       assignments,
		Students:          students,
		Matrix:            matrix,
	}, nil
}

func (r *repository) GetAssignmentSubmissions(ctx context.Context, assignmentID, userID string, userRole UserRole, pagination Pagination, statusFilter string) ([]SubmissionDetailResponse, int, error) {
	query := `
		SELECT DISTINCT
			sa.id, sa.assignment_id, a.title as assignment_title, ac.class_id,
			s.id as student_id, u.full_name as student_name, COALESCE(s.nis, '') as student_nisn,
			sa.status, COALESCE(sa.submitted_file_url, '') as submitted_file_url, COALESCE(sa.submitted_file_name, '') as submitted_file_name,
			sa.submitted_at, sa.is_late, sa.total_score, a.max_score,
			COALESCE(t.user_id, '') as graded_by, COALESCE(tu.full_name, '') as graded_by_name, sa.graded_at, COALESCE(sa.teacher_notes, '') as teacher_notes,
			COUNT(*) OVER() AS total_count
		FROM student_assignments sa
		JOIN assignments a ON a.id = sa.assignment_id
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		JOIN students s ON s.id = sa.student_id
		JOIN users u ON s.user_id = u.id
		LEFT JOIN teachers t ON t.id = sa.graded_by
		LEFT JOIN users tu ON t.user_id = tu.id
		WHERE sa.assignment_id = ? AND sa.deleted_at IS NULL AND a.deleted_at IS NULL AND ac.deleted_at IS NULL AND s.deleted_at IS NULL
	`

	var args []any
	args = append(args, assignmentID)

	if userRole == RoleStudent {
		query += ` AND s.user_id = ?`
		args = append(args, userID)
	}

	if strings.TrimSpace(statusFilter) != "" {
		query += ` AND sa.status = ?`
		args = append(args, strings.TrimSpace(statusFilter))
	}

	query += ` ORDER BY sa.submitted_at DESC, u.full_name ASC LIMIT ? OFFSET ?`
	args = append(args, pagination.Limit, pagination.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query daftar pengerjaan tugas: %w", err)
	}
	defer rows.Close()

	var list []SubmissionDetailResponse
	total := 0

	for rows.Next() {
		var sub SubmissionDetailResponse
		var subTimeNull, gradTimeNull sql.NullTime
		var scoreNull sql.NullFloat64

		err := rows.Scan(
			&sub.ID, &sub.AssignmentID, &sub.AssignmentTitle, &sub.ClassID,
			&sub.StudentID, &sub.StudentName, &sub.StudentNISN,
			&sub.Status, &sub.SubmittedFileURL, &sub.SubmittedFileName,
			&subTimeNull, &sub.IsLate, &scoreNull, &sub.MaxScore,
			&sub.GradedBy, &sub.GradedByName, &gradTimeNull, &sub.TeacherNotes,
			&total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal scan submission: %w", err)
		}

		if subTimeNull.Valid {
			tVal := subTimeNull.Time
			sub.SubmittedAt = &tVal
			sub.SubmittedStr = tVal.Format("02 Jan 2006 15:04")
		}
		if gradTimeNull.Valid {
			tVal := gradTimeNull.Time
			sub.GradedAt = &tVal
		}
		if scoreNull.Valid {
			v := scoreNull.Float64
			sub.TotalScore = &v
		}

		sub.Answers = []StudentAnswerDTO{}
		list = append(list, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal iterasi submission: %w", err)
	}

	return list, total, nil
}

func (r *repository) GetSubmissionByID(ctx context.Context, submissionID, userID string, userRole UserRole) (*SubmissionDetailResponse, error) {
	sub, err := r.getSubmissionHeader(ctx, submissionID, userID, userRole)
	if err != nil {
		return nil, err
	}

	answers, err := r.getSubmissionAnswers(ctx, submissionID, sub.AssignmentID, userRole)
	if err != nil {
		return nil, err
	}
	if userRole == RoleStudent && sub.Status != string(StatusGraded) {
		for i := range answers {
			answers[i].IsCorrect = nil
			answers[i].Score = nil
		}
	}

	sub.Answers = answers
	return sub, nil
}

func (r *repository) getSubmissionHeader(ctx context.Context, submissionID, userID string, userRole UserRole) (*SubmissionDetailResponse, error) {
	query := `
		SELECT 
			sa.id, sa.assignment_id, a.title as assignment_title, ac.class_id,
			s.id as student_id, u.full_name as student_name, COALESCE(s.nis, '') as student_nisn,
			sa.status, COALESCE(sa.submitted_file_url, '') as submitted_file_url, COALESCE(sa.submitted_file_name, '') as submitted_file_name,
			sa.submitted_at, sa.is_late, sa.total_score, a.max_score,
			COALESCE(t.user_id, '') as graded_by, COALESCE(tu.full_name, '') as graded_by_name, sa.graded_at, COALESCE(sa.teacher_notes, '') as teacher_notes
		FROM student_assignments sa
		JOIN assignments a ON a.id = sa.assignment_id
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		JOIN students s ON s.id = sa.student_id
		JOIN users u ON s.user_id = u.id
		LEFT JOIN teachers t ON t.id = sa.graded_by
		LEFT JOIN users tu ON t.user_id = tu.id
		WHERE sa.id = ? AND sa.deleted_at IS NULL AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
	`

	var args []any
	args = append(args, submissionID)

	if userRole == RoleStudent {
		query += ` AND s.user_id = ?`
		args = append(args, userID)
	}

	query += ` LIMIT 1`

	var sub SubmissionDetailResponse
	var subTimeNull, gradTimeNull sql.NullTime
	var scoreNull sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&sub.ID, &sub.AssignmentID, &sub.AssignmentTitle, &sub.ClassID,
		&sub.StudentID, &sub.StudentName, &sub.StudentNISN,
		&sub.Status, &sub.SubmittedFileURL, &sub.SubmittedFileName,
		&subTimeNull, &sub.IsLate, &scoreNull, &sub.MaxScore,
		&sub.GradedBy, &sub.GradedByName, &gradTimeNull, &sub.TeacherNotes,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubmissionNotFound
		}
		return nil, fmt.Errorf("gagal mengambil data submission header by ID: %w", err)
	}

	if subTimeNull.Valid {
		tVal := subTimeNull.Time
		sub.SubmittedAt = &tVal
		sub.SubmittedStr = tVal.Format("02 Jan 2006 15:04")
	}
	if gradTimeNull.Valid {
		tVal := gradTimeNull.Time
		sub.GradedAt = &tVal
	}
	if scoreNull.Valid {
		v := scoreNull.Float64
		sub.TotalScore = &v
	}

	return &sub, nil
}

func (r *repository) getSubmissionAnswers(ctx context.Context, submissionID, assignmentID string, userRole UserRole) ([]StudentAnswerDTO, error) {
	queryAns := `
		SELECT 
			sa.id, q.id as question_id, q.question_text, q.question_type, COALESCE(q.question_image, '') as question_image,
			q.points, COALESCE(q.correct_answer, '') as correct_answer, COALESCE(q.answer_guide, '') as answer_guide,
			COALESCE(sa.answer_text, '') as student_answer_text, COALESCE(sa.selected_option, '') as selected_option,
			COALESCE(sa.answer_file_url, '') as answer_file_url, sa.is_correct, sa.score, COALESCE(sa.teacher_feedback, '') as teacher_feedback
		FROM questions q
		LEFT JOIN student_answers sa ON sa.question_id = q.id AND sa.student_assignment_id = ?
		WHERE q.assignment_id = ? AND q.deleted_at IS NULL
		ORDER BY q.sort_order ASC
	`
	rowsAns, err := r.db.QueryContext(ctx, queryAns, submissionID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("gagal query jawaban siswa: %w", err)
	}
	defer rowsAns.Close()

	var answers []StudentAnswerDTO
	for rowsAns.Next() {
		var ans StudentAnswerDTO
		var saIDNull sql.NullString
		var isCorrectNull sql.NullBool
		var scoreNull sql.NullFloat64

		if err := rowsAns.Scan(
			&saIDNull, &ans.QuestionID, &ans.QuestionText, &ans.QuestionType, &ans.QuestionImage,
			&ans.Points, &ans.CorrectAnswer, &ans.AnswerGuide,
			&ans.StudentAnswerText, &ans.SelectedOption, &ans.AnswerFileURL,
			&isCorrectNull, &scoreNull, &ans.TeacherFeedback,
		); err != nil {
			return nil, fmt.Errorf("gagal scan jawaban siswa: %w", err)
		}

		if saIDNull.Valid {
			ans.ID = saIDNull.String
		}
		if isCorrectNull.Valid {
			v := isCorrectNull.Bool
			ans.IsCorrect = &v
		}
		if scoreNull.Valid {
			v := scoreNull.Float64
			ans.Score = &v
		}

		if userRole == RoleStudent {
			ans.CorrectAnswer = ""
			ans.AnswerGuide = ""
		}

		answers = append(answers, ans)
	}
	if err := rowsAns.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi jawaban siswa: %w", err)
	}

	if answers == nil {
		answers = []StudentAnswerDTO{}
	}

	return answers, nil
}

func (r *repository) GradeSubmission(ctx context.Context, submissionID, teacherUserID string, userRole UserRole, req GradeSubmissionRequest) (*SubmissionDetailResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi penilaian: %w", err)
	}
	defer tx.Rollback()

	// 1. Fetch Teacher Profile ID (if Admin, teacherID can be NULL or fetched if teacher profile exists)
	var teacherID sql.NullString
	if userRole == RoleTeacher {
		var tID string
		err = tx.QueryRowContext(ctx, `SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, teacherUserID).Scan(&tID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("data profil guru tidak ditemukan: %w", err)
			}
			return nil, fmt.Errorf("gagal mengambil ID guru: %w", err)
		}
		teacherID = sql.NullString{String: tID, Valid: true}
	}

	// 2. Verify Submission exists & Defense-in-depth Class Access Authorization (Supports RoleAdmin & RoleTeacher)
	var maxScore int
	var assignmentID string
	queryVerify := `
		SELECT a.max_score, a.id 
		FROM student_assignments sa
		JOIN assignments a ON a.id = sa.assignment_id
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		JOIN classes c ON c.id = ac.class_id
		WHERE sa.id = ? AND sa.deleted_at IS NULL AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
		  AND (
		      ? = 'admin'
		      OR EXISTS (
		          SELECT 1 FROM teachers t
		          JOIN academic_years ay_h ON ay_h.id = c.academic_year_id
		          WHERE t.id = c.homeroom_teacher_id AND t.user_id = ? AND ay_h.status = 'Aktif' AND ay_h.deleted_at IS NULL AND t.deleted_at IS NULL
		      )
		      OR EXISTS (
		          SELECT 1 FROM teacher_subject_classes tsc 
		          JOIN teachers t2 ON t2.id = tsc.teacher_id 
		          JOIN academic_years ay ON ay.id = tsc.academic_year_id
		          WHERE tsc.class_id = c.id AND tsc.subject_id = a.subject_id AND t2.user_id = ? AND ay.status = 'Aktif' AND tsc.deleted_at IS NULL AND t2.deleted_at IS NULL AND ay.deleted_at IS NULL
		      )
		  )
		LIMIT 1
	`
	err = tx.QueryRowContext(ctx, queryVerify, submissionID, userRole, teacherUserID, teacherUserID).Scan(&maxScore, &assignmentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrGradeForbidden
		}
		return nil, fmt.Errorf("gagal memverifikasi hak akses penilaian guru: %w", err)
	}

	// 3. Fetch Question Points for Question-Level Score Validation & Completeness Check
	qPointsMap := make(map[string]int)
	rowsQP, err := tx.QueryContext(ctx, `SELECT id, points FROM questions WHERE assignment_id = ? AND deleted_at IS NULL`, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("gagal query poin butir soal: %w", err)
	}
	defer rowsQP.Close()

	for rowsQP.Next() {
		var qID string
		var qPts int
		if err := rowsQP.Scan(&qID, &qPts); err == nil {
			qPointsMap[qID] = qPts
		}
	}
	if err := rowsQP.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi poin butir soal: %w", err)
	}

	hasQuestionGrades := len(req.QuestionGrades) > 0
	if hasQuestionGrades {
		gradedQuestionIDs := make(map[string]bool)
		for _, qg := range req.QuestionGrades {
			if gradedQuestionIDs[qg.QuestionID] {
				return nil, ErrDuplicateQuestionGrade
			}
			gradedQuestionIDs[qg.QuestionID] = true
		}

		if len(gradedQuestionIDs) != len(qPointsMap) {
			return nil, ErrPartialGradingNotAllowed
		}
	}

	// 4. Update individual question grades with strict bounds checking & RowsAffected validation
	calculatedTotalScore := 0.0

	queryAns := `
		UPDATE student_answers SET 
			is_correct = ?, score = ?, teacher_feedback = ?
		WHERE student_assignment_id = ? AND question_id = ?
	`
	for _, qg := range req.QuestionGrades {
		maxQPts, exists := qPointsMap[qg.QuestionID]
		if !exists {
			return nil, ErrInvalidQuestion
		}

		if qg.Score < 0 || qg.Score > float64(maxQPts) {
			return nil, ErrInvalidQuestionScore
		}

		calculatedTotalScore += qg.Score

		var isCorr sql.NullBool
		if qg.IsCorrect != nil {
			isCorr = sql.NullBool{Bool: *qg.IsCorrect, Valid: true}
		}

		resAns, err := tx.ExecContext(ctx, queryAns, isCorr, qg.Score, qg.TeacherFeedback, submissionID, qg.QuestionID)
		if err != nil {
			return nil, fmt.Errorf("gagal memperbarui nilai butir soal: %w", err)
		}

		rowsAff, err := resAns.RowsAffected()
		if err != nil {
			return nil, fmt.Errorf("gagal memeriksa status update butir soal: %w", err)
		}
		if rowsAff == 0 {
			return nil, ErrAnswerNotFound
		}
	}

	finalTotalScore := req.TotalScore
	if hasQuestionGrades {
		finalTotalScore = calculatedTotalScore
	}

	if finalTotalScore < 0 || finalTotalScore > float64(maxScore) {
		return nil, ErrInvalidGradeScore
	}

	// 5. Update Submission Score & Status
	querySub := `
		UPDATE student_assignments SET 
			status = 'GRADED', total_score = ?, graded_by = ?, graded_at = NOW(), teacher_notes = ?, updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`
	if _, err := tx.ExecContext(ctx, querySub, finalTotalScore, teacherID, req.TeacherNotes, submissionID); err != nil {
		return nil, fmt.Errorf("gagal memperbarui nilai tugas siswa: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi penilaian: %w", err)
	}

	return r.GetSubmissionByID(ctx, submissionID, teacherUserID, userRole)
}

func (r *repository) SubmitAssignment(ctx context.Context, assignmentID, studentUserID string, req SubmitAssignmentRequest) (*SubmissionDetailResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi kirim jawaban: %w", err)
	}
	defer tx.Rollback()

	// 1. Fetch Student ID
	var studentID string
	err = tx.QueryRowContext(ctx, `SELECT id FROM students WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, studentUserID).Scan(&studentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("data siswa tidak ditemukan: %w", err)
		}
		return nil, fmt.Errorf("gagal mengambil ID siswa: %w", err)
	}

	// 2. Fetch Assignment Info & Verify Student Enrollment in Assignment's Class
	var status, submissionType string
	var dlNull sql.NullTime
	queryCheckMembership := `
		SELECT 
			a.status, a.deadline_at, a.submission_type
		FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		JOIN student_classes sc ON sc.class_id = ac.class_id
		WHERE a.id = ? AND sc.student_id = ? AND a.deleted_at IS NULL AND ac.deleted_at IS NULL AND sc.deleted_at IS NULL AND sc.is_active = 1
		LIMIT 1
	`
	err = tx.QueryRowContext(ctx, queryCheckMembership, assignmentID, studentID).Scan(&status, &dlNull, &submissionType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorizedAccess
		}
		return nil, fmt.Errorf("gagal verifikasi keanggotaan kelas siswa untuk tugas ini: %w", err)
	}

	if status != "PUBLISHED" {
		return nil, ErrAssignmentNotPublished
	}

	isLate := false
	if dlNull.Valid && time.Now().After(dlNull.Time) {
		isLate = true
	}

	// 3. Check Existing Submission Status: Explicit State Machine for Resubmission
	var existingSubmissionID, existingStatus string
	err = tx.QueryRowContext(ctx, `
		SELECT id, status FROM student_assignments WHERE assignment_id = ? AND student_id = ? AND deleted_at IS NULL LIMIT 1
	`, assignmentID, studentID).Scan(&existingSubmissionID, &existingStatus)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("gagal memeriksa submission sebelumnya: %w", err)
	}

	if err == nil && existingSubmissionID != "" {
		switch existingStatus {
		case string(StatusGraded):
			return nil, ErrAlreadyGraded
		case string(StatusSubmitted), string(StatusPending), string(StatusLate), "":
			// Allowed to submit/resubmit
		default:
			return nil, ErrAlreadySubmitted
		}
	}

	submissionID := existingSubmissionID
	if submissionID == "" {
		submissionID = uuid.New().String()
		queryIns := `
			INSERT INTO student_assignments (id, assignment_id, student_id, status, submitted_file_url, submitted_file_name, submitted_at, is_late, created_at, updated_at)
			VALUES (?, ?, ?, 'SUBMITTED', ?, ?, NOW(), ?, NOW(), NOW())
		`
		if _, err := tx.ExecContext(ctx, queryIns, submissionID, assignmentID, studentID, req.SubmittedFileURL, req.SubmittedFileName, isLate); err != nil {
			return nil, fmt.Errorf("gagal membuat data pengerjaan tugas: %w", err)
		}
	} else {
		queryUpd := `
			UPDATE student_assignments SET 
				status = 'SUBMITTED', submitted_file_url = ?, submitted_file_name = ?, submitted_at = NOW(), is_late = ?, updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`
		if _, err := tx.ExecContext(ctx, queryUpd, req.SubmittedFileURL, req.SubmittedFileName, isLate, submissionID); err != nil {
			return nil, fmt.Errorf("gagal memperbarui pengiriman tugas: %w", err)
		}
	}

	// 4. Clear Previous Answers on Resubmit to prevent stale orphan answers
	if _, err := tx.ExecContext(ctx, `DELETE FROM student_answers WHERE student_assignment_id = ?`, submissionID); err != nil {
		return nil, fmt.Errorf("gagal mereset jawaban lama: %w", err)
	}

	// 5. Auto-Grading & Store Question Answers with Duplicate Answer Validation & Question Ownership Check
	if len(req.Answers) > 0 {
		// Prevent Duplicate Question IDs in payload
		answeredQuestionIDs := make(map[string]bool)
		for _, ansInput := range req.Answers {
			if answeredQuestionIDs[ansInput.QuestionID] {
				return nil, ErrDuplicateAnswer
			}
			answeredQuestionIDs[ansInput.QuestionID] = true
		}

		type qInfo struct {
			Type          string
			CorrectAnswer string
			Points        int
		}
		qMap := make(map[string]qInfo)
		allQuestionsAutoGradable := true

		rowsQ, err := tx.QueryContext(ctx, `
			SELECT id, question_type, COALESCE(correct_answer, ''), points
			FROM questions WHERE assignment_id = ? AND deleted_at IS NULL
		`, assignmentID)
		if err != nil {
			return nil, fmt.Errorf("gagal query butir soal untuk auto-grading: %w", err)
		}
		defer rowsQ.Close()

		for rowsQ.Next() {
			var qID, qType, qCorr string
			var qPts int
			if err := rowsQ.Scan(&qID, &qType, &qCorr, &qPts); err != nil {
				return nil, fmt.Errorf("gagal scan info butir soal: %w", err)
			}
			qMap[qID] = qInfo{Type: qType, CorrectAnswer: qCorr, Points: qPts}
			if qType != "MULTIPLE_CHOICE" && qType != "TRUE_FALSE" {
				allQuestionsAutoGradable = false
			}
		}
		if err := rowsQ.Err(); err != nil {
			return nil, fmt.Errorf("gagal iterasi butir soal: %w", err)
		}

		autoTotalScore := 0.0

		queryAns := `
			INSERT INTO student_answers (id, student_assignment_id, question_id, answer_text, selected_option, answer_file_url, is_correct, score, answered_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())
		`

		for _, ansInput := range req.Answers {
			info, exists := qMap[ansInput.QuestionID]
			if !exists {
				return nil, ErrInvalidQuestion
			}

			ansID := uuid.New().String()
			var isCorrect sql.NullBool
			var scoreVal sql.NullFloat64

			if info.Type == "MULTIPLE_CHOICE" || info.Type == "TRUE_FALSE" {
				given := strings.TrimSpace(ansInput.SelectedOption)
				if given == "" {
					given = strings.TrimSpace(ansInput.AnswerText)
				}
				expected := strings.TrimSpace(info.CorrectAnswer)
				if expected != "" && strings.EqualFold(given, expected) {
					isCorrect = sql.NullBool{Bool: true, Valid: true}
					scoreVal = sql.NullFloat64{Float64: float64(info.Points), Valid: true}
					autoTotalScore += float64(info.Points)
				} else {
					isCorrect = sql.NullBool{Bool: false, Valid: true}
					scoreVal = sql.NullFloat64{Float64: 0, Valid: true}
				}
			}

			if _, err := tx.ExecContext(ctx, queryAns, ansID, submissionID, ansInput.QuestionID, ansInput.AnswerText, ansInput.SelectedOption, ansInput.AnswerFileURL, isCorrect, scoreVal); err != nil {
				return nil, fmt.Errorf("gagal menyimpan jawaban soal: %w", err)
			}
		}

		// Mark status as GRADED ONLY IF 100% of questions are auto-gradable AND all unique questions were answered by student
		totalQuestionsCount := len(qMap)
		answeredQuestionsCount := len(answeredQuestionIDs)
		if allQuestionsAutoGradable && totalQuestionsCount > 0 && answeredQuestionsCount == totalQuestionsCount && submissionType == "QUIZ" {
			queryAutoGrade := `
				UPDATE student_assignments SET status = 'GRADED', total_score = ?, graded_at = NOW(), updated_at = NOW()
				WHERE id = ? AND deleted_at IS NULL
			`
			if _, err := tx.ExecContext(ctx, queryAutoGrade, autoTotalScore, submissionID); err != nil {
				return nil, fmt.Errorf("gagal mengupdate status auto-grade: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi pengiriman: %w", err)
	}

	return r.GetSubmissionByID(ctx, submissionID, studentUserID, RoleStudent)
}
