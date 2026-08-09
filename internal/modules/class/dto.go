package class

import "time"

type ClassRequest struct {
	AcademicYearID    string `json:"academic_year_id" binding:"required"`
	MajorID           string `json:"major_id" binding:"required"`
	LevelID           string `json:"level_id" binding:"required"`
	GradeLevel        int    `json:"grade_level" binding:"required,min=1"`
	ClassNumber       int    `json:"class_number" binding:"required,min=1"`
	ClassName         string `json:"class_name"` // Otomatis dibentuk backend, tapi field dipertahankan jika frontend masih mengirim
	Classroom         string `json:"classroom"`
	Capacity          int    `json:"capacity"`
	HomeroomTeacherID string `json:"homeroom_teacher_id"`
}

type ClassBatchRequest struct {
	AcademicYearID string   `json:"academic_year_id" binding:"required"`
	MajorID        string   `json:"major_id" binding:"required"`
	MajorCode      string   `json:"major_code" binding:"required"` // Untuk digabung dalam nama, ex: IPA
	GradeLevels    []int    `json:"grade_levels"`
	LevelIDs       []string `json:"level_ids"`
	Capacity       int      `json:"capacity"`
	Count          int      `json:"count" binding:"required,min=1"`
}

type ClassUpdateRequest struct {
	Capacity          int    `json:"capacity"`
	HomeroomTeacherID string `json:"homeroom_teacher_id"`
}

type ClassResponse struct {
	ID                string    `json:"id"`
	AcademicYearID    string    `json:"academic_year_id"`
	MajorID           string    `json:"major_id,omitempty"`
	LevelID           string    `json:"level_id"`
	ClassName         string    `json:"class_name"`
	Classroom         string    `json:"classroom,omitempty"`
	Capacity          int       `json:"capacity"`
	HomeroomTeacherID string    `json:"homeroom_teacher_id,omitempty"`
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ==========================================
// TeacherSubjectClass (Penugasan Guru ↔ Mapel ↔ Kelas)
// ==========================================

type AssignTeacherSubjectRequest struct {
	TeacherID      string `json:"teacher_id" binding:"required"`
	SubjectID      string `json:"subject_id" binding:"required"`
	AcademicYearID string `json:"academic_year_id" binding:"required"`
	Classroom      string `json:"classroom"`
	Status         string `json:"status"`
}

type TeacherSubjectClassResponse struct {
	ID             string `json:"id"`
	TeacherID      string `json:"teacher_id"`
	SubjectID      string `json:"subject_id"`
	ClassID        string `json:"class_id"`
	AcademicYearID string `json:"academic_year_id"`
	Classroom      string `json:"classroom"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

// ==========================================
// StudentClass (Siswa ↔ Kelas)
// ==========================================

type AddStudentToClassRequest struct {
	StudentID      string `json:"student_id" binding:"required"`
	AcademicYearID string `json:"academic_year_id" binding:"required"`
}

type StudentClassResponse struct {
	ID             string `json:"id"`
	StudentID      string `json:"student_id"`
	ClassID        string `json:"class_id"`
	AcademicYearID string `json:"academic_year_id"`
	IsActive       bool   `json:"is_active"`
	CreatedAt      string `json:"created_at"`
	StudentName    string `json:"student_name"`
	NIS            string `json:"nis"`
	Gender         string `json:"gender"`
	Photo          string `json:"photo"`
}

