package question_bank

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Repository interface {
	GetTeacherIDByUserID(ctx context.Context, userID string) (string, error)
	GetTopics(ctx context.Context, teacherID string) ([]TopicDTO, error)
	CreateTopic(ctx context.Context, teacherID, name string) (*TopicDTO, error)
	UpdateTopic(ctx context.Context, teacherID, topicID, name string) (*TopicDTO, error)
	DeleteTopic(ctx context.Context, teacherID, topicID string) error

	GetQuestions(ctx context.Context, teacherID string, topicName, questionType, searchQuery string) ([]QuestionDTO, error)
	GetQuestionByID(ctx context.Context, teacherID, questionID string) (*QuestionDTO, error)
	CreateQuestion(ctx context.Context, teacherID string, req CreateQuestionRequest) (*QuestionDTO, error)
	UpdateQuestion(ctx context.Context, teacherID, questionID string, req UpdateQuestionRequest) (*QuestionDTO, error)
	DeleteQuestion(ctx context.Context, teacherID, questionID string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetTeacherIDByUserID(ctx context.Context, userID string) (string, error) {
	var teacherID string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM teachers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, userID).Scan(&teacherID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrUnauthorizedAccess
		}
		return "", fmt.Errorf("gagal mengambil ID profil guru: %w", err)
	}
	return teacherID, nil
}

// resolveTopicIDTx resolves topic_id. If reqTopicID is specified, it MUST be valid or return ErrTopicNotFound.
func (r *repository) resolveTopicIDTx(ctx context.Context, tx *sql.Tx, teacherID, reqTopicID, reqTopicName string) (string, error) {
	if strings.TrimSpace(reqTopicID) != "" {
		var validID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM question_bank_topics WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL LIMIT 1`, strings.TrimSpace(reqTopicID), teacherID).Scan(&validID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "", ErrTopicNotFound
			}
			return "", fmt.Errorf("gagal verifikasi topic_id: %w", err)
		}
		return validID, nil
	}

	trimmed := strings.TrimSpace(reqTopicName)
	if trimmed == "" || strings.EqualFold(trimmed, "Umum") {
		trimmed = "Semua Topik"
	}

	var topicID string
	err := tx.QueryRowContext(ctx, `SELECT id FROM question_bank_topics WHERE teacher_id = ? AND LOWER(name) = LOWER(?) AND deleted_at IS NULL LIMIT 1`, teacherID, trimmed).Scan(&topicID)
	if err == nil && topicID != "" {
		return topicID, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("gagal resolve topic ID: %w", err)
	}

	newID := uuid.New().String()
	query := `INSERT INTO question_bank_topics (id, teacher_id, name, created_at, updated_at) VALUES (?, ?, ?, NOW(), NOW())`
	if _, err := tx.ExecContext(ctx, query, newID, teacherID, trimmed); err != nil {
		return "", fmt.Errorf("gagal membuat topik otomatis: %w", err)
	}
	return newID, nil
}

func (r *repository) GetTopics(ctx context.Context, teacherID string) ([]TopicDTO, error) {
	query := `
		SELECT 
			t.id, t.name,
			(SELECT COUNT(*) FROM question_bank_items q WHERE q.topic_id = t.id AND q.teacher_id = t.teacher_id AND q.deleted_at IS NULL) as q_count
		FROM question_bank_topics t
		WHERE t.teacher_id = ? AND t.deleted_at IS NULL AND LOWER(t.name) NOT IN ('umum', 'semua topik')
		ORDER BY t.name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal query topik bank soal: %w", err)
	}
	defer rows.Close()

	var list []TopicDTO
	for rows.Next() {
		var top TopicDTO
		if err := rows.Scan(&top.ID, &top.Name, &top.QuestionsCount); err != nil {
			return nil, fmt.Errorf("gagal scan topik bank soal: %w", err)
		}
		list = append(list, top)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi topik bank soal: %w", err)
	}

	if list == nil {
		list = []TopicDTO{}
	}

	return list, nil
}

func (r *repository) CreateTopic(ctx context.Context, teacherID, name string) (*TopicDTO, error) {
	trimmed := strings.TrimSpace(name)
	if strings.EqualFold(trimmed, "Semua Topik") || strings.EqualFold(trimmed, "Umum") {
		return nil, ErrTopicAlreadyExists
	}

	var exists int
	err := r.db.QueryRowContext(ctx, `SELECT 1 FROM question_bank_topics WHERE teacher_id = ? AND LOWER(name) = LOWER(?) AND deleted_at IS NULL LIMIT 1`, teacherID, trimmed).Scan(&exists)
	if err == nil && exists == 1 {
		return nil, ErrTopicAlreadyExists
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("gagal meverifikasi duplikasi topik bank soal: %w", err)
	}

	id := uuid.New().String()
	query := `INSERT INTO question_bank_topics (id, teacher_id, name, created_at, updated_at) VALUES (?, ?, ?, NOW(), NOW())`
	if _, err := r.db.ExecContext(ctx, query, id, teacherID, trimmed); err != nil {
		return nil, fmt.Errorf("gagal membuat topik bank soal: %w", err)
	}

	return &TopicDTO{
		ID:             id,
		Name:           trimmed,
		QuestionsCount: 0,
	}, nil
}

func (r *repository) UpdateTopic(ctx context.Context, teacherID, topicID, name string) (*TopicDTO, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, ErrInvalidQuestionData
	}

	var currentName string
	err := r.db.QueryRowContext(ctx, `SELECT name FROM question_bank_topics WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL LIMIT 1`, topicID, teacherID).Scan(&currentName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTopicNotFound
		}
		return nil, fmt.Errorf("gagal verifikasi topik bank soal: %w", err)
	}

	var dup int
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM question_bank_topics WHERE teacher_id = ? AND LOWER(name) = LOWER(?) AND id <> ? AND deleted_at IS NULL LIMIT 1`, teacherID, trimmed, topicID).Scan(&dup)
	if err == nil && dup == 1 {
		return nil, ErrTopicAlreadyExists
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("gagal memeriksa duplikasi nama topik: %w", err)
	}

	if _, err := r.db.ExecContext(ctx, `UPDATE question_bank_topics SET name = ?, updated_at = NOW() WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL`, trimmed, topicID, teacherID); err != nil {
		return nil, fmt.Errorf("gagal memperbarui topik bank soal: %w", err)
	}

	var count int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM question_bank_items WHERE topic_id = ? AND teacher_id = ? AND deleted_at IS NULL`, topicID, teacherID).Scan(&count)

	return &TopicDTO{
		ID:             topicID,
		Name:           trimmed,
		QuestionsCount: count,
	}, nil
}

func (r *repository) DeleteTopic(ctx context.Context, teacherID, topicID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi hapus topik: %w", err)
	}
	defer tx.Rollback()

	var topicName string
	err = tx.QueryRowContext(ctx, `SELECT name FROM question_bank_topics WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL LIMIT 1`, topicID, teacherID).Scan(&topicName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTopicNotFound
		}
		return fmt.Errorf("gagal verifikasi topik bank soal: %w", err)
	}

	var count int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM question_bank_items WHERE topic_id = ? AND teacher_id = ? AND deleted_at IS NULL`, topicID, teacherID).Scan(&count)
	if err != nil {
		return fmt.Errorf("gagal memeriksa penggunaan topik: %w", err)
	}
	if count > 0 {
		return ErrTopicInUse
	}

	_, err = tx.ExecContext(ctx, `UPDATE question_bank_topics SET deleted_at = NOW() WHERE id = ? AND teacher_id = ?`, topicID, teacherID)
	if err != nil {
		return fmt.Errorf("gagal menghapus topik bank soal: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal commit transaksi hapus topik: %w", err)
	}

	return nil
}

func (r *repository) GetQuestions(ctx context.Context, teacherID string, topicName, questionType, searchQuery string) ([]QuestionDTO, error) {
	query := `
		SELECT 
			q.id, q.teacher_id, q.topic_id, t.name as topic_name, q.question_type, q.question_text,
			COALESCE(q.question_image, ''), COALESCE(q.options, '[]'), COALESCE(q.correct_answer, ''), COALESCE(q.answer_guide, ''),
			q.points, q.created_at
		FROM question_bank_items q
		JOIN question_bank_topics t ON t.id = q.topic_id
		WHERE q.teacher_id = ? AND q.deleted_at IS NULL AND t.deleted_at IS NULL
	`
	var args []any
	args = append(args, teacherID)

	if strings.TrimSpace(topicName) != "" && !strings.EqualFold(topicName, "Semua Topik") {
		query += ` AND (t.id = ? OR LOWER(t.name) = LOWER(?))`
		args = append(args, strings.TrimSpace(topicName), strings.TrimSpace(topicName))
	}

	if strings.TrimSpace(questionType) != "" && !strings.EqualFold(questionType, "Semua Tipe") {
		query += ` AND LOWER(q.question_type) = LOWER(?)`
		args = append(args, strings.TrimSpace(questionType))
	}

	if strings.TrimSpace(searchQuery) != "" {
		query += ` AND LOWER(q.question_text) LIKE ?`
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(searchQuery))+"%")
	}

	query += ` ORDER BY q.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query butir soal bank soal: %w", err)
	}
	defer rows.Close()

	var list []QuestionDTO
	for rows.Next() {
		var q QuestionDTO
		var optStr sql.NullString
		err := rows.Scan(
			&q.ID, &q.TeacherID, &q.TopicID, &q.TopicName, &q.QuestionType, &q.QuestionText,
			&q.QuestionImage, &optStr, &q.CorrectAnswer, &q.AnswerGuide,
			&q.Points, &q.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan butir soal bank soal: %w", err)
		}

		if optStr.Valid && strings.TrimSpace(optStr.String) != "" && optStr.String != "[]" {
			if err := json.Unmarshal([]byte(optStr.String), &q.Options); err != nil {
				return nil, fmt.Errorf("gagal parse opsi soal: %w", err)
			}
		}
		if q.Options == nil {
			q.Options = []OptionDTO{}
		}

		list = append(list, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi butir soal bank soal: %w", err)
	}

	if list == nil {
		list = []QuestionDTO{}
	}

	return list, nil
}

func (r *repository) GetQuestionByID(ctx context.Context, teacherID, questionID string) (*QuestionDTO, error) {
	query := `
		SELECT 
			q.id, q.teacher_id, q.topic_id, t.name as topic_name, q.question_type, q.question_text,
			COALESCE(q.question_image, ''), COALESCE(q.options, '[]'), COALESCE(q.correct_answer, ''), COALESCE(q.answer_guide, ''),
			q.points, q.created_at
		FROM question_bank_items q
		JOIN question_bank_topics t ON t.id = q.topic_id
		WHERE q.id = ? AND q.teacher_id = ? AND q.deleted_at IS NULL AND t.deleted_at IS NULL
		LIMIT 1
	`
	var q QuestionDTO
	var optStr sql.NullString

	err := r.db.QueryRowContext(ctx, query, questionID, teacherID).Scan(
		&q.ID, &q.TeacherID, &q.TopicID, &q.TopicName, &q.QuestionType, &q.QuestionText,
		&q.QuestionImage, &optStr, &q.CorrectAnswer, &q.AnswerGuide,
		&q.Points, &q.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, fmt.Errorf("gagal mengambil detail butir soal bank soal: %w", err)
	}

	if optStr.Valid && strings.TrimSpace(optStr.String) != "" && optStr.String != "[]" {
		if err := json.Unmarshal([]byte(optStr.String), &q.Options); err != nil {
			return nil, fmt.Errorf("gagal parse opsi soal: %w", err)
		}
	}
	if q.Options == nil {
		q.Options = []OptionDTO{}
	}

	return &q, nil
}

func (r *repository) CreateQuestion(ctx context.Context, teacherID string, req CreateQuestionRequest) (*QuestionDTO, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal transaksi buat soal: %w", err)
	}
	defer tx.Rollback()

	id := uuid.New().String()

	topicID, err := r.resolveTopicIDTx(ctx, tx, teacherID, req.TopicID, req.TopicName)
	if err != nil {
		return nil, err
	}

	var optVal any = nil
	if len(req.Options) > 0 {
		b, err := json.Marshal(req.Options)
		if err != nil {
			return nil, fmt.Errorf("gagal marshal opsi soal: %w", err)
		}
		optVal = string(b)
	}

	var imgVal any = nil
	if strings.TrimSpace(req.QuestionImage) != "" {
		imgVal = strings.TrimSpace(req.QuestionImage)
	}

	var correctVal any = nil
	if strings.TrimSpace(req.CorrectAnswer) != "" {
		correctVal = strings.TrimSpace(req.CorrectAnswer)
	}

	var guideVal any = nil
	if strings.TrimSpace(req.AnswerGuide) != "" {
		guideVal = strings.TrimSpace(req.AnswerGuide)
	}

	query := `
		INSERT INTO question_bank_items (
			id, teacher_id, topic_id, question_type, question_text, question_image,
			options, correct_answer, answer_guide, points, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`
	_, err = tx.ExecContext(ctx, query,
		id, teacherID, topicID, req.QuestionType, req.QuestionText, imgVal,
		optVal, correctVal, guideVal, req.Points,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat butir soal bank soal: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi buat soal: %w", err)
	}

	return r.GetQuestionByID(ctx, teacherID, id)
}

func (r *repository) UpdateQuestion(ctx context.Context, teacherID, questionID string, req UpdateQuestionRequest) (*QuestionDTO, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal transaksi update soal: %w", err)
	}
	defer tx.Rollback()

	// Verify question exists & owned by teacher first
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM question_bank_items WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL LIMIT 1`, questionID, teacherID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, fmt.Errorf("gagal verifikasi keberadaan butir soal: %w", err)
	}

	topicID, err := r.resolveTopicIDTx(ctx, tx, teacherID, req.TopicID, req.TopicName)
	if err != nil {
		return nil, err
	}

	var optVal any = nil
	if len(req.Options) > 0 {
		b, err := json.Marshal(req.Options)
		if err != nil {
			return nil, fmt.Errorf("gagal marshal opsi soal: %w", err)
		}
		optVal = string(b)
	}

	var imgVal any = nil
	if strings.TrimSpace(req.QuestionImage) != "" {
		imgVal = strings.TrimSpace(req.QuestionImage)
	}

	var correctVal any = nil
	if strings.TrimSpace(req.CorrectAnswer) != "" {
		correctVal = strings.TrimSpace(req.CorrectAnswer)
	}

	var guideVal any = nil
	if strings.TrimSpace(req.AnswerGuide) != "" {
		guideVal = strings.TrimSpace(req.AnswerGuide)
	}

	query := `
		UPDATE question_bank_items SET 
			topic_id = ?, question_type = ?, question_text = ?, question_image = ?,
			options = ?, correct_answer = ?, answer_guide = ?, points = ?, updated_at = NOW()
		WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL
	`
	_, err = tx.ExecContext(ctx, query, topicID, req.QuestionType, req.QuestionText, imgVal, optVal, correctVal, guideVal, req.Points, questionID, teacherID)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui butir soal bank soal: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi update soal: %w", err)
	}

	return r.GetQuestionByID(ctx, teacherID, questionID)
}

func (r *repository) DeleteQuestion(ctx context.Context, teacherID, questionID string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE question_bank_items SET deleted_at = NOW() WHERE id = ? AND teacher_id = ? AND deleted_at IS NULL`, questionID, teacherID)
	if err != nil {
		return fmt.Errorf("gagal menghapus butir soal bank soal: %w", err)
	}
	rowsAff, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa status hapus butir soal: %w", err)
	}
	if rowsAff == 0 {
		return ErrQuestionNotFound
	}
	return nil
}
