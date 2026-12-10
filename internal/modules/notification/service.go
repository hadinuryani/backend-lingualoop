package notification

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Service interface {
	GetMyNotifications(ctx context.Context, userID, filter string) (*NotificationsListResponse, error)
	MarkAsRead(ctx context.Context, userID, notificationID string) error
	MarkAllAsRead(ctx context.Context, userID string) error
}

type service struct {
	repo Repository
	loc  *time.Location
}

func NewService(repo Repository) Service {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*60*60)
	}
	return &service{repo: repo, loc: loc}
}

func (s *service) GetMyNotifications(ctx context.Context, userID, filter string) (*NotificationsListResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	all, err := s.repo.GetNotificationsByStudentID(ctx, studentID)
	if err != nil {
		return nil, err
	}

	unreadCount := 0
	for _, n := range all {
		if !n.IsRead {
			unreadCount++
		}
	}

	now := time.Now().In(s.loc)
	normFilter := strings.ToLower(strings.TrimSpace(filter))
	items := make([]NotificationItemDTO, 0, len(all))
	for _, n := range all {
		if !matchesFilter(n, normFilter) {
			continue
		}
		created := n.CreatedAt.In(s.loc)
		groupLabel := "Sebelumnya"
		if created.Year() == now.Year() && created.YearDay() == now.YearDay() {
			groupLabel = "Hari Ini"
		}
		items = append(items, NotificationItemDTO{
			ID:            n.ID,
			Type:          n.Type,
			CategoryLabel: n.CategoryLabel,
			SubjectName:   n.SubjectName,
			Title:         n.Title,
			Message:       n.Message,
			TimeLabel:     formatRelativeTime(now, created),
			GroupLabel:    groupLabel,
			IsUrgent:      n.IsUrgent,
			IsRead:        n.IsRead,
			TargetRoute:   n.TargetRoute,
			TargetID:      n.TargetID,
		})
	}

	return &NotificationsListResponse{
		UnreadCount: unreadCount,
		Items:       items,
	}, nil
}

func (s *service) MarkAsRead(ctx context.Context, userID, notificationID string) error {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return err
	}
	return s.repo.MarkAsRead(ctx, studentID, notificationID)
}

func (s *service) MarkAllAsRead(ctx context.Context, userID string) error {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return err
	}
	return s.repo.MarkAllAsRead(ctx, studentID)
}

func matchesFilter(n StudentNotification, filter string) bool {
	switch filter {
	case "unread":
		return !n.IsRead
	case "task":
		return n.Type == "TASK"
	case "announcement":
		return n.Type == "ANNOUNCEMENT"
	default:
		return true
	}
}

func formatRelativeTime(now, target time.Time) string {
	diff := now.Sub(target)
	if diff < 0 {
		return "Baru saja"
	}
	if diff < time.Minute {
		return "Baru saja"
	}
	if diff < time.Hour {
		return fmt.Sprintf("%d mnt lalu", int(diff.Minutes()))
	}
	if diff < 24*time.Hour && target.Day() == now.Day() {
		return fmt.Sprintf("%d jam lalu", int(diff.Hours()))
	}
	days := int(diff.Hours() / 24)
	if days <= 1 {
		return "Kemarin"
	}
	if days < 7 {
		return fmt.Sprintf("%d hari lalu", days)
	}
	return target.Format("02 Jan")
}
