package notification

type NotificationItemDTO struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	CategoryLabel string `json:"categoryLabel"`
	SubjectName   string `json:"subjectName"`
	Title         string `json:"title"`
	Message       string `json:"message"`
	TimeLabel     string `json:"timeLabel"`
	GroupLabel    string `json:"groupLabel"`
	IsUrgent      bool   `json:"isUrgent"`
	IsRead        bool   `json:"isRead"`
	TargetRoute   string `json:"targetRoute,omitempty"`
	TargetID      string `json:"targetId,omitempty"`
}

type NotificationsListResponse struct {
	UnreadCount int                   `json:"unreadCount"`
	Items       []NotificationItemDTO `json:"items"`
}
