package assignment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error)
	GetAssignmentsByClassID(ctx context.Context, classID, userID string, userRole UserRole, pagination Pagination, subjectID ...string) ([]AssignmentResponse, int, error)
	GetAssignmentByID(ctx context.Context, assignmentID, userID string, userRole UserRole) (*AssignmentResponse, error)

	CreateAssignment(ctx context.Context, classID, userID string, req CreateAssignmentRequest) (*AssignmentResponse, error)
	UpdateAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole, req UpdateAssignmentRequest) (*AssignmentResponse, error)
	UpdateAssignmentStatus(ctx context.Context, assignmentID, userID string, userRole UserRole, status string) (*AssignmentResponse, error)
	DeleteAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole) error

	GetAssignmentClassID(ctx context.Context, assignmentID string) (string, error)
	GetPaginatedCommentsByAssignmentID(ctx context.Context, assignmentID string, pagination Pagination) ([]CommentDTO, int, error)
	GetCommentByID(ctx context.Context, commentID string) (*CommentDTO, error)
	ValidateCommentParent(ctx context.Context, assignmentID, parentID string) (bool, error)
	AddComment(ctx context.Context, assignmentID, userID string, req CreateCommentRequest) (*CommentDTO, error)
	UpdateComment(ctx context.Context, commentID, content string) (*CommentDTO, error)
	DeleteComment(ctx context.Context, commentID string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	if userRole == RoleAdmin {
		var classExists int
		err := r.db.QueryRowContext(ctx, `SELECT 1 FROM classes WHERE id = ? AND deleted_at IS NULL`, classID).Scan(&classExists)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return classExists == 1, nil
	}

	if userRole == RoleTeacher {
		var isTeacherOfClass int
		query := `
			SELECT 1 FROM teacher_subject_classes tsc
			JOIN teachers t ON tsc.teacher_id = t.id
			JOIN academic_years ay ON tsc.academic_year_id = ay.id
			WHERE t.user_id = ? AND tsc.class_id = ? 
			  AND ay.status = 'Aktif' 
			  AND tsc.deleted_at IS NULL AND t.deleted_at IS NULL AND ay.deleted_at IS NULL
			LIMIT 1
		`
		err := r.db.QueryRowContext(ctx, query, userID, classID).Scan(&isTeacherOfClass)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return isTeacherOfClass == 1, nil
	}

	if userRole == RoleStudent {
		var isStudentInClass int
		query := `
			SELECT 1 FROM student_classes sc
			JOIN students s ON sc.student_id = s.id
			WHERE s.user_id = ? AND sc.class_id = ? AND sc.is_active = 1
			  AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
			LIMIT 1
		`
		err := r.db.QueryRowContext(ctx, query, userID, classID).Scan(&isStudentInClass)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return isStudentInClass == 1, nil
	}

	return false, nil
}

func (r *repository) GetAssignmentsByClassID(ctx context.Context, classID, userID string, userRole UserRole, pagination Pagination, subjectID ...string) ([]AssignmentResponse, int, error) {
	subjFilter := ""
	if len(subjectID) > 0 {
		subjFilter = subjectID[0]
	}

	// Scalable List Query: Fetch assignments & questions count without loading full question payloads
	query := `
		SELECT 
			a.id, ac.class_id, COALESCE(a.subject_id, '') as subject_id, COALESCE(subj.name, 'Tugas Umum') as subject_name,
			a.title, COALESCE(a.description, '') as description, a.type, a.question_mode, a.submission_type,
			COALESCE(a.attachment_url, '') as attachment_url, COALESCE(a.attachment_name, '') as attachment_name,
			a.deadline_mode, a.deadline_at, a.max_score, a.passing_score, a.random_question_count, a.status,
			t.user_id as teacher_user_id, COALESCE(t.full_name, u.full_name) as teacher_name, u.role as teacher_role, COALESCE(t.photo, '') as teacher_photo,
			a.created_at,
			(SELECT COUNT(*) FROM questions q WHERE q.assignment_id = a.id AND q.deleted_at IS NULL) as q_count,
			(SELECT CASE
				WHEN COUNT(DISTINCT q2.question_type) > 1 THEN 'CAMPURAN'
				WHEN COUNT(DISTINCT q2.question_type) = 1 THEN MAX(q2.question_type)
				ELSE 'MULTIPLE_CHOICE'
			END FROM questions q2 WHERE q2.assignment_id = a.id AND q2.deleted_at IS NULL) as q_type_summary,
			(SELECT COUNT(*) FROM assignment_comments ac2 WHERE ac2.assignment_id = a.id AND ac2.deleted_at IS NULL) as comments_count,
			COUNT(*) OVER() AS total_count
		FROM assignments a
		JOIN assignment_classes ac ON ac.assignment_id = a.id
		JOIN teachers t ON a.teacher_id = t.id
		JOIN users u ON t.user_id = u.id
		LEFT JOIN subjects subj ON a.subject_id = subj.id
		WHERE ac.class_id = ? AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
	`

	var args []any
	args = append(args, classID)

	if subjFilter != "" {
		query += ` AND a.subject_id = ?`
		args = append(args, subjFilter)
	}

	if userRole == RoleStudent {
		query += `
			AND EXISTS (
				SELECT 1 FROM student_classes sc
				JOIN students s ON s.id = sc.student_id
				WHERE sc.class_id = ac.class_id AND s.user_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
			)
			AND a.status IN (?, ?)
		`
		args = append(args, userID, AssignmentStatusPublished, AssignmentStatusClosed)
	}

	query += ` ORDER BY a.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pagination.Limit, pagination.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query daftar tugas: %w", err)
	}
	defer rows.Close()

	var list []AssignmentResponse
	total := 0

	for rows.Next() {
		var ass AssignmentResponse
		var teacherUserID, teacherName, teacherRole, teacherPhoto string
		var deadlineNull sql.NullTime
		var randCountNull sql.NullInt64
		var createdAt time.Time
		var questionsCount int
		var qTypeSummary string
		var commentsCount int

		err := rows.Scan(
			&ass.ID, &ass.ClassID, &ass.SubjectID, &ass.SubjectName,
			&ass.Title, &ass.Description, &ass.Type, &ass.QuestionMode, &ass.SubmissionType,
			&ass.AttachmentURL, &ass.AttachmentName,
			&ass.DeadlineMode, &deadlineNull, &ass.MaxScore, &ass.PassingScore, &randCountNull, &ass.Status,
			&teacherUserID, &teacherName, &teacherRole, &teacherPhoto,
			&createdAt, &questionsCount, &qTypeSummary, &commentsCount, &total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal scan tugas: %w", err)
		}

		if deadlineNull.Valid {
			tVal := deadlineNull.Time
			ass.DeadlineAt = &tVal
			ass.DeadlineStr = tVal.Format("02 Jan 2006 15:04")
		}
		if randCountNull.Valid {
			val := int(randCountNull.Int64)
			ass.RandomQuestionCount = &val
		}

		ass.Author = newAuthorDTO(teacherUserID, teacherName, teacherRole, teacherPhoto)
		ass.CreatedAt = createdAt
		ass.Date = createdAt.Format("02 Jan 2006 15:04")
		ass.QuestionsCount = questionsCount
		ass.QuestionTypeSummary = qTypeSummary
		ass.CommentsCount = commentsCount
		ass.Questions = []QuestionDTO{}

		list = append(list, ass)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal iterasi tugas: %w", err)
	}

	return list, total, nil
}

func (r *repository) GetAssignmentByID(ctx context.Context, assignmentID, userID string, userRole UserRole) (*AssignmentResponse, error) {
	var joinQuery string
	var args []any

	switch userRole {
	case RoleAdmin:
		query := `
			SELECT 
				a.id, ac.class_id, COALESCE(a.subject_id, '') as subject_id, COALESCE(subj.name, 'Tugas Umum') as subject_name,
				a.title, COALESCE(a.description, '') as description, a.type, a.question_mode, a.submission_type,
				COALESCE(a.attachment_url, '') as attachment_url, COALESCE(a.attachment_name, '') as attachment_name,
				a.deadline_mode, a.deadline_at, a.max_score, a.passing_score, a.random_question_count, a.status,
				t.user_id as teacher_user_id, COALESCE(t.full_name, u.full_name) as teacher_name, u.role as teacher_role, COALESCE(t.photo, '') as teacher_photo,
				a.created_at
			FROM assignments a
			JOIN assignment_classes ac ON ac.assignment_id = a.id
			JOIN teachers t ON a.teacher_id = t.id
			JOIN users u ON t.user_id = u.id
			LEFT JOIN subjects subj ON a.subject_id = subj.id
			WHERE a.id = ? AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
			LIMIT 1
		`
		args = append(args, assignmentID)
		return r.scanAssignmentRow(ctx, query, args, userRole)

	case RoleTeacher:
		query := `
			SELECT 
				a.id, ac.class_id, COALESCE(a.subject_id, '') as subject_id, COALESCE(subj.name, 'Tugas Umum') as subject_name,
				a.title, COALESCE(a.description, '') as description, a.type, a.question_mode, a.submission_type,
				COALESCE(a.attachment_url, '') as attachment_url, COALESCE(a.attachment_name, '') as attachment_name,
				a.deadline_mode, a.deadline_at, a.max_score, a.passing_score, a.random_question_count, a.status,
				t.user_id as teacher_user_id, COALESCE(t.full_name, u.full_name) as teacher_name, u.role as teacher_role, COALESCE(t.photo, '') as teacher_photo,
				a.created_at
			FROM assignments a
			JOIN assignment_classes ac ON ac.assignment_id = a.id
			JOIN teachers t ON a.teacher_id = t.id
			JOIN users u ON t.user_id = u.id
			LEFT JOIN subjects subj ON a.subject_id = subj.id
			JOIN classes c ON c.id = ac.class_id
			WHERE a.id = ? AND a.deleted_at IS NULL AND ac.deleted_at IS NULL AND (
				EXISTS (SELECT 1 FROM teachers t2 WHERE t2.id = c.homeroom_teacher_id AND t2.user_id = ? AND t2.deleted_at IS NULL)
				OR EXISTS (SELECT 1 FROM teacher_subject_classes tsc JOIN teachers t3 ON t3.id = tsc.teacher_id WHERE tsc.class_id = c.id AND t3.user_id = ? AND tsc.deleted_at IS NULL AND t3.deleted_at IS NULL)
			)
			LIMIT 1
		`
		args = append(args, assignmentID, userID, userID)
		return r.scanAssignmentRow(ctx, query, args, userRole)

	case RoleStudent:
		joinQuery = `
			JOIN student_classes sc ON sc.class_id = ac.class_id
			JOIN students s ON s.id = sc.student_id
		`
		query := fmt.Sprintf(`
			SELECT 
				a.id, ac.class_id, COALESCE(a.subject_id, '') as subject_id, COALESCE(subj.name, 'Tugas Umum') as subject_name,
				a.title, COALESCE(a.description, '') as description, a.type, a.question_mode, a.submission_type,
				COALESCE(a.attachment_url, '') as attachment_url, COALESCE(a.attachment_name, '') as attachment_name,
				a.deadline_mode, a.deadline_at, a.max_score, a.passing_score, a.random_question_count, a.status,
				t.user_id as teacher_user_id, COALESCE(t.full_name, u.full_name) as teacher_name, u.role as teacher_role, COALESCE(t.photo, '') as teacher_photo,
				a.created_at
			FROM assignments a
			JOIN assignment_classes ac ON ac.assignment_id = a.id
			JOIN teachers t ON a.teacher_id = t.id
			JOIN users u ON t.user_id = u.id
			LEFT JOIN subjects subj ON a.subject_id = subj.id
			%s
			WHERE a.id = ? AND s.user_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL AND a.status IN (?, ?) AND a.deleted_at IS NULL AND ac.deleted_at IS NULL
			LIMIT 1
		`, joinQuery)
		args = append(args, assignmentID, userID, AssignmentStatusPublished, AssignmentStatusClosed)
		return r.scanAssignmentRow(ctx, query, args, userRole)

	default:
		return nil, ErrAssignmentForbidden
	}
}

func (r *repository) scanAssignmentRow(ctx context.Context, query string, args []any, userRole UserRole) (*AssignmentResponse, error) {
	var ass AssignmentResponse
	var teacherUserID, teacherName, teacherRole, teacherPhoto string
	var deadlineNull sql.NullTime
	var randCountNull sql.NullInt64
	var createdAt time.Time

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&ass.ID, &ass.ClassID, &ass.SubjectID, &ass.SubjectName,
		&ass.Title, &ass.Description, &ass.Type, &ass.QuestionMode, &ass.SubmissionType,
		&ass.AttachmentURL, &ass.AttachmentName,
		&ass.DeadlineMode, &deadlineNull, &ass.MaxScore, &ass.PassingScore, &randCountNull, &ass.Status,
		&teacherUserID, &teacherName, &teacherRole, &teacherPhoto,
		&createdAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAssignmentNotFound
		}
		return nil, fmt.Errorf("gagal mengambil tugas by ID: %w", err)
	}

	if deadlineNull.Valid {
		tVal := deadlineNull.Time
		ass.DeadlineAt = &tVal
		ass.DeadlineStr = tVal.Format("02 Jan 2006 15:04")
	}
	if randCountNull.Valid {
		val := int(randCountNull.Int64)
		ass.RandomQuestionCount = &val
	}

	ass.Author = newAuthorDTO(teacherUserID, teacherName, teacherRole, teacherPhoto)
	ass.CreatedAt = createdAt
	ass.Date = createdAt.Format("02 Jan 2006 15:04")

	questionsMap, countsMap, err := r.batchGetQuestions(ctx, []string{ass.ID}, userRole)
	if err != nil {
		return nil, err
	}

	ass.Questions = questionsMap[ass.ID]
	if ass.Questions == nil {
		ass.Questions = []QuestionDTO{}
	}
	ass.QuestionsCount = countsMap[ass.ID]

	// Compute question type summary from loaded questions
	hasEssay, hasMC := false, false
	for _, q := range ass.Questions {
		if q.Type == QuestionTypeEssay {
			hasEssay = true
		} else {
			hasMC = true
		}
	}
	if hasEssay && hasMC {
		ass.QuestionTypeSummary = "CAMPURAN"
	} else if hasEssay {
		ass.QuestionTypeSummary = QuestionTypeEssay
	} else {
		ass.QuestionTypeSummary = QuestionTypeMultipleChoice
	}

	return &ass, nil
}

func (r *repository) CreateAssignment(ctx context.Context, classID, userID string, req CreateAssignmentRequest) (*AssignmentResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	// 1. Fetch Teacher ID
	var teacherID string
	queryTeacher := `SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`
	if err := tx.QueryRowContext(ctx, queryTeacher, userID).Scan(&teacherID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("data profil guru tidak ditemukan: %w", err)
		}
		return nil, fmt.Errorf("gagal mengambil ID guru: %w", err)
	}

	// 2. Fetch active Academic Year ID and Semester with parameterized binding
	var academicYearID, semesterVal string
	queryAy := `
		SELECT id, CASE WHEN sem_genap_status != 'Belum Aktif' THEN 'GENAP' ELSE 'GANJIL' END AS semester
		FROM academic_years 
		WHERE status = ? AND deleted_at IS NULL 
		ORDER BY created_at DESC LIMIT 1
	`
	if err := tx.QueryRowContext(ctx, queryAy, AcademicYearStatusActive).Scan(&academicYearID, &semesterVal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAcademicYearNotFound
		}
		return nil, fmt.Errorf("gagal mengambil tahun akademik aktif: %w", err)
	}
	if semesterVal == "" {
		return nil, ErrAcademicYearInvalid
	}

	// 3. Deterministic Subject Resolution with explicit Scan error checking
	var subjectID sql.NullString
	if req.SubjectID != "" {
		queryContext := `
			SELECT tsc.subject_id 
			FROM teacher_subject_classes tsc
			WHERE tsc.class_id = ? AND tsc.teacher_id = ? AND tsc.subject_id = ? AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
			LIMIT 1
		`
		err = tx.QueryRowContext(ctx, queryContext, classID, teacherID, req.SubjectID, academicYearID).Scan(&subjectID)
		if err != nil {
			return nil, ErrTeacherNotAssignedToClass
		}
	} else {
		// Count assigned subjects for this teacher in this class
		var assignedSubjects []string
		rowsSubj, err := tx.QueryContext(ctx, `
			SELECT DISTINCT tsc.subject_id 
			FROM teacher_subject_classes tsc
			WHERE tsc.class_id = ? AND tsc.teacher_id = ? AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
		`, classID, teacherID, academicYearID)
		if err != nil {
			return nil, fmt.Errorf("gagal query penugasan mata pelajaran: %w", err)
		}
		defer rowsSubj.Close()

		for rowsSubj.Next() {
			var sID string
			if err := rowsSubj.Scan(&sID); err != nil {
				return nil, fmt.Errorf("gagal scan penugasan mata pelajaran: %w", err)
			}
			assignedSubjects = append(assignedSubjects, sID)
		}
		if err := rowsSubj.Err(); err != nil {
			return nil, fmt.Errorf("gagal iterasi penugasan mata pelajaran: %w", err)
		}

		if len(assignedSubjects) > 1 {
			return nil, ErrSubjectRequired
		} else if len(assignedSubjects) == 1 {
			subjectID = sql.NullString{String: assignedSubjects[0], Valid: true}
		} else {
			// Check if homeroom teacher with explicit error check
			var isHomeroom int
			errHr := tx.QueryRowContext(ctx, `SELECT 1 FROM classes WHERE id = ? AND homeroom_teacher_id = ? AND deleted_at IS NULL`, classID, teacherID).Scan(&isHomeroom)
			if errHr != nil && !errors.Is(errHr, sql.ErrNoRows) {
				return nil, fmt.Errorf("gagal verifikasi wali kelas: %w", errHr)
			}
			if isHomeroom != 1 {
				return nil, ErrTeacherNotAssignedToClass
			}
			subjectID = sql.NullString{Valid: false}
		}
	}

	assignmentID := uuid.New().String()

	var dlTime sql.NullTime
	if req.ParsedDeadlineAt != nil {
		dlTime = sql.NullTime{Time: *req.ParsedDeadlineAt, Valid: true}
	}

	var publishedAt sql.NullTime
	if req.Status == AssignmentStatusPublished {
		publishedAt = sql.NullTime{Time: time.Now(), Valid: true}
	}

	queryAss := `
		INSERT INTO assignments (
			id, teacher_id, subject_id, academic_year_id, semester, title, description, type,
			question_mode, submission_type, attachment_url, attachment_name, deadline_mode, deadline_at,
			max_score, passing_score, random_question_count, status, published_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`

	if _, err := tx.ExecContext(ctx, queryAss,
		assignmentID, teacherID, subjectID, academicYearID, semesterVal, req.Title, req.Description, req.Type,
		req.QuestionMode, req.SubmissionType, req.AttachmentURL, req.AttachmentName, req.DeadlineMode, dlTime,
		req.MaxScore, req.PassingScore, req.RandomQuestionCount, req.Status, publishedAt,
	); err != nil {
		return nil, fmt.Errorf("gagal menyimpan tugas: %w", err)
	}

	acID := uuid.New().String()
	queryAC := `INSERT INTO assignment_classes (id, assignment_id, class_id, created_at) VALUES (?, ?, ?, NOW())`
	if _, err := tx.ExecContext(ctx, queryAC, acID, assignmentID, classID); err != nil {
		return nil, fmt.Errorf("gagal menghubungkan tugas ke kelas: %w", err)
	}

	if err := insertAssignmentQuestions(ctx, tx, assignmentID, req.Questions); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return r.GetAssignmentByID(ctx, assignmentID, userID, RoleTeacher)
}

func (r *repository) UpdateAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole, req UpdateAssignmentRequest) (*AssignmentResponse, error) {
	if userRole != RoleAdmin && userRole != RoleTeacher {
		return nil, ErrAssignmentForbidden
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	var dlTime sql.NullTime
	if req.ParsedDeadlineAt != nil {
		dlTime = sql.NullTime{Time: *req.ParsedDeadlineAt, Valid: true}
	}

	var res sql.Result
	switch userRole {
	case RoleAdmin:
		queryAss := `
			UPDATE assignments SET 
				title = ?, description = ?, type = ?, question_mode = ?, submission_type = ?,
				attachment_url = ?, attachment_name = ?, deadline_mode = ?, deadline_at = ?,
				max_score = ?, passing_score = ?, random_question_count = ?, status = ?,
				published_at = CASE WHEN published_at IS NULL AND ? = 'PUBLISHED' THEN NOW() ELSE published_at END,
				updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`
		res, err = tx.ExecContext(ctx, queryAss,
			req.Title, req.Description, req.Type, req.QuestionMode, req.SubmissionType,
			req.AttachmentURL, req.AttachmentName, req.DeadlineMode, dlTime,
			req.MaxScore, req.PassingScore, req.RandomQuestionCount, req.Status, req.Status, assignmentID,
		)
	case RoleTeacher:
		queryAss := `
			UPDATE assignments a
			JOIN teachers t ON t.id = a.teacher_id
			SET 
				a.title = ?, a.description = ?, a.type = ?, a.question_mode = ?, a.submission_type = ?,
				a.attachment_url = ?, a.attachment_name = ?, a.deadline_mode = ?, a.deadline_at = ?,
				a.max_score = ?, a.passing_score = ?, a.random_question_count = ?, a.status = ?,
				a.published_at = CASE WHEN a.published_at IS NULL AND ? = 'PUBLISHED' THEN NOW() ELSE a.published_at END,
				a.updated_at = NOW()
			WHERE a.id = ? AND t.user_id = ? AND a.deleted_at IS NULL AND t.deleted_at IS NULL
		`
		res, err = tx.ExecContext(ctx, queryAss,
			req.Title, req.Description, req.Type, req.QuestionMode, req.SubmissionType,
			req.AttachmentURL, req.AttachmentName, req.DeadlineMode, dlTime,
			req.MaxScore, req.PassingScore, req.RandomQuestionCount, req.Status, req.Status, assignmentID, userID,
		)
	default:
		return nil, ErrAssignmentForbidden
	}

	if err != nil {
		return nil, fmt.Errorf("gagal update tugas: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("gagal memeriksa status update tugas: %w", err)
	}

	if rowsAffected == 0 {
		var exists int
		errEx := tx.QueryRowContext(ctx, `SELECT 1 FROM assignments WHERE id = ? AND deleted_at IS NULL`, assignmentID).Scan(&exists)
		if errEx != nil && !errors.Is(errEx, sql.ErrNoRows) {
			return nil, fmt.Errorf("gagal memverifikasi keberadaan tugas: %w", errEx)
		}
		if exists != 1 {
			return nil, ErrAssignmentNotFound
		}

		if userRole == RoleTeacher {
			var isOwner int
			errOw := tx.QueryRowContext(ctx, `
				SELECT 1 FROM assignments a
				JOIN teachers t ON t.id = a.teacher_id
				WHERE a.id = ? AND t.user_id = ? AND a.deleted_at IS NULL AND t.deleted_at IS NULL
			`, assignmentID, userID).Scan(&isOwner)
			if errOw != nil && !errors.Is(errOw, sql.ErrNoRows) {
				return nil, fmt.Errorf("gagal memverifikasi kepemilikan tugas: %w", errOw)
			}
			if isOwner != 1 {
				return nil, ErrAssignmentForbidden
			}
		}
	}

	// Soft delete existing questions
	if _, err := tx.ExecContext(ctx, `UPDATE questions SET deleted_at = NOW() WHERE assignment_id = ? AND deleted_at IS NULL`, assignmentID); err != nil {
		return nil, fmt.Errorf("gagal menonaktifkan soal lama: %w", err)
	}

	if err := insertAssignmentQuestions(ctx, tx, assignmentID, req.Questions); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return r.GetAssignmentByID(ctx, assignmentID, userID, userRole)
}

func (r *repository) DeleteAssignment(ctx context.Context, assignmentID, userID string, userRole UserRole) error {
	if userRole != RoleAdmin && userRole != RoleTeacher {
		return ErrAssignmentForbidden
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi hapus: %w", err)
	}
	defer tx.Rollback()

	var res sql.Result
	switch userRole {
	case RoleAdmin:
		queryAss := `UPDATE assignments SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`
		res, err = tx.ExecContext(ctx, queryAss, assignmentID)
	case RoleTeacher:
		queryAss := `
			UPDATE assignments a
			JOIN teachers t ON t.id = a.teacher_id
			SET a.deleted_at = NOW()
			WHERE a.id = ? AND t.user_id = ? AND a.deleted_at IS NULL AND t.deleted_at IS NULL
		`
		res, err = tx.ExecContext(ctx, queryAss, assignmentID, userID)
	default:
		return ErrAssignmentForbidden
	}

	if err != nil {
		return fmt.Errorf("gagal hapus tugas: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa baris terpengaruh: %w", err)
	}
	if rows == 0 {
		var exists int
		errEx := tx.QueryRowContext(ctx, `SELECT 1 FROM assignments WHERE id = ? AND deleted_at IS NULL`, assignmentID).Scan(&exists)
		if errEx != nil && !errors.Is(errEx, sql.ErrNoRows) {
			return fmt.Errorf("gagal memverifikasi keberadaan tugas: %w", errEx)
		}
		if exists != 1 {
			return ErrAssignmentNotFound
		}
		return ErrAssignmentForbidden
	}

	// Soft delete pivot assignment_classes
	queryAC := `UPDATE assignment_classes SET deleted_at = NOW() WHERE assignment_id = ? AND deleted_at IS NULL`
	if _, err := tx.ExecContext(ctx, queryAC, assignmentID); err != nil {
		return fmt.Errorf("gagal hapus relasi tugas kelas: %w", err)
	}

	// Soft delete associated questions
	queryQ := `UPDATE questions SET deleted_at = NOW() WHERE assignment_id = ? AND deleted_at IS NULL`
	if _, err := tx.ExecContext(ctx, queryQ, assignmentID); err != nil {
		return fmt.Errorf("gagal hapus butir soal tugas: %w", err)
	}

	return tx.Commit()
}

func insertAssignmentQuestions(ctx context.Context, tx *sql.Tx, assignmentID string, questions []QuestionInput) error {
	queryQ := `
		INSERT INTO questions (id, assignment_id, question_type, question_text, question_image, options, correct_answer, answer_guide, points, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`
	for idx, q := range questions {
		qID := uuid.New().String()
		optsJSON, err := json.Marshal(q.Options)
		if err != nil {
			return fmt.Errorf("gagal encode opsi soal ke JSON: %w", err)
		}

		if _, err := tx.ExecContext(ctx, queryQ, qID, assignmentID, q.Type, q.Text, q.Image, string(optsJSON), q.CorrectAnswer, q.AnswerGuide, q.Points, idx+1); err != nil {
			return fmt.Errorf("gagal menyimpan soal ke database: %w", err)
		}
	}
	return nil
}

// buildInClause generates only '?' placeholders. Values are always passed separately as query arguments.
func (r *repository) batchGetQuestions(ctx context.Context, assIDs []string, userRole UserRole) (map[string][]QuestionDTO, map[string]int, error) {
	questionsMap := make(map[string][]QuestionDTO)
	countsMap := make(map[string]int)
	if len(assIDs) == 0 {
		return questionsMap, countsMap, nil
	}

	answerColumns := "COALESCE(correct_answer, '') as correct_answer, COALESCE(answer_guide, '') as answer_guide"
	if userRole == RoleStudent {
		answerColumns = "'' as correct_answer, '' as answer_guide"
	}

	inClause, args := buildInClause(assIDs)
	query := fmt.Sprintf(`
		SELECT id, assignment_id, question_type, question_text, COALESCE(question_image, '') as question_image,
		       COALESCE(options, '[]') as options, %s, points, sort_order
		FROM questions
		WHERE assignment_id IN (%s) AND deleted_at IS NULL
		ORDER BY sort_order ASC
	`, answerColumns, inClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("gagal query batch questions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var q QuestionDTO
		var assID, optsJSON string

		if err := rows.Scan(&q.ID, &assID, &q.Type, &q.Text, &q.Image, &optsJSON, &q.CorrectAnswer, &q.AnswerGuide, &q.Points, &q.SortOrder); err != nil {
			return nil, nil, fmt.Errorf("gagal scan question: %w", err)
		}

		if optsJSON != "" {
			if err := json.Unmarshal([]byte(optsJSON), &q.Options); err != nil {
				return nil, nil, fmt.Errorf("gagal decode opsi soal JSON: %w", err)
			}
		}
		if q.Options == nil {
			q.Options = []QuestionOptionDTO{}
		}

		q.AssignmentID = assID
		questionsMap[assID] = append(questionsMap[assID], q)
		countsMap[assID]++
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("gagal iterasi questions: %w", err)
	}

	return questionsMap, countsMap, nil
}
