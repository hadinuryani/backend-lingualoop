package class

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	FindAll(ctx context.Context) ([]*Class, error)
	FindAllByAcademicYear(ctx context.Context, academicYearID string) ([]*Class, error)
	FindByID(ctx context.Context, id string) (*Class, error)
	GetIDByNameAndYear(ctx context.Context, className, academicYearID string) (string, error)
	GetLevelByGrade(ctx context.Context, grade int) (id string, name string, err error)
	GetMajorCodeByID(ctx context.Context, majorID string) (string, error)
	FindNamesByLevelMajorYear(ctx context.Context, levelID, majorID, academicYearID string) ([]string, error)
	Create(ctx context.Context, class *Class) error
	CreateBatch(ctx context.Context, classes []*Class) error
	CreateBatchTx(ctx context.Context, tx *sql.Tx, classes []*Class) error
	Update(ctx context.Context, class *Class) error
	Delete(ctx context.Context, id string) error

	GetStudentCounts(ctx context.Context) (map[string]int, error)
	CheckClassReadAccess(ctx context.Context, userID, userRole, classID string) (bool, error)
	GetStudentsInClass(ctx context.Context, classID string) ([]*ClassStudentResponse, error)
	AddStudentToClass(ctx context.Context, classID, studentID, academicYearID string) (*ClassStudentResponse, error)
	RemoveStudentFromClass(ctx context.Context, classID, studentID string) error
	ImportStudentsByNIS(ctx context.Context, classID, academicYearID string, rows []ImportClassStudentsRow) (*ImportClassStudentsResponse, error)
	GetTeacherSubjectsInClass(ctx context.Context, classID string) ([]*ClassTeacherSubjectResponse, error)
	AddTeacherSubjectToClass(ctx context.Context, classID string, req AddTeacherSubjectRequest) (*ClassTeacherSubjectResponse, error)
	RemoveTeacherSubjectFromClass(ctx context.Context, classID, assignmentID string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{
		db: db,
	}
}

const selectClass = `
SELECT 
	id, 
	academic_year_id, 
	major_id, 
	level_id, 
	grade_level,
	class_number,
	class_name, 
	classroom, 
	capacity, 
	homeroom_teacher_id, 
	is_active, 
	created_at, 
	updated_at
FROM classes
`

const insertClass = `INSERT INTO classes (id, academic_year_id, major_id, level_id, grade_level, class_number, class_name, classroom, capacity, homeroom_teacher_id, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
const updateClass = `UPDATE classes SET capacity = ?, homeroom_teacher_id = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`
const softDeleteClass = `UPDATE classes SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`

const selectClassIDByNameYear = `SELECT id FROM classes WHERE class_name = ? AND academic_year_id = ? AND deleted_at IS NULL LIMIT 1`
const selectClassNamesByLevelMajorYear = `SELECT class_name FROM classes WHERE level_id = ? AND major_id = ? AND academic_year_id = ? AND deleted_at IS NULL`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanClass(scanner rowScanner) (*Class, error) {
	var c Class
	var majorID, classroom, homeroomID sql.NullString

	err := scanner.Scan(
		&c.ID,
		&c.AcademicYearID,
		&majorID,
		&c.LevelID,
		&c.GradeLevel,
		&c.ClassNumber,
		&c.ClassName,
		&classroom,
		&c.Capacity,
		&homeroomID,
		&c.IsActive,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if majorID.Valid {
		c.MajorID = &majorID.String
	}
	if classroom.Valid {
		c.Classroom = &classroom.String
	}
	if homeroomID.Valid {
		c.HomeroomTeacherID = &homeroomID.String
	}

	return &c, nil
}

func (r *repository) FindAll(ctx context.Context) ([]*Class, error) {
	query := selectClass + ` WHERE deleted_at IS NULL ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var classes []*Class
	for rows.Next() {
		c, err := scanClass(rows)
		if err != nil {
			return nil, err
		}
		classes = append(classes, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return classes, nil
}

func (r *repository) FindByID(ctx context.Context, id string) (*Class, error) {
	query := selectClass + ` WHERE id = ? AND deleted_at IS NULL LIMIT 1`
	c, err := scanClass(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}
	return c, nil
}

func (r *repository) GetIDByNameAndYear(ctx context.Context, className, academicYearID string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, selectClassIDByNameYear, className, academicYearID).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

func (r *repository) FindNamesByLevelMajorYear(ctx context.Context, levelID, majorID, academicYearID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, selectClassNamesByLevelMajorYear, levelID, majorID, academicYearID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return names, nil
}

func (r *repository) Create(ctx context.Context, class *Class) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, insertClass, class.ID, class.AcademicYearID, class.MajorID, class.LevelID, class.GradeLevel, class.ClassNumber, class.ClassName, class.Classroom, class.Capacity, class.HomeroomTeacherID, class.IsActive, class.CreatedAt, class.UpdatedAt)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("failed to insert class")
	}

	return tx.Commit()
}

func (r *repository) CreateBatch(ctx context.Context, classes []*Class) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, insertClass)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, class := range classes {
		result, err := stmt.ExecContext(ctx, class.ID, class.AcademicYearID, class.MajorID, class.LevelID, class.GradeLevel, class.ClassNumber, class.ClassName, class.Classroom, class.Capacity, class.HomeroomTeacherID, class.IsActive, class.CreatedAt, class.UpdatedAt)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return errors.New("failed to insert class in batch")
		}
	}

	return tx.Commit()
}

func (r *repository) Update(ctx context.Context, class *Class) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, updateClass, class.Capacity, class.HomeroomTeacherID, class.UpdatedAt, class.ID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrClassNotFound
	}

	return tx.Commit()
}

func (r *repository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, softDeleteClass, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrClassNotFound
	}

	return tx.Commit()
}

func (r *repository) GetLevelByGrade(ctx context.Context, grade int) (string, string, error) {
	var id, name string
	err := r.db.QueryRowContext(ctx, "SELECT id, name FROM levels WHERE grade_level = ?", grade).Scan(&id, &name)
	return id, name, err
}

func (r *repository) GetMajorCodeByID(ctx context.Context, majorID string) (string, error) {
	var code string
	err := r.db.QueryRowContext(ctx, "SELECT major_code FROM majors WHERE id = ?", majorID).Scan(&code)
	return code, err
}

func (r *repository) FindAllByAcademicYear(ctx context.Context, academicYearID string) ([]*Class, error) {
	query := selectClass + ` WHERE academic_year_id = ? AND deleted_at IS NULL`
	rows, err := r.db.QueryContext(ctx, query, academicYearID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var classes []*Class
	for rows.Next() {
		c, err := scanClass(rows)
		if err != nil {
			return nil, err
		}
		classes = append(classes, c)
	}
	return classes, nil
}

func (r *repository) CreateBatchTx(ctx context.Context, tx *sql.Tx, classes []*Class) error {
	stmt, err := tx.PrepareContext(ctx, insertClass)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, class := range classes {
		result, err := stmt.ExecContext(ctx, class.ID, class.AcademicYearID, class.MajorID, class.LevelID, class.GradeLevel, class.ClassNumber, class.ClassName, class.Classroom, class.Capacity, class.HomeroomTeacherID, class.IsActive, class.CreatedAt, class.UpdatedAt)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return errors.New("failed to insert class in batch tx")
		}
	}

	return nil
}

func (r *repository) GetStudentCounts(ctx context.Context) (map[string]int, error) {
	query := `
		SELECT class_id, COUNT(*)
		FROM student_classes
		WHERE is_active = TRUE AND deleted_at IS NULL
		GROUP BY class_id
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var classID string
		var cnt int
		if err := rows.Scan(&classID, &cnt); err != nil {
			return nil, err
		}
		counts[classID] = cnt
	}
	return counts, rows.Err()
}

func (r *repository) CheckClassReadAccess(ctx context.Context, userID, userRole, classID string) (bool, error) {
	if userRole == "admin" {
		return true, nil
	}
	if userRole != "teacher" {
		return false, nil
	}
	query := `
		SELECT 1
		FROM classes c
		JOIN teachers t ON t.user_id = ? AND t.deleted_at IS NULL
		WHERE c.id = ? AND c.deleted_at IS NULL
		  AND (
			c.homeroom_teacher_id = t.id
			OR EXISTS (
				SELECT 1 FROM teacher_subject_classes tsc
				WHERE tsc.class_id = c.id AND tsc.teacher_id = t.id AND tsc.deleted_at IS NULL
			)
		  )
		LIMIT 1
	`
	var exists int
	err := r.db.QueryRowContext(ctx, query, userID, classID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return exists == 1, nil
}

func (r *repository) GetStudentsInClass(ctx context.Context, classID string) ([]*ClassStudentResponse, error) {
	query := `
		SELECT
			sc.id,
			sc.student_id,
			sc.class_id,
			sc.academic_year_id,
			sc.is_active,
			COALESCE(s.nis, ''),
			COALESCE(s.full_name, ''),
			COALESCE(s.gender, ''),
			COALESCE(s.photo, ''),
			sc.created_at
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id AND s.deleted_at IS NULL
		WHERE sc.class_id = ? AND sc.is_active = TRUE AND sc.deleted_at IS NULL
		ORDER BY s.full_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*ClassStudentResponse
	for rows.Next() {
		var item ClassStudentResponse
		var storagePath string
		if err := rows.Scan(
			&item.ID,
			&item.StudentID,
			&item.ClassID,
			&item.AcademicYearID,
			&item.IsActive,
			&item.NIS,
			&item.StudentName,
			&item.Gender,
			&storagePath,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.FullName = item.StudentName
		if storagePath != "" {
			item.Photo = storagePath
		}
		result = append(result, &item)
	}
	if result == nil {
		result = []*ClassStudentResponse{}
	}
	return result, rows.Err()
}

func (r *repository) AddStudentToClass(ctx context.Context, classID, studentID, academicYearID string) (*ClassStudentResponse, error) {
	var exists int
	if err := r.db.QueryRowContext(ctx, "SELECT 1 FROM students WHERE id = ? AND deleted_at IS NULL LIMIT 1", studentID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, err
	}

	id := uuid.New().String()
	now := time.Now()
	query := `
		INSERT INTO student_classes (id, student_id, class_id, academic_year_id, is_active, created_at, deleted_at)
		VALUES (?, ?, ?, ?, TRUE, ?, NULL)
		ON DUPLICATE KEY UPDATE
			class_id = VALUES(class_id),
			is_active = TRUE,
			deleted_at = NULL
	`
	if _, err := r.db.ExecContext(ctx, query, id, studentID, classID, academicYearID, now); err != nil {
		return nil, err
	}

	var resp ClassStudentResponse
	var storagePath string
	fetchQuery := `
		SELECT
			sc.id, sc.student_id, sc.class_id, sc.academic_year_id, sc.is_active,
			COALESCE(s.nis, ''), COALESCE(s.full_name, ''), COALESCE(s.gender, ''),
			COALESCE(s.photo, ''), sc.created_at
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id
		WHERE sc.student_id = ? AND sc.academic_year_id = ? AND sc.deleted_at IS NULL
		LIMIT 1
	`
	if err := r.db.QueryRowContext(ctx, fetchQuery, studentID, academicYearID).Scan(
		&resp.ID, &resp.StudentID, &resp.ClassID, &resp.AcademicYearID, &resp.IsActive,
		&resp.NIS, &resp.StudentName, &resp.Gender, &storagePath, &resp.CreatedAt,
	); err != nil {
		return nil, err
	}
	resp.FullName = resp.StudentName
	if storagePath != "" {
		resp.Photo = storagePath
	}
	return &resp, nil
}

func (r *repository) RemoveStudentFromClass(ctx context.Context, classID, studentID string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM student_classes WHERE class_id = ? AND student_id = ?", classID, studentID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrStudentNotFound
	}
	return nil
}

func (r *repository) ImportStudentsByNIS(ctx context.Context, classID, academicYearID string, rows []ImportClassStudentsRow) (*ImportClassStudentsResponse, error) {
	var className string
	if err := r.db.QueryRowContext(ctx, "SELECT class_name FROM classes WHERE id = ? AND deleted_at IS NULL LIMIT 1", classID).Scan(&className); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	assigned := []map[string]string{}
	newStudents := []map[string]string{}
	conflicts := []map[string]string{}
	errorRows := []map[string]string{}

	for _, row := range rows {
		if row.NIS == "" {
			errorRows = append(errorRows, map[string]string{"name": row.Name, "kelas": row.Kelas, "jurusan": row.Jurusan, "reason": "NIS kosong"})
			continue
		}

		var studentID, fullName string
		err := r.db.QueryRowContext(ctx, "SELECT id, full_name FROM students WHERE nis = ? AND deleted_at IS NULL LIMIT 1", row.NIS).Scan(&studentID, &fullName)
		if errors.Is(err, sql.ErrNoRows) {
			newStudents = append(newStudents, map[string]string{"nis": row.NIS, "name": row.Name, "kelas": row.Kelas, "jurusan": row.Jurusan})
			continue
		}
		if err != nil {
			return nil, err
		}

		var existingClassID string
		err = r.db.QueryRowContext(ctx, "SELECT class_id FROM student_classes WHERE student_id = ? AND academic_year_id = ? AND deleted_at IS NULL LIMIT 1", studentID, academicYearID).Scan(&existingClassID)
		if err == nil && existingClassID == classID {
			conflicts = append(conflicts, map[string]string{"nis": row.NIS, "name": fullName, "kelas": row.Kelas, "jurusan": row.Jurusan})
			continue
		} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		if _, err := r.AddStudentToClass(ctx, classID, studentID, academicYearID); err != nil {
			return nil, err
		}
		assigned = append(assigned, map[string]string{"nis": row.NIS, "name": fullName, "kelas": row.Kelas, "jurusan": row.Jurusan})
	}

	return &ImportClassStudentsResponse{
		ClassID:        classID,
		ClassName:      className,
		AcademicYearID: academicYearID,
		Summary: map[string]int{
			"total_processed":   len(rows),
			"assigned_count":    len(assigned),
			"new_student_count": len(newStudents),
			"conflict_count":    len(conflicts),
			"error_count":       len(errorRows),
		},
		Details: map[string]interface{}{
			"assigned":     assigned,
			"new_students": newStudents,
			"conflicts":    conflicts,
			"errors":       errorRows,
		},
	}, nil
}

func (r *repository) GetTeacherSubjectsInClass(ctx context.Context, classID string) ([]*ClassTeacherSubjectResponse, error) {
	query := `
		SELECT
			tsc.id,
			tsc.teacher_id,
			tsc.subject_id,
			tsc.class_id,
			tsc.academic_year_id,
			COALESCE(tsc.classroom, ''),
			tsc.status,
			COALESCE(t.full_name, ''),
			COALESCE(sub.name, ''),
			COALESCE(sub.code, ''),
			tsc.created_at
		FROM teacher_subject_classes tsc
		LEFT JOIN teachers t ON t.id = tsc.teacher_id
		LEFT JOIN subjects sub ON sub.id = tsc.subject_id
		WHERE tsc.class_id = ? AND tsc.deleted_at IS NULL
		ORDER BY tsc.created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*ClassTeacherSubjectResponse
	for rows.Next() {
		var item ClassTeacherSubjectResponse
		if err := rows.Scan(
			&item.ID, &item.TeacherID, &item.SubjectID, &item.ClassID, &item.AcademicYearID,
			&item.Classroom, &item.Status, &item.TeacherName, &item.SubjectName, &item.SubjectCode, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, &item)
	}
	if list == nil {
		list = []*ClassTeacherSubjectResponse{}
	}
	return list, rows.Err()
}

func (r *repository) AddTeacherSubjectToClass(ctx context.Context, classID string, req AddTeacherSubjectRequest) (*ClassTeacherSubjectResponse, error) {
	var existingID string
	var deletedAt sql.NullTime
	checkQuery := `
		SELECT id, deleted_at
		FROM teacher_subject_classes
		WHERE subject_id = ? AND class_id = ? AND academic_year_id = ?
		LIMIT 1
	`
	err := r.db.QueryRowContext(ctx, checkQuery, req.SubjectID, classID, req.AcademicYearID).Scan(&existingID, &deletedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	status := req.Status
	if status == "" {
		status = "Aktif"
	}

	assignmentID := existingID
	if err == nil {
		if !deletedAt.Valid {
			return nil, ErrTeacherSubjectConflict
		}
		updateQuery := `
			UPDATE teacher_subject_classes
			SET teacher_id = ?, classroom = ?, status = ?, deleted_at = NULL
			WHERE id = ?
		`
		if _, err := r.db.ExecContext(ctx, updateQuery, req.TeacherID, req.Classroom, status, existingID); err != nil {
			return nil, err
		}
	} else {
		assignmentID = uuid.New().String()
		insertQuery := `
			INSERT INTO teacher_subject_classes (id, teacher_id, subject_id, class_id, academic_year_id, classroom, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
		`
		if _, err := r.db.ExecContext(ctx, insertQuery, assignmentID, req.TeacherID, req.SubjectID, classID, req.AcademicYearID, req.Classroom, status); err != nil {
			return nil, err
		}
	}

	list, err := r.GetTeacherSubjectsInClass(ctx, classID)
	if err != nil {
		return nil, err
	}
	for _, item := range list {
		if item.ID == assignmentID {
			return item, nil
		}
	}
	return &ClassTeacherSubjectResponse{
		ID:             assignmentID,
		TeacherID:      req.TeacherID,
		SubjectID:      req.SubjectID,
		ClassID:        classID,
		AcademicYearID: req.AcademicYearID,
		Classroom:      req.Classroom,
		Status:         status,
		CreatedAt:      time.Now(),
	}, nil
}

func (r *repository) RemoveTeacherSubjectFromClass(ctx context.Context, classID, assignmentID string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM teacher_subject_classes WHERE id = ? AND class_id = ?", assignmentID, classID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrClassNotFound
	}
	return nil
}
