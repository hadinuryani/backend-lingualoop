package material

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error)
	GetMaterialsByClassID(ctx context.Context, classID string, pagination Pagination, subjectID ...string) ([]MaterialResponse, int, error)
	GetMaterialByID(ctx context.Context, materialID string) (*MaterialResponse, error)
	GetClassTopics(ctx context.Context, classID string, subjectID ...string) ([]TopicResponse, error)

	CreateMaterial(ctx context.Context, classID, userID string, req CreateMaterialRequest) (*MaterialResponse, error)
	UpdateMaterial(ctx context.Context, materialID string, req UpdateMaterialRequest) (*MaterialResponse, error)
	DeleteMaterial(ctx context.Context, materialID string) error

	CreateTopic(ctx context.Context, classID, name string, subjectID ...string) (*TopicResponse, error)
	TopicExists(ctx context.Context, classID, name string, subjectID ...string) (bool, error)
	RenameTopic(ctx context.Context, classID, oldTopic, newTopic string) error
	DeleteTopic(ctx context.Context, classID, topic string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error) {
	if userRole == RoleAdmin {
		return true, nil
	}

	if userRole == RoleTeacher {
		query := `
			SELECT 1 FROM classes c 
			WHERE c.id = ? AND c.deleted_at IS NULL AND (
				EXISTS (
					SELECT 1 FROM teachers t
					WHERE t.id = c.homeroom_teacher_id AND t.user_id = ? AND t.deleted_at IS NULL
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

func (r *repository) GetMaterialsByClassID(ctx context.Context, classID string, pagination Pagination, subjectID ...string) ([]MaterialResponse, int, error) {
	subjFilter := ""
	if len(subjectID) > 0 {
		subjFilter = strings.TrimSpace(subjectID[0])
	}

	whereClause := "WHERE mc.class_id = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL"
	args := []any{classID}
	if subjFilter != "" {
		whereClause += " AND m.subject_id = ?"
		args = append(args, subjFilter)
	}
	args = append(args, pagination.Limit, pagination.Offset)

	query := fmt.Sprintf(`
		SELECT 
			m.id, mc.class_id, COALESCE(m.subject_id, '') as subject_id, COALESCE(subj.name, 'Materi Umum') as subject_name,
			m.title, COALESCE(m.topic, 'Tidak ada topik') as topic, COALESCE(m.description, '') as description,
			t.user_id as teacher_user_id, COALESCE(t.full_name, u.full_name) as teacher_name, u.role as teacher_role, COALESCE(t.photo, '') as teacher_photo,
			m.created_at,
			COUNT(*) OVER() AS total_count
		FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		JOIN teachers t ON m.teacher_id = t.id
		JOIN users u ON t.user_id = u.id
		LEFT JOIN subjects subj ON m.subject_id = subj.id
		%s
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?
	`, whereClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query daftar materi: %w", err)
	}
	defer rows.Close()

	var list []MaterialResponse
	var materialIDs []string
	total := 0

	for rows.Next() {
		var mat MaterialResponse
		var teacherUserID, teacherName, teacherRole, teacherPhoto string
		var createdAt time.Time

		err := rows.Scan(
			&mat.ID, &mat.ClassID, &mat.SubjectID, &mat.SubjectName,
			&mat.Title, &mat.Topic, &mat.Description,
			&teacherUserID, &teacherName, &teacherRole, &teacherPhoto,
			&createdAt, &total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal scan materi: %w", err)
		}

		mat.Author = newAuthorDTO(teacherUserID, teacherName, teacherRole, teacherPhoto)
		mat.CreatedAt = createdAt
		mat.Date = createdAt.Format("02 Jan 2006 15:04")
		mat.Attachments = []MaterialFileDTO{}

		list = append(list, mat)
		materialIDs = append(materialIDs, mat.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal iterasi materi: %w", err)
	}

	// Edge-case Pagination Fix: If out-of-bounds page returns 0 rows, perform count fallback query
	if len(materialIDs) == 0 {
		var actualTotal int
		countArgs := []any{classID}
		countWhere := "WHERE mc.class_id = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL"
		if subjFilter != "" {
			countWhere += " AND m.subject_id = ?"
			countArgs = append(countArgs, subjFilter)
		}
		countQuery := fmt.Sprintf(`
			SELECT COUNT(*) 
			FROM materials m
			JOIN material_classes mc ON mc.material_id = m.id
			%s
		`, countWhere)
		if errCount := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&actualTotal); errCount == nil {
			total = actualTotal
		}
		return []MaterialResponse{}, total, nil
	}

	attachmentsMap, err := r.batchGetAttachments(ctx, materialIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal batch attachments: %w", err)
	}

	for i := range list {
		matID := list[i].ID
		if atts, ok := attachmentsMap[matID]; ok {
			list[i].Attachments = atts
		}
	}

	return list, total, nil
}

func (r *repository) GetMaterialByID(ctx context.Context, materialID string) (*MaterialResponse, error) {
	query := `
		SELECT 
			m.id, mc.class_id, COALESCE(m.subject_id, '') as subject_id, COALESCE(subj.name, 'Materi Umum') as subject_name,
			m.title, COALESCE(m.topic, 'Tidak ada topik') as topic, COALESCE(m.description, '') as description,
			t.user_id as teacher_user_id, COALESCE(t.full_name, u.full_name) as teacher_name, u.role as teacher_role, COALESCE(t.photo, '') as teacher_photo,
			m.created_at
		FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		JOIN teachers t ON m.teacher_id = t.id
		JOIN users u ON t.user_id = u.id
		LEFT JOIN subjects subj ON m.subject_id = subj.id
		WHERE m.id = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
		LIMIT 1
	`

	var mat MaterialResponse
	var teacherUserID, teacherName, teacherRole, teacherPhoto string
	var createdAt time.Time

	err := r.db.QueryRowContext(ctx, query, materialID).Scan(
		&mat.ID, &mat.ClassID, &mat.SubjectID, &mat.SubjectName,
		&mat.Title, &mat.Topic, &mat.Description,
		&teacherUserID, &teacherName, &teacherRole, &teacherPhoto,
		&createdAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMaterialNotFound
		}
		return nil, fmt.Errorf("gagal mengambil materi by ID: %w", err)
	}

	mat.Author = newAuthorDTO(teacherUserID, teacherName, teacherRole, teacherPhoto)
	mat.CreatedAt = createdAt
	mat.Date = createdAt.Format("02 Jan 2006 15:04")

	attachmentsMap, err := r.batchGetAttachments(ctx, []string{mat.ID})
	if err != nil {
		return nil, err
	}

	mat.Attachments = attachmentsMap[mat.ID]
	if mat.Attachments == nil {
		mat.Attachments = []MaterialFileDTO{}
	}

	return &mat, nil
}

// GetClassTopics retrieves topics from the dedicated topics table
func (r *repository) GetClassTopics(ctx context.Context, classID string, subjectID ...string) ([]TopicResponse, error) {
	subjFilter := ""
	if len(subjectID) > 0 {
		subjFilter = strings.TrimSpace(subjectID[0])
	}

	query := `
		SELECT id, name, sort_order
		FROM topics
		WHERE class_id = ? AND deleted_at IS NULL
	`
	args := []any{classID}
	if subjFilter != "" {
		query += ` AND subject_id = ?`
		args = append(args, subjFilter)
	}
	query += ` ORDER BY sort_order ASC, name ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query topik kelas: %w", err)
	}
	defer rows.Close()

	var topics []TopicResponse
	for rows.Next() {
		var t TopicResponse
		if err := rows.Scan(&t.ID, &t.Name, &t.SortOrder); err != nil {
			return nil, fmt.Errorf("gagal scan topik: %w", err)
		}
		topics = append(topics, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi topik: %w", err)
	}

	if topics == nil {
		topics = []TopicResponse{}
	}

	return topics, nil
}

// CreateTopic inserts a new topic into the topics table
func (r *repository) CreateTopic(ctx context.Context, classID, name string, subjectID ...string) (*TopicResponse, error) {
	topicID := uuid.New().String()
	var subjNull sql.NullString
	if len(subjectID) > 0 && strings.TrimSpace(subjectID[0]) != "" {
		subjNull = sql.NullString{String: strings.TrimSpace(subjectID[0]), Valid: true}
	}

	// Get next sort order
	var maxSort int
	sortQuery := `SELECT COALESCE(MAX(sort_order), 0) FROM topics WHERE class_id = ? AND deleted_at IS NULL`
	if err := r.db.QueryRowContext(ctx, sortQuery, classID).Scan(&maxSort); err != nil {
		return nil, fmt.Errorf("gagal mengambil sort order: %w", err)
	}

	query := `
		INSERT INTO topics (id, class_id, subject_id, name, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`
	if _, err := r.db.ExecContext(ctx, query, topicID, classID, subjNull, name, maxSort+1); err != nil {
		return nil, fmt.Errorf("gagal menyimpan topik: %w", err)
	}

	return &TopicResponse{
		ID:        topicID,
		Name:      name,
		SortOrder: maxSort + 1,
	}, nil
}

// TopicExists checks if a topic with the given name already exists for a class (and subject if provided)
func (r *repository) TopicExists(ctx context.Context, classID, name string, subjectID ...string) (bool, error) {
	subjFilter := ""
	if len(subjectID) > 0 {
		subjFilter = strings.TrimSpace(subjectID[0])
	}
	query := `SELECT 1 FROM topics WHERE class_id = ? AND name = ? AND deleted_at IS NULL`
	args := []any{classID, name}
	if subjFilter != "" {
		query += ` AND subject_id = ?`
		args = append(args, subjFilter)
	}
	query += ` LIMIT 1`
	var exists int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("gagal cek topik duplikat: %w", err)
	}
	return true, nil
}

func (r *repository) CreateMaterial(ctx context.Context, classID, userID string, req CreateMaterialRequest) (*MaterialResponse, error) {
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

	// 2. Fetch active Academic Year ID and Semester
	var academicYearID, semesterVal string
	queryAy := `
		SELECT id, CASE WHEN sem_genap_status != 'Belum Aktif' THEN 'GENAP' ELSE 'GANJIL' END AS semester
		FROM academic_years 
		WHERE status = 'Aktif' AND deleted_at IS NULL 
		ORDER BY created_at DESC LIMIT 1
	`
	if err := tx.QueryRowContext(ctx, queryAy).Scan(&academicYearID, &semesterVal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAcademicYearNotFound
		}
		return nil, fmt.Errorf("gagal mengambil tahun akademik aktif: %w", err)
	}
	if semesterVal == "" {
		return nil, ErrAcademicYearInvalid
	}

	// 3. Direct sql.NullString scan for subject assignment
	var subjectID sql.NullString
	if strings.TrimSpace(req.SubjectID) != "" {
		queryContext := `
			SELECT tsc.subject_id 
			FROM teacher_subject_classes tsc
			WHERE tsc.class_id = ? AND tsc.teacher_id = ? AND tsc.subject_id = ? AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
			LIMIT 1
		`
		err = tx.QueryRowContext(ctx, queryContext, classID, teacherID, strings.TrimSpace(req.SubjectID), academicYearID).Scan(&subjectID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				subjectID = sql.NullString{String: strings.TrimSpace(req.SubjectID), Valid: true}
			} else {
				return nil, fmt.Errorf("gagal verifikasi penugasan guru di kelas: %w", err)
			}
		}
	} else {
		queryContext := `
			SELECT tsc.subject_id 
			FROM teacher_subject_classes tsc
			WHERE tsc.class_id = ? AND tsc.teacher_id = ? AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
			LIMIT 1
		`
		err = tx.QueryRowContext(ctx, queryContext, classID, teacherID, academicYearID).Scan(&subjectID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				var isHomeroom int
				_ = tx.QueryRowContext(ctx, `SELECT 1 FROM classes WHERE id = ? AND homeroom_teacher_id = ? AND deleted_at IS NULL`, classID, teacherID).Scan(&isHomeroom)
				if isHomeroom != 1 {
					return nil, ErrTeacherNotAssignedToClass
				}
				subjectID = sql.NullString{Valid: false}
			} else {
				return nil, fmt.Errorf("gagal verifikasi penugasan guru di kelas: %w", err)
			}
		}
	}

	materialID := uuid.New().String()
	queryMat := `
		INSERT INTO materials (id, teacher_id, subject_id, academic_year_id, semester, title, topic, description, content_type, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'FILE', 'PUBLISHED', NOW(), NOW())
	`
	topicVal := strings.TrimSpace(req.Topic)
	if topicVal == "" {
		topicVal = "Tidak ada topik"
	} else {
		// Auto-ensure topic exists in topics table for consistency
		if exists, errExists := r.TopicExists(ctx, classID, topicVal, subjectID.String); errExists == nil && !exists {
			_, _ = r.CreateTopic(ctx, classID, topicVal, subjectID.String)
		}
	}

	if _, err := tx.ExecContext(ctx, queryMat, materialID, teacherID, subjectID, academicYearID, semesterVal, req.Title, topicVal, req.Description); err != nil {
		return nil, fmt.Errorf("gagal menyimpan materi: %w", err)
	}

	// Pivot Material Class
	mcID := uuid.New().String()
	queryMC := `INSERT INTO material_classes (id, material_id, class_id, created_at) VALUES (?, ?, ?, NOW())`
	if _, err := tx.ExecContext(ctx, queryMC, mcID, materialID, classID); err != nil {
		return nil, fmt.Errorf("gagal menghubungkan materi ke kelas: %w", err)
	}

	// Material Files
	if err := insertMaterialFiles(ctx, tx, materialID, req.Attachments); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return r.GetMaterialByID(ctx, materialID)
}

func (r *repository) UpdateMaterial(ctx context.Context, materialID string, req UpdateMaterialRequest) (*MaterialResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	topicVal := strings.TrimSpace(req.Topic)
	if topicVal == "" {
		topicVal = "Tidak ada topik"
	}

	queryMat := `
		UPDATE materials SET title = ?, topic = ?, description = ?, updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`
	res, err := tx.ExecContext(ctx, queryMat, req.Title, topicVal, req.Description, materialID)
	if err != nil {
		return nil, fmt.Errorf("gagal update materi: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("gagal memeriksa status update materi: %w", err)
	}
	if rowsAffected == 0 {
		return nil, ErrMaterialNotFound
	}

	// Delete old attachment files (table has no deleted_at column)
	if _, err := tx.ExecContext(ctx, `DELETE FROM material_files WHERE material_id = ?`, materialID); err != nil {
		return nil, fmt.Errorf("gagal mereset lampiran lama: %w", err)
	}

	if err := insertMaterialFiles(ctx, tx, materialID, req.Attachments); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return r.GetMaterialByID(ctx, materialID)
}

func (r *repository) DeleteMaterial(ctx context.Context, materialID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi hapus: %w", err)
	}
	defer tx.Rollback()

	queryMat := `UPDATE materials SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	res, err := tx.ExecContext(ctx, queryMat, materialID)
	if err != nil {
		return fmt.Errorf("gagal hapus materi: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa baris terpengaruh: %w", err)
	}
	if rows == 0 {
		return ErrMaterialNotFound
	}

	queryMC := `UPDATE material_classes SET deleted_at = NOW() WHERE material_id = ? AND deleted_at IS NULL`
	if _, err := tx.ExecContext(ctx, queryMC, materialID); err != nil {
		return fmt.Errorf("gagal hapus relasi materi kelas: %w", err)
	}

	// Delete associated material files (table has no deleted_at column)
	queryMF := `DELETE FROM material_files WHERE material_id = ?`
	if _, err := tx.ExecContext(ctx, queryMF, materialID); err != nil {
		return fmt.Errorf("gagal hapus file lampiran materi: %w", err)
	}

	return tx.Commit()
}

// RenameTopic renames a topic in both the topics table and materials.topic column
func (r *repository) RenameTopic(ctx context.Context, classID, oldTopic, newTopic string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi rename topik: %w", err)
	}
	defer tx.Rollback()

	// 1. Update the topics table
	queryTopics := `
		UPDATE topics SET name = ?, updated_at = NOW()
		WHERE class_id = ? AND name = ? AND deleted_at IS NULL
	`
	res, err := tx.ExecContext(ctx, queryTopics, newTopic, classID, oldTopic)
	if err != nil {
		return fmt.Errorf("gagal ubah nama topik: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa baris terpengaruh: %w", err)
	}
	if rows == 0 {
		return ErrTopicNotFound
	}

	// 2. Also update the materials.topic column for consistency
	queryMaterials := `
		UPDATE materials m
		JOIN material_classes mc ON mc.material_id = m.id
		SET m.topic = ?, m.updated_at = NOW()
		WHERE mc.class_id = ? AND m.topic = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
	`
	if _, err := tx.ExecContext(ctx, queryMaterials, newTopic, classID, oldTopic); err != nil {
		return fmt.Errorf("gagal sinkronisasi nama topik di materi: %w", err)
	}

	return tx.Commit()
}

// DeleteTopic soft-deletes a topic from the topics table and resets materials to default topic
func (r *repository) DeleteTopic(ctx context.Context, classID, topic string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi hapus topik: %w", err)
	}
	defer tx.Rollback()

	// 1. Soft-delete from topics table
	queryTopics := `
		UPDATE topics SET deleted_at = NOW()
		WHERE class_id = ? AND name = ? AND deleted_at IS NULL
	`
	res, err := tx.ExecContext(ctx, queryTopics, classID, topic)
	if err != nil {
		return fmt.Errorf("gagal hapus topik: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa baris terpengaruh: %w", err)
	}
	if rows == 0 {
		return ErrTopicNotFound
	}

	// 2. Reset materials.topic to default
	queryMaterials := `
		UPDATE materials m
		JOIN material_classes mc ON mc.material_id = m.id
		SET m.topic = 'Tidak ada topik', m.updated_at = NOW()
		WHERE mc.class_id = ? AND m.topic = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
	`
	if _, err := tx.ExecContext(ctx, queryMaterials, classID, topic); err != nil {
		return fmt.Errorf("gagal reset topik materi: %w", err)
	}

	return tx.Commit()
}

func insertMaterialFiles(ctx context.Context, tx *sql.Tx, materialID string, attachments []MaterialFileDTO) error {
	queryFile := `
		INSERT INTO material_files (id, material_id, file_url, file_name, file_type, file_size, sort_order, uploaded_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
	`
	for idx, att := range attachments {
		fileID := uuid.New().String()
		sizeBytes, err := parseSizeBytes(att.Size)
		if err != nil {
			return fmt.Errorf("gagal parse ukuran file '%s': %w", att.Name, err)
		}

		if _, err := tx.ExecContext(ctx, queryFile, fileID, materialID, att.URL, att.Name, att.Type, sizeBytes, idx+1); err != nil {
			return fmt.Errorf("gagal menyimpan file lampiran ke database: %w", err)
		}
	}
	return nil
}

func (r *repository) batchGetAttachments(ctx context.Context, materialIDs []string) (map[string][]MaterialFileDTO, error) {
	attachmentsMap := make(map[string][]MaterialFileDTO)
	if len(materialIDs) == 0 {
		return attachmentsMap, nil
	}

	inClause, args := buildInClause(materialIDs)
	query := fmt.Sprintf(`
		SELECT id, material_id, file_url, file_name, file_type, file_size, sort_order
		FROM material_files
		WHERE material_id IN (%s)
		ORDER BY sort_order ASC
	`, inClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query batch attachments: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var att MaterialFileDTO
		var matID string
		var sizeBytes int64

		if err := rows.Scan(&att.ID, &matID, &att.URL, &att.Name, &att.Type, &sizeBytes, &att.Size); err != nil {
			return nil, fmt.Errorf("gagal scan attachment: %w", err)
		}

		att.Size = formatSizeBytes(sizeBytes)
		attachmentsMap[matID] = append(attachmentsMap[matID], att)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi attachments: %w", err)
	}

	return attachmentsMap, nil
}

func parseSizeBytes(sizeStr string) (int64, error) {
	clean := strings.TrimSpace(sizeStr)
	if clean == "" || clean == "0" {
		return 0, nil
	}

	// 1. Try parsing directly as integer (raw bytes)
	if val, err := strconv.ParseInt(clean, 10, 64); err == nil {
		return val, nil
	}

	// 2. Try parsing float with unit (e.g. "1.5 MB", "500 KB", "100 B")
	var num float64
	var unit string
	if _, err := fmt.Sscanf(clean, "%f %s", &num, &unit); err == nil {
		unit = strings.ToUpper(strings.TrimSpace(unit))
		switch unit {
		case "B":
			return int64(num), nil
		case "KB":
			return int64(num * 1024), nil
		case "MB":
			return int64(num * 1024 * 1024), nil
		case "GB":
			return int64(num * 1024 * 1024 * 1024), nil
		case "TB":
			return int64(num * 1024 * 1024 * 1024 * 1024), nil
		}
	}

	// Default fallback to 0 B if unparseable, preventing API failures
	return 0, nil
}

func formatSizeBytes(bytes int64) string {
	if bytes <= 0 {
		return "0 B"
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}
