package notification

import (
	"context"
	"testing"
	"time"
)

type mockNotificationRepo struct {
	studentID string
	items     []StudentNotification
	markErr   error
}

func (m *mockNotificationRepo) GetStudentIDByUserID(ctx context.Context, userID string) (string, error) {
	return m.studentID, nil
}
func (m *mockNotificationRepo) GetNotificationsByStudentID(ctx context.Context, studentID string) ([]StudentNotification, error) {
	return m.items, nil
}
func (m *mockNotificationRepo) MarkAsRead(ctx context.Context, studentID, notificationID string) error {
	return m.markErr
}
func (m *mockNotificationRepo) MarkAllAsRead(ctx context.Context, studentID string) error {
	return nil
}

func TestGetMyNotifications_FilterUnreadAndCount(t *testing.T) {
	now := time.Now()
	svc := NewService(&mockNotificationRepo{
		studentID: "std-1",
		items: []StudentNotification{
			{ID: "n1", Type: "TASK", Title: "Kuis 1", IsRead: false, CreatedAt: now},
			{ID: "n2", Type: "ANNOUNCEMENT", Title: "Info", IsRead: true, CreatedAt: now.Add(-48 * time.Hour)},
		},
	})

	res, err := svc.GetMyNotifications(context.Background(), "usr-1", "unread")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.UnreadCount != 1 {
		t.Fatalf("expected unreadCount 1, got %d", res.UnreadCount)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "n1" {
		t.Fatalf("expected only unread item n1, got %+v", res.Items)
	}
}
