package repository

import (
	"game-lobby-server/internal/model"

	"gorm.io/gorm"
)

type NotificationRepo struct {
	DB *gorm.DB
}

func (r *NotificationRepo) ListByUser(userID uint, page, pageSize int) ([]model.Notification, int64, error) {
	var list []model.Notification
	var total int64

	q := r.DB.Model(&model.Notification{}).
		Where("user_id = ? OR user_id = 0", userID)
	q.Count(&total)
	err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&list).Error
	return list, total, err
}

func (r *NotificationRepo) UnreadCount(userID uint) int64 {
	var count int64
	r.DB.Model(&model.Notification{}).
		Where("(user_id = ? OR user_id = 0) AND is_read = ?", userID, false).
		Count(&count)
	return count
}

func (r *NotificationRepo) MarkRead(userID, id uint) error {
	q := r.DB.Model(&model.Notification{}).Where("user_id = ? OR user_id = 0", userID)
	if id > 0 {
		q = q.Where("id = ?", id)
	}
	return q.Update("is_read", true).Error
}

func (r *NotificationRepo) Create(n *model.Notification) error {
	return r.DB.Create(n).Error
}
