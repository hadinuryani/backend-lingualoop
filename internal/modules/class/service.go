package class

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context) ([]*ClassResponse, error)
	GetByID(ctx context.Context, id string) (*ClassResponse, error)
	Create(ctx context.Context, req ClassRequest) (*ClassResponse, error)
	CreateBatch(ctx context.Context, req ClassBatchRequest) ([]*ClassResponse, error)
	Update(ctx context.Context, id string, req ClassUpdateRequest) (*ClassResponse, error)
	Delete(ctx context.Context, id string) error

	// Teacher Subject Class CRUD
	GetTeacherSubjectsInClass(ctx context.Context, classID string) ([]TeacherSubjectClassResponse, error)
	AssignTeacherSubject(ctx context.Context, classID string, req AssignTeacherSubjectRequest) (*TeacherSubjectClassResponse, error)
	RemoveTeacherSubject(ctx context.Context, id string) error

	// Student Class CRUD
	GetStudentsInClass(ctx context.Context, classID string) ([]StudentClassResponse, error)
	AddStudentToClass(ctx context.Context, classID string, req AddStudentToClassRequest) (*StudentClassResponse, error)
	RemoveStudentFromClass(ctx context.Context, classID, studentID string) error
	GetStudentCounts(ctx context.Context) (map[string]int, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

var levelNames = map[string]string{
	"lvl-10": "X",
	"lvl-11": "XI",
	"lvl-12": "XII",
}

func getLevelName(levelID string) string {
	if name, ok := levelNames[levelID]; ok {
		return name
	}
	return levelID // Fallback
}

// generateClassNames logic is removed as we now generate by GradeLevel and ClassNumber

func (s *service) GetAll(ctx context.Context) ([]*ClassResponse, error) {
	classes, err := s.repo.FindAll(ctx)
	if err != nil {
		slog.Error("Failed to query classes", "error", err)
		return nil, ErrSystemFail
	}

	var responses []*ClassResponse
	for _, c := range classes {
		responses = append(responses, mapEntityToDTO(c))
	}
	if responses == nil {
		responses = []*ClassResponse{}
	}
	return responses, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*ClassResponse, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrClassNotFound) {
			return nil, ErrClassNotFound
		}
		slog.Error("Failed to query class by id", "error", err, "id", id)
		return nil, ErrSystemFail
	}
	return mapEntityToDTO(c), nil
}

func (s *service) Create(ctx context.Context, req ClassRequest) (*ClassResponse, error) {
	if req.MajorID == "" {
		return nil, ErrMajorRequired
	}

	levelID, levelName, err := s.repo.GetLevelByGrade(ctx, req.GradeLevel)
	if err != nil {
		slog.Error("Failed to get level by grade", "error", err)
		return nil, ErrSystemFail
	}

	majorCode, err := s.repo.GetMajorCodeByID(ctx, req.MajorID)
	if err != nil {
		slog.Error("Failed to get major code", "error", err)
		return nil, ErrSystemFail
	}

	className := fmt.Sprintf("%s %s %d", levelName, majorCode, req.ClassNumber)

	existingID, err := s.repo.GetIDByNameAndYear(ctx, className, req.AcademicYearID)
	if err != nil {
		slog.Error("Failed to check unique class name", "error", err)
		return nil, ErrSystemFail
	}
	if existingID != "" {
		return nil, ErrClassNameExists
	}

	now := time.Now()
	capacity := req.Capacity
	if capacity <= 0 {
		capacity = 36 // Default
	}

	newClass := &Class{
		ID:                uuid.New().String(),
		AcademicYearID:    req.AcademicYearID,
		MajorID:           optionalString(req.MajorID),
		LevelID:           levelID,
		GradeLevel:        req.GradeLevel,
		ClassNumber:       req.ClassNumber,
		ClassName:         className,
		Classroom:         optionalString(req.Classroom),
		Capacity:          capacity,
		HomeroomTeacherID: optionalString(req.HomeroomTeacherID),
		IsActive:          true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.Create(ctx, newClass); err != nil {
		slog.Error("Failed to create class", "error", err)
		return nil, ErrSystemFail
	}

	return mapEntityToDTO(newClass), nil
}

func (s *service) CreateBatch(ctx context.Context, req ClassBatchRequest) ([]*ClassResponse, error) {
	var classesToInsert []*Class
	now := time.Now()

	capacity := req.Capacity
	if capacity <= 0 {
		capacity = 36
	}

	gradeLevels := req.GradeLevels
	if len(gradeLevels) == 0 && len(req.LevelIDs) > 0 {
		for _, lid := range req.LevelIDs {
			var g int
			if _, err := fmt.Sscanf(lid, "lvl-%d", &g); err == nil && g > 0 {
				gradeLevels = append(gradeLevels, g)
			} else if lid == "lvl-10" {
				gradeLevels = append(gradeLevels, 10)
			} else if lid == "lvl-11" {
				gradeLevels = append(gradeLevels, 11)
			} else if lid == "lvl-12" {
				gradeLevels = append(gradeLevels, 12)
			}
		}
	}

	if len(gradeLevels) == 0 {
		return nil, errors.New("tingkat kelas (grade_levels / level_ids) wajib diisi")
	}

	for _, gradeLevel := range gradeLevels {
		levelID, levelName, err := s.repo.GetLevelByGrade(ctx, gradeLevel)
		if err != nil {
			slog.Error("Failed to get level by grade", "error", err)
			return nil, ErrSystemFail
		}

		// Ambil nama kelas yang sudah ada untuk (levelID, majorID, academicYearID) untuk penomoran huruf berurutan (A, B, C...)
		existingNames, _ := s.repo.FindNamesByLevelMajorYear(ctx, levelID, req.MajorID, req.AcademicYearID)
		nextIndex := 0
		if len(existingNames) > 0 {
			maxIdx := -1
			for _, name := range existingNames {
				parts := strings.Split(strings.TrimSpace(name), " ")
				if len(parts) > 0 {
					lastChar := strings.ToUpper(parts[len(parts)-1])
					if len(lastChar) == 1 && lastChar[0] >= 'A' && lastChar[0] <= 'Z' {
						idx := int(lastChar[0] - 'A')
						if idx > maxIdx {
							maxIdx = idx
						}
					}
				}
			}
			if maxIdx >= 0 {
				nextIndex = maxIdx + 1
			}
		}

		for i := 0; i < req.Count; i++ {
			letterIdx := (nextIndex + i) % 26
			letter := string(rune('A' + letterIdx))
			className := fmt.Sprintf("%s %s %s", levelName, req.MajorCode, letter)

			c := &Class{
				ID:                uuid.New().String(),
				AcademicYearID:    req.AcademicYearID,
				MajorID:           &req.MajorID,
				LevelID:           levelID,
				GradeLevel:        gradeLevel,
				ClassNumber:       letterIdx + 1,
				ClassName:         className,
				Classroom:         nil,
				Capacity:          capacity,
				HomeroomTeacherID: nil,
				IsActive:          true,
				CreatedAt:         now,
				UpdatedAt:         now,
			}
			classesToInsert = append(classesToInsert, c)
		}
	}

	// Insert all in one transaction
	if len(classesToInsert) > 0 {
		if err := s.repo.CreateBatch(ctx, classesToInsert); err != nil {
			slog.Error("Failed to create batch classes", "error", err)
			return nil, ErrSystemFail
		}
	}

	var responses []*ClassResponse
	for _, c := range classesToInsert {
		responses = append(responses, mapEntityToDTO(c))
	}
	if responses == nil {
		responses = []*ClassResponse{}
	}

	return responses, nil
}

func (s *service) Update(ctx context.Context, id string, req ClassUpdateRequest) (*ClassResponse, error) {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrClassNotFound) {
			return nil, ErrClassNotFound
		}
		slog.Error("Failed to get class for update", "error", err)
		return nil, ErrSystemFail
	}

	if req.Capacity > 0 {
		existing.Capacity = req.Capacity
	}
	existing.HomeroomTeacherID = optionalString(req.HomeroomTeacherID)
	existing.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, existing); err != nil {
		if errors.Is(err, ErrClassNotFound) {
			return nil, ErrClassNotFound
		}
		slog.Error("Failed to update class", "error", err)
		return nil, ErrSystemFail
	}

	return mapEntityToDTO(existing), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrClassNotFound) {
			return ErrClassNotFound
		}
		slog.Error("Failed to get class for delete", "error", err)
		return ErrSystemFail
	}

	if err := s.repo.Delete(ctx, existing.ID); err != nil {
		if errors.Is(err, ErrClassNotFound) {
			return ErrClassNotFound
		}
		slog.Error("Failed to delete class", "error", err)
		return ErrSystemFail
	}
	return nil
}

func mapEntityToDTO(c *Class) *ClassResponse {
	resp := &ClassResponse{
		ID:             c.ID,
		AcademicYearID: c.AcademicYearID,
		LevelID:        c.LevelID,
		ClassName:      c.ClassName,
		Capacity:       c.Capacity,
		IsActive:       c.IsActive,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
	if c.MajorID != nil {
		resp.MajorID = *c.MajorID
	}
	if c.Classroom != nil {
		resp.Classroom = *c.Classroom
	}
	if c.HomeroomTeacherID != nil {
		resp.HomeroomTeacherID = *c.HomeroomTeacherID
	}
	return resp
}

// ==========================================
// Teacher Subject Class (TSC) Service Methods
// ==========================================

func (s *service) GetTeacherSubjectsInClass(ctx context.Context, classID string) ([]TeacherSubjectClassResponse, error) {
	results, err := s.repo.FindTSCByClassID(ctx, classID)
	if err != nil {
		slog.Error("Failed to get teacher subjects in class", "error", err, "classID", classID)
		return nil, ErrSystemFail
	}
	return results, nil
}

func (s *service) AssignTeacherSubject(ctx context.Context, classID string, req AssignTeacherSubjectRequest) (*TeacherSubjectClassResponse, error) {
	// Cek duplikat: 1 mapel hanya boleh 1 guru per kelas per tahun akademik
	duplicate, err := s.repo.CheckTSCDuplicate(ctx, req.SubjectID, classID, req.AcademicYearID)
	if err != nil {
		slog.Error("Failed to check TSC duplicate", "error", err)
		return nil, fmt.Errorf("gagal memeriksa duplikasi penugasan: %w", err)
	}
	if duplicate {
		return nil, ErrTSCDuplicate
	}

	status := req.Status
	if status == "" {
		status = "Aktif"
	}

	newID := uuid.New().String()
	result, err := s.repo.CreateTSC(ctx, newID, req.TeacherID, req.SubjectID, classID, req.AcademicYearID, req.Classroom, status)
	if err != nil {
		if errors.Is(err, ErrTSCDuplicate) {
			return nil, ErrTSCDuplicate
		}
		slog.Error("Failed to create TSC", "error", err)
		return nil, err
	}

	return result, nil
}

func (s *service) RemoveTeacherSubject(ctx context.Context, id string) error {
	err := s.repo.DeleteTSC(ctx, id)
	if err != nil {
		if errors.Is(err, ErrTSCNotFound) {
			return ErrTSCNotFound
		}
		slog.Error("Failed to delete TSC", "error", err, "id", id)
		return ErrSystemFail
	}
	return nil
}

// ==========================================
// Student Class Service Methods
// ==========================================

func (s *service) GetStudentsInClass(ctx context.Context, classID string) ([]StudentClassResponse, error) {
	results, err := s.repo.FindStudentsByClassID(ctx, classID)
	if err != nil {
		slog.Error("Failed to get students in class", "error", err, "classID", classID)
		return nil, ErrSystemFail
	}
	return results, nil
}

func (s *service) AddStudentToClass(ctx context.Context, classID string, req AddStudentToClassRequest) (*StudentClassResponse, error) {
	newID := uuid.New().String()
	result, err := s.repo.AddStudentToClass(ctx, newID, req.StudentID, classID, req.AcademicYearID)
	if err != nil {
		if errors.Is(err, ErrStudentAlreadyInClass) {
			return nil, ErrStudentAlreadyInClass
		}
		slog.Error("Failed to add student to class", "error", err)
		return nil, err
	}
	return result, nil
}

func (s *service) RemoveStudentFromClass(ctx context.Context, classID, studentID string) error {
	err := s.repo.RemoveStudentFromClass(ctx, classID, studentID)
	if err != nil {
		if errors.Is(err, ErrStudentClassNotFound) {
			return ErrStudentClassNotFound
		}
		slog.Error("Failed to remove student from class", "error", err, "classID", classID, "studentID", studentID)
		return ErrSystemFail
	}
	return nil
}

func (s *service) GetStudentCounts(ctx context.Context) (map[string]int, error) {
	counts, err := s.repo.GetStudentCounts(ctx)
	if err != nil {
		slog.Error("Failed to get student counts", "error", err)
		return nil, ErrSystemFail
	}
	if counts == nil {
		counts = make(map[string]int)
	}
	return counts, nil
}

