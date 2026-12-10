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
	AcademicYearID string `json:"academic_year_id" binding:"required"`
	MajorID        string `json:"major_id" binding:"required"`
	MajorCode      string `json:"major_code" binding:"required"` // Untuk digabung dalam nama, ex: IPA
	GradeLevels    []int  `json:"grade_levels" binding:"required,min=1"`
	Capacity       int    `json:"capacity"`
	Count          int    `json:"count" binding:"required,min=1"`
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

type AddClassStudentRequest struct {
	StudentID      string `json:"student_id" binding:"required"`
	AcademicYearID string `json:"academic_year_id"`
}

type ClassStudentResponse struct {
	ID             string    `json:"id"`
	StudentID      string    `json:"student_id"`
	ClassID        string    `json:"class_id"`
	AcademicYearID string    `json:"academic_year_id"`
	IsActive       bool      `json:"is_active"`
	NIS            string    `json:"nis"`
	StudentName    string    `json:"student_name"`
	FullName       string    `json:"full_name"`
	Gender         string    `json:"gender"`
	Photo          string    `json:"photo,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type ImportClassStudentsRow struct {
	NIS     string `json:"nis"`
	Name    string `json:"name"`
	Kelas   string `json:"kelas"`
	Jurusan string `json:"jurusan"`
}

type ImportClassStudentsRequest struct {
	AcademicYearID string                   `json:"academic_year_id"`
	Rows           []ImportClassStudentsRow `json:"rows" binding:"required,min=1"`
}

type ImportClassStudentsResponse struct {
	ClassID        string                 `json:"class_id"`
	ClassName      string                 `json:"class_name"`
	AcademicYearID string                 `json:"academic_year_id"`
	Summary        map[string]int         `json:"summary"`
	Details        map[string]interface{} `json:"details"`
}

type AddTeacherSubjectRequest struct {
	TeacherID      string `json:"teacher_id" binding:"required"`
	SubjectID      string `json:"subject_id" binding:"required"`
	AcademicYearID string `json:"academic_year_id"`
	Classroom      string `json:"classroom"`
	Status         string `json:"status"`
}

type ClassTeacherSubjectResponse struct {
	ID             string    `json:"id"`
	TeacherID      string    `json:"teacher_id"`
	SubjectID      string    `json:"subject_id"`
	ClassID        string    `json:"class_id"`
	AcademicYearID string    `json:"academic_year_id"`
	Classroom      string    `json:"classroom,omitempty"`
	Status         string    `json:"status"`
	TeacherName    string    `json:"teacher_name,omitempty"`
	SubjectName    string    `json:"subject_name,omitempty"`
	SubjectCode    string    `json:"subject_code,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
