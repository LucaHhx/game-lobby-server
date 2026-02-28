package service

import (
	"game-lobby-server/internal/model"
	"game-lobby-server/internal/repository"
)

type NotificationService struct {
	NotifRepo *repository.NotificationRepo
}

type NotificationItem struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Type      int    `json:"type"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

type NotificationListResult struct {
	List        []NotificationItem `json:"list"`
	Total       int64              `json:"total"`
	Page        int                `json:"page"`
	PageSize    int                `json:"page_size"`
	UnreadCount int64              `json:"unread_count"`
}

func (s *NotificationService) GetNotifications(userID uint, page, pageSize int) (*NotificationListResult, error) {
	list, total, err := s.NotifRepo.ListByUser(userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]NotificationItem, 0, len(list))
	for _, n := range list {
		items = append(items, toNotificationItem(n))
	}

	unread := s.NotifRepo.UnreadCount(userID)

	return &NotificationListResult{
		List:        items,
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
		UnreadCount: unread,
	}, nil
}

func (s *NotificationService) MarkRead(userID, notificationID uint) error {
	return s.NotifRepo.MarkRead(userID, notificationID)
}

func toNotificationItem(n model.Notification) NotificationItem {
	return NotificationItem{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Type:      n.Type,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
