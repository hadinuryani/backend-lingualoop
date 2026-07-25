package material

import "time"

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleTeacher UserRole = "teacher"
	RoleStudent UserRole = "student"
)

type AuthorDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func newAuthorDTO(id, name, roleStr string) AuthorDTO {
	displayRole := roleStr
	switch UserRole(roleStr) {
	case RoleTeacher:
		displayRole = "Guru Mata Pelajaran"
	case RoleStudent:
		displayRole = "Siswa"
	case RoleAdmin:
		displayRole = "Administrator"
	}
	return AuthorDTO{
		ID:   id,
		Name: name,
		Role: displayRole,
	}
}

type MaterialFileDTO struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"` // 'pdf', 'ppt', 'doc', 'media', 'link', etc.
	Name     string `json:"name"`
	URL      string `json:"url,omitempty"`
	FilePath string `json:"filePath,omitempty"`
	Size     string `json:"size,omitempty"`
}

type MaterialResponse struct {
	ID          string            `json:"id"`
	ClassID     string            `json:"classId"`
	SubjectID   string            `json:"subjectId,omitempty"`
	SubjectName string            `json:"subjectName,omitempty"`
	Topic       string            `json:"topic"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Author      AuthorDTO         `json:"author"`
	CreatedAt   time.Time         `json:"createdAt"`
	Date        string            `json:"date"`
	Attachments []MaterialFileDTO `json:"attachments"`
}

type PaginatedMaterialsResponse struct {
	Data       []MaterialResponse `json:"data"`
	Topics     []string           `json:"topics"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	Total      int                `json:"total"`
	TotalPages int                `json:"totalPages"`
}

type CreateMaterialRequest struct {
	Title       string            `json:"title" binding:"required"`
	Topic       string            `json:"topic"`
	Description string            `json:"description"`
	Attachments []MaterialFileDTO `json:"attachments"`
}

type UpdateMaterialRequest struct {
	Title       string            `json:"title" binding:"required"`
	Topic       string            `json:"topic"`
	Description string            `json:"description"`
	Attachments []MaterialFileDTO `json:"attachments"`
}

type RenameTopicRequest struct {
	OldTopic string `json:"oldTopic" binding:"required"`
	NewTopic string `json:"newTopic" binding:"required"`
}
