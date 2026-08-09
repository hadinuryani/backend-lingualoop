package class

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

	// Teacher Subject Class (TSC) CRUD
	FindTSCByClassID(ctx context.Context, classID string) ([]TeacherSubjectClassResponse, error)
	CreateTSC(ctx context.Context, id, teacherID, subjectID, classID, academicYearID, classroom, status string) (*TeacherSubjectClassResponse, error)
	DeleteTSC(ctx context.Context, id string) error
	CheckTSCDuplicate(ctx context.Context, subjectID, classID, academicYearID string) (bool, error)

	// Student Class CRUD
	FindStudentsByClassID(ctx context.Context, classID string) ([]StudentClassResponse, error)
	AddStudentToClass(ctx context.Context, id, studentID, classID, academicYearID string) (*StudentClassResponse, error)
	RemoveStudentFromClass(ctx context.Context, classID, studentID string) error
	GetStudentCounts(ctx context.Context) (map[string]int, error)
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

// ==========================================
// Teacher Subject Class (TSC) CRUD
// ==========================================

func (r *repository) FindTSCByClassID(ctx context.Context, classID string) ([]TeacherSubjectClassResponse, error) {
	query := `
		SELECT id, teacher_id, subject_id, class_id, academic_year_id, 
		       COALESCE(classroom, ''), COALESCE(status, 'Aktif'),
		       DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%s') as created_at
		FROM teacher_subject_classes
		WHERE class_id = ? AND deleted_at IS NULL
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TeacherSubjectClassResponse
	for rows.Next() {
		var tsc TeacherSubjectClassResponse
		if err := rows.Scan(&tsc.ID, &tsc.TeacherID, &tsc.SubjectID, &tsc.ClassID,
			&tsc.AcademicYearID, &tsc.Classroom, &tsc.Status, &tsc.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, tsc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	if results == nil {
		results = []TeacherSubjectClassResponse{}
	}
	return results, nil
}

func (r *repository) CheckTSCDuplicate(ctx context.Context, subjectID, classID, academicYearID string) (bool, error) {
	var exists int
	err := r.db.QueryRowContext(ctx,
		`SELECT 1 FROM teacher_subject_classes WHERE subject_id = ? AND class_id = ? AND academic_year_id = ? AND deleted_at IS NULL LIMIT 1`,
		subjectID, classID, academicYearID,
	).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *repository) CreateTSC(ctx context.Context, id, teacherID, subjectID, classID, academicYearID, classroom, status string) (*TeacherSubjectClassResponse, error) {
	// Cek apakah sudah ada record untuk kombinasi (subject_id, class_id, academic_year_id)
	var existingID sql.NullString
	var isDeleted bool
	checkQuery := `
		SELECT id, (deleted_at IS NOT NULL) as is_deleted 
		FROM teacher_subject_classes 
		WHERE subject_id = ? AND class_id = ? AND academic_year_id = ? 
		LIMIT 1
	`
	err := r.db.QueryRowContext(ctx, checkQuery, subjectID, classID, academicYearID).Scan(&existingID, &isDeleted)
	if err == nil && existingID.Valid {
		if !isDeleted {
			return nil, ErrTSCDuplicate
		}
		// Restore soft-deleted record
		updateQuery := `
			UPDATE teacher_subject_classes 
			SET teacher_id = ?, classroom = ?, status = ?, deleted_at = NULL, created_at = NOW()
			WHERE id = ?
		`
		_, err = r.db.ExecContext(ctx, updateQuery, teacherID, classroom, status, existingID.String)
		if err != nil {
			return nil, fmt.Errorf("gagal mengaktifkan kembali penugasan: %w", err)
		}
		id = existingID.String
	} else {
		// Insert new record
		query := `
			INSERT INTO teacher_subject_classes (id, teacher_id, subject_id, class_id, academic_year_id, classroom, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
		`
		_, err = r.db.ExecContext(ctx, query, id, teacherID, subjectID, classID, academicYearID, classroom, status)
		if err != nil {
			return nil, fmt.Errorf("gagal membuat penugasan guru-mapel: %w", err)
		}
	}

	// Read back the created/restored record
	var tsc TeacherSubjectClassResponse
	readQuery := `
		SELECT id, teacher_id, subject_id, class_id, academic_year_id, 
		       COALESCE(classroom, ''), COALESCE(status, 'Aktif'),
		       DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%s') as created_at
		FROM teacher_subject_classes
		WHERE id = ? LIMIT 1
	`
	err = r.db.QueryRowContext(ctx, readQuery, id).Scan(
		&tsc.ID, &tsc.TeacherID, &tsc.SubjectID, &tsc.ClassID,
		&tsc.AcademicYearID, &tsc.Classroom, &tsc.Status, &tsc.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca data penugasan: %w", err)
	}
	return &tsc, nil
}

func (r *repository) DeleteTSC(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE teacher_subject_classes SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrTSCNotFound
	}
	return nil
}

// ==========================================
// Student Class CRUD Implementation
// ==========================================

func (r *repository) FindStudentsByClassID(ctx context.Context, classID string) ([]StudentClassResponse, error) {
	query := `
		SELECT sc.id, sc.student_id, sc.class_id, sc.academic_year_id, sc.is_active,
		       DATE_FORMAT(sc.created_at, '%Y-%m-%dT%H:%i:%s') as created_at,
		       COALESCE(s.full_name, u.full_name, '') as student_name,
		       COALESCE(s.nis, '') as nis,
		       COALESCE(s.gender, '') as gender,
		       COALESCE(s.photo, '') as photo
		FROM student_classes sc
		JOIN students s ON s.id = sc.student_id
		JOIN users u ON u.id = s.user_id
		WHERE sc.class_id = ? AND sc.is_active = 1 AND sc.deleted_at IS NULL AND s.deleted_at IS NULL
		ORDER BY s.full_name ASC, u.full_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []StudentClassResponse
	for rows.Next() {
		var sc StudentClassResponse
		var stName, nis, gender, photo sql.NullString
		if err := rows.Scan(
			&sc.ID, &sc.StudentID, &sc.ClassID, &sc.AcademicYearID, &sc.IsActive, &sc.CreatedAt,
			&stName, &nis, &gender, &photo,
		); err != nil {
			return nil, err
		}
		if stName.Valid {
			sc.StudentName = stName.String
		}
		if nis.Valid {
			sc.NIS = nis.String
		}
		if gender.Valid {
			sc.Gender = gender.String
		}
		if photo.Valid {
			sc.Photo = photo.String
		}
		results = append(results, sc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	if results == nil {
		results = []StudentClassResponse{}
	}
	return results, nil
}

func (r *repository) AddStudentToClass(ctx context.Context, id, studentID, classID, academicYearID string) (*StudentClassResponse, error) {
	var existingClassID string
	var existingID string
	var isDeleted bool
	checkQuery := `
		SELECT id, class_id, (deleted_at IS NOT NULL) as is_deleted
		FROM student_classes
		WHERE student_id = ? AND academic_year_id = ?
		LIMIT 1
	`
	err := r.db.QueryRowContext(ctx, checkQuery, studentID, academicYearID).Scan(&existingID, &existingClassID, &isDeleted)
	if err == nil && existingID != "" {
		if !isDeleted {
			return nil, ErrStudentAlreadyInClass
		}
		updateQuery := `
			UPDATE student_classes 
			SET class_id = ?, is_active = 1, deleted_at = NULL, created_at = NOW()
			WHERE id = ?
		`
		_, err = r.db.ExecContext(ctx, updateQuery, classID, existingID)
		if err != nil {
			return nil, fmt.Errorf("gagal mengaktifkan kembali pendaftaran siswa: %w", err)
		}
		id = existingID
	} else {
		insertQuery := `
			INSERT INTO student_classes (id, student_id, class_id, academic_year_id, is_active, created_at)
			VALUES (?, ?, ?, ?, 1, NOW())
		`
		_, err = r.db.ExecContext(ctx, insertQuery, id, studentID, classID, academicYearID)
		if err != nil {
			return nil, fmt.Errorf("gagal menambahkan siswa ke kelas: %w", err)
		}
	}

	var sc StudentClassResponse
	readQuery := `
		SELECT id, student_id, class_id, academic_year_id, is_active,
		       DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%s') as created_at
		FROM student_classes
		WHERE id = ? LIMIT 1
	`
	err = r.db.QueryRowContext(ctx, readQuery, id).Scan(&sc.ID, &sc.StudentID, &sc.ClassID, &sc.AcademicYearID, &sc.IsActive, &sc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca data pendaftaran siswa: %w", err)
	}
	return &sc, nil
}

func (r *repository) RemoveStudentFromClass(ctx context.Context, classID, studentID string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE student_classes SET is_active = 0, deleted_at = NOW() WHERE class_id = ? AND student_id = ? AND deleted_at IS NULL`, classID, studentID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrStudentClassNotFound
	}
	return nil
}

func (r *repository) GetStudentCounts(ctx context.Context) (map[string]int, error) {
	query := `
		SELECT class_id, COUNT(*) as total
		FROM student_classes
		WHERE is_active = 1 AND deleted_at IS NULL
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
		var total int
		if err := rows.Scan(&classID, &total); err != nil {
			return nil, err
		}
		counts[classID] = total
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

