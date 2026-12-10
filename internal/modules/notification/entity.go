package notification

import "time"

type StudentNotification struct {
	ID            string
	StudentID     string
	Type          string
	CategoryLabel string
	SubjectName   string
	Title         string
	Message       string
	IsUrgent      bool
	TargetRoute   string
	TargetID      string
	IsRead        bool
	ReadAt        *time.Time
	CreatedAt     time.Time
}
