package announcement

import "time"

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleTeacher UserRole = "teacher"
	RoleStudent UserRole = "student"
)

// AuthorDTO represents author information in responses
type AuthorDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Photo string `json:"photo,omitempty"`
}

func newAuthorDTO(id, name, roleStr, photoStr string) AuthorDTO {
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
		ID:    id,
		Name:  name,
		Role:  displayRole,
		Photo: photoStr,
	}
}

// AttachmentDTO represents an attachment file or link
type AttachmentDTO struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"` // 'media', 'document', 'link', 'pdf', 'doc', 'ppt'
	Name     string `json:"name"`
	URL      string `json:"url,omitempty"`
	FilePath string `json:"filePath,omitempty"`
	Size     string `json:"size,omitempty"`
}

// PollOptionDTO represents an option in a poll
type PollOptionDTO struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Votes int    `json:"votes"`
}

// PollDTO represents poll details in an announcement
type PollDTO struct {
	ID                string          `json:"id"`
	Question          string          `json:"question"`
	Options           []PollOptionDTO `json:"options"`
	TotalVotes        int             `json:"totalVotes"`
	UserVotedOptionID *string         `json:"userVotedOptionId"`
}

// CommentDTO represents a comment under an announcement
type CommentDTO struct {
	ID             string    `json:"id"`
	AnnouncementID string    `json:"announcementId,omitempty"`
	Author         AuthorDTO `json:"author"`
	CreatedAt      time.Time `json:"createdAt"`
	Date           string    `json:"date"`
	Content        string    `json:"content"`
	ParentID       *string   `json:"parentId"`
}

// PaginatedCommentsResponse wraps paginated comments metadata
type PaginatedCommentsResponse struct {
	Data       []CommentDTO `json:"data"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
	Total      int          `json:"total"`
	TotalPages int          `json:"totalPages"`
}

// AnnouncementResponse represents full announcement detail in list/feed
type AnnouncementResponse struct {
	ID            string          `json:"id"`
	ClassID       string          `json:"classId"`
	SubjectID     string          `json:"subjectId,omitempty"`
	Author        AuthorDTO       `json:"author"`
	CreatedAt     time.Time       `json:"createdAt"`
	Date          string          `json:"date"`
	IsPinned      bool            `json:"isPinned"`
	Content       string          `json:"content"`
	Attachments   []AttachmentDTO `json:"attachments"`
	Poll          *PollDTO        `json:"poll,omitempty"`
	CommentsCount int             `json:"commentsCount"`
	Comments      []CommentDTO    `json:"comments"`
}

// PaginatedAnnouncementsResponse wraps announcements with pagination metadata
type PaginatedAnnouncementsResponse struct {
	Data       []AnnouncementResponse `json:"data"`
	Page       int                    `json:"page"`
	Limit      int                    `json:"limit"`
	Total      int                    `json:"total"`
	TotalPages int                    `json:"totalPages"`
}

// CreatePollRequest represents poll input when creating announcement
type CreatePollRequest struct {
	Question string   `json:"question" binding:"required"`
	Options  []string `json:"options" binding:"required,min=2"`
}

// CreateAnnouncementRequest represents body to create announcement
type CreateAnnouncementRequest struct {
	SubjectID   string             `json:"subjectId,omitempty"`
	Content     string             `json:"content"`
	Attachments []AttachmentDTO    `json:"attachments"`
	Poll        *CreatePollRequest `json:"poll,omitempty"`
}

// UpdateAnnouncementRequest represents body to update announcement
type UpdateAnnouncementRequest struct {
	Content     string             `json:"content"`
	Attachments []AttachmentDTO    `json:"attachments"`
	Poll        *CreatePollRequest `json:"poll,omitempty"`
}

// CreateCommentRequest represents body to add a comment
type CreateCommentRequest struct {
	Content  string  `json:"content" binding:"required"`
	ParentID *string `json:"parentId,omitempty"`
}

// VotePollRequest represents body to vote in a poll
type VotePollRequest struct {
	OptionID string `json:"optionId" binding:"required"`
}
