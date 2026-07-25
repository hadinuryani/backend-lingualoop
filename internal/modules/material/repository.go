package material

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	CheckClassAccess(ctx context.Context, userID string, userRole UserRole, classID string) (bool, error)
	GetMaterialsByClassID(ctx context.Context, classID string, pagination Pagination) ([]MaterialResponse, int, error)
	GetMaterialByID(ctx context.Context, materialID string) (*MaterialResponse, error)
	GetClassTopics(ctx context.Context, classID string) ([]string, error)

	CreateMaterial(ctx context.Context, classID, userID string, req CreateMaterialRequest) (*MaterialResponse, error)
	UpdateMaterial(ctx context.Context, materialID string, req UpdateMaterialRequest) (*MaterialResponse, error)
	DeleteMaterial(ctx context.Context, materialID string) error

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

func (r *repository) GetMaterialsByClassID(ctx context.Context, classID string, pagination Pagination) ([]MaterialResponse, int, error) {
	query := `
		SELECT 
			m.id, mc.class_id, COALESCE(m.subject_id, '') as subject_id, COALESCE(subj.name, 'Materi Umum') as subject_name,
			m.topic, m.title, COALESCE(m.description, '') as description,
			t.user_id as teacher_user_id, u.full_name as teacher_name, u.role as teacher_role,
			m.created_at,
			COUNT(*) OVER() AS total_count
		FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		JOIN teachers t ON m.teacher_id = t.id
		JOIN users u ON t.user_id = u.id
		LEFT JOIN subjects subj ON m.subject_id = subj.id
		WHERE mc.class_id = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, classID, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query materi kelas: %w", err)
	}
	defer rows.Close()

	var list []MaterialResponse
	var matIDs []string
	total := 0

	for rows.Next() {
		var mat MaterialResponse
		var teacherUserID, teacherName, teacherRole string
		var createdAt time.Time

		err := rows.Scan(
			&mat.ID, &mat.ClassID, &mat.SubjectID, &mat.SubjectName,
			&mat.Topic, &mat.Title, &mat.Description,
			&teacherUserID, &teacherName, &teacherRole,
			&createdAt, &total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal scan materi: %w", err)
		}

		mat.Author = newAuthorDTO(teacherUserID, teacherName, teacherRole)
		mat.CreatedAt = createdAt
		mat.Date = createdAt.Format("02 Jan 2006 15:04")
		mat.Attachments = []MaterialFileDTO{}

		list = append(list, mat)
		matIDs = append(matIDs, mat.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal iterasi materi: %w", err)
	}

	if len(matIDs) == 0 {
		return []MaterialResponse{}, 0, nil
	}

	attachmentsMap, err := r.batchGetMaterialFiles(ctx, matIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal batch material files: %w", err)
	}

	for i := range list {
		if atts, ok := attachmentsMap[list[i].ID]; ok {
			list[i].Attachments = atts
		}
	}

	return list, total, nil
}

func (r *repository) GetMaterialByID(ctx context.Context, materialID string) (*MaterialResponse, error) {
	query := `
		SELECT 
			m.id, mc.class_id, COALESCE(m.subject_id, '') as subject_id, COALESCE(subj.name, 'Materi Umum') as subject_name,
			m.topic, m.title, COALESCE(m.description, '') as description,
			t.user_id as teacher_user_id, u.full_name as teacher_name, u.role as teacher_role,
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
	var teacherUserID, teacherName, teacherRole string
	var createdAt time.Time

	err := r.db.QueryRowContext(ctx, query, materialID).Scan(
		&mat.ID, &mat.ClassID, &mat.SubjectID, &mat.SubjectName,
		&mat.Topic, &mat.Title, &mat.Description,
		&teacherUserID, &teacherName, &teacherRole,
		&createdAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMaterialNotFound
		}
		return nil, fmt.Errorf("gagal mengambil materi by ID: %w", err)
	}

	mat.Author = newAuthorDTO(teacherUserID, teacherName, teacherRole)
	mat.CreatedAt = createdAt
	mat.Date = createdAt.Format("02 Jan 2006 15:04")

	attachmentsMap, err := r.batchGetMaterialFiles(ctx, []string{mat.ID})
	if err != nil {
		return nil, err
	}
	mat.Attachments = attachmentsMap[mat.ID]
	if mat.Attachments == nil {
		mat.Attachments = []MaterialFileDTO{}
	}

	return &mat, nil
}

func (r *repository) GetClassTopics(ctx context.Context, classID string) ([]string, error) {
	query := `
		SELECT DISTINCT m.topic
		FROM materials m
		JOIN material_classes mc ON mc.material_id = m.id
		WHERE mc.class_id = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
	`
	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal query daftar topik: %w", err)
	}
	defer rows.Close()

	topicsMap := make(map[string]bool)

	for rows.Next() {
		var topic string
		if err := rows.Scan(&topic); err != nil {
			return nil, fmt.Errorf("gagal scan topik: %w", err)
		}
		if topic == "" {
			topic = "Tidak ada topik"
		}
		topicsMap[topic] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi topik: %w", err)
	}

	var topics []string
	for t := range topicsMap {
		topics = append(topics, t)
	}

	sort.Slice(topics, func(i, j int) bool {
		if topics[i] == "Tidak ada topik" {
			return true
		}
		if topics[j] == "Tidak ada topik" {
			return false
		}
		return topics[i] < topics[j]
	})

	return topics, nil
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

	// 2. Fetch active Academic Year ID
	var academicYearID string
	queryAy := `SELECT id FROM academic_years WHERE status = 'Aktif' AND deleted_at IS NULL LIMIT 1`
	if err := tx.QueryRowContext(ctx, queryAy).Scan(&academicYearID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAcademicYearNotFound
		}
		return nil, fmt.Errorf("gagal mengambil tahun akademik aktif: %w", err)
	}

	// 3. Direct sql.NullString scan for subject assignment
	var subjectID sql.NullString
	queryContext := `
		SELECT tsc.subject_id 
		FROM teacher_subject_classes tsc
		WHERE tsc.class_id = ? AND tsc.teacher_id = ? AND tsc.academic_year_id = ? AND tsc.deleted_at IS NULL
		LIMIT 1
	`
	err = tx.QueryRowContext(ctx, queryContext, classID, teacherID, academicYearID).Scan(&subjectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Check if teacher is homeroom teacher of this class
			var isHomeroom int
			_ = tx.QueryRowContext(ctx, `SELECT 1 FROM classes WHERE id = ? AND homeroom_teacher_id = ? AND deleted_at IS NULL`, classID, teacherID).Scan(&isHomeroom)
			if isHomeroom != 1 {
				return nil, ErrTeacherNotAssignedToClass
			}
			// Homeroom teacher creating general material -> subject_id IS NULL
			subjectID = sql.NullString{Valid: false}
		} else {
			return nil, fmt.Errorf("gagal verifikasi penugasan guru di kelas: %w", err)
		}
	}

	materialID := uuid.New().String()
	queryMat := `
		INSERT INTO materials (id, teacher_id, subject_id, academic_year_id, semester, title, topic, description, content_type, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'GANJIL', ?, ?, ?, 'FILE', 'PUBLISHED', NOW(), NOW())
	`
	topicVal := req.Topic
	if topicVal == "" {
		topicVal = "Tidak ada topik"
	}

	if _, err := tx.ExecContext(ctx, queryMat, materialID, teacherID, subjectID, academicYearID, req.Title, topicVal, req.Description); err != nil {
		return nil, fmt.Errorf("gagal menyimpan materi: %w", err)
	}

	// Pivot Material Class
	mcID := uuid.New().String()
	queryMC := `INSERT INTO material_classes (id, material_id, class_id, created_at) VALUES (?, ?, ?, NOW())`
	if _, err := tx.ExecContext(ctx, queryMC, mcID, materialID, classID); err != nil {
		return nil, fmt.Errorf("gagal menghubungkan materi ke kelas: %w", err)
	}

	// Insert Files/Attachments
	for idx, att := range req.Attachments {
		fileID := uuid.New().String()
		queryFile := `
			INSERT INTO material_files (id, material_id, file_url, file_name, file_type, file_size, sort_order, uploaded_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
		`
		sizeBytes := parseSizeBytes(att.Size)
		if _, err := tx.ExecContext(ctx, queryFile, fileID, materialID, att.URL, att.Name, att.Type, sizeBytes, idx+1); err != nil {
			return nil, fmt.Errorf("gagal menyimpan file materi: %w", err)
		}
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

	topicVal := req.Topic
	if topicVal == "" {
		topicVal = "Tidak ada topik"
	}

	queryMat := `UPDATE materials SET title = ?, topic = ?, description = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`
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

	// Replace Files
	if _, err := tx.ExecContext(ctx, `DELETE FROM material_files WHERE material_id = ?`, materialID); err != nil {
		return nil, fmt.Errorf("gagal mereset file materi lama: %w", err)
	}

	for idx, att := range req.Attachments {
		fileID := uuid.New().String()
		queryFile := `
			INSERT INTO material_files (id, material_id, file_url, file_name, file_type, file_size, sort_order, uploaded_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
		`
		sizeBytes := parseSizeBytes(att.Size)
		if _, err := tx.ExecContext(ctx, queryFile, fileID, materialID, att.URL, att.Name, att.Type, sizeBytes, idx+1); err != nil {
			return nil, fmt.Errorf("gagal menyimpan file materi baru: %w", err)
		}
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

	return tx.Commit()
}

func (r *repository) RenameTopic(ctx context.Context, classID, oldTopic, newTopic string) error {
	query := `
		UPDATE materials m
		JOIN material_classes mc ON mc.material_id = m.id
		SET m.topic = ?, m.updated_at = NOW()
		WHERE mc.class_id = ? AND m.topic = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
	`
	res, err := r.db.ExecContext(ctx, query, newTopic, classID, oldTopic)
	if err != nil {
		return fmt.Errorf("gagal mengubah nama topik: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa baris terpengaruh: %w", err)
	}
	if rows == 0 {
		return ErrTopicNotFound
	}
	return nil
}

func (r *repository) DeleteTopic(ctx context.Context, classID, topic string) error {
	query := `
		UPDATE materials m
		JOIN material_classes mc ON mc.material_id = m.id
		SET m.topic = 'Tidak ada topik', m.updated_at = NOW()
		WHERE mc.class_id = ? AND m.topic = ? AND m.deleted_at IS NULL AND mc.deleted_at IS NULL
	`
	res, err := r.db.ExecContext(ctx, query, classID, topic)
	if err != nil {
		return fmt.Errorf("gagal mereset topik materi: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa baris terpengaruh: %w", err)
	}
	if rows == 0 {
		return ErrTopicNotFound
	}
	return nil
}

func (r *repository) batchGetMaterialFiles(ctx context.Context, matIDs []string) (map[string][]MaterialFileDTO, error) {
	result := make(map[string][]MaterialFileDTO)
	if len(matIDs) == 0 {
		return result, nil
	}

	inClause, args := buildInClause(matIDs)
	query := fmt.Sprintf(`
		SELECT id, material_id, file_name, file_type, file_url, file_size 
		FROM material_files 
		WHERE material_id IN (%s)
		ORDER BY sort_order ASC
	`, inClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query batch material files: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var mf MaterialFileDTO
		var matID string
		var urlStr sql.NullString
		var sizeInt sql.NullInt64

		if err := rows.Scan(&mf.ID, &matID, &mf.Name, &mf.Type, &urlStr, &sizeInt); err != nil {
			return nil, fmt.Errorf("gagal scan material file: %w", err)
		}

		if urlStr.Valid {
			mf.URL = urlStr.String
		}
		if sizeInt.Valid && sizeInt.Int64 > 0 {
			mf.Size = formatBytes(sizeInt.Int64)
		}

		result[matID] = append(result[matID], mf)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi material files: %w", err)
	}

	return result, nil
}

func parseSizeBytes(sizeStr string) int64 {
	clean := strings.TrimSpace(sizeStr)
	if clean == "" {
		return 0
	}
	val, err := strconv.ParseInt(clean, 10, 64)
	if err == nil {
		return val
	}
	return 0
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
