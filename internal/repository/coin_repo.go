package repository

import (
	"game-lobby-server/internal/model"

	"gorm.io/gorm"
)

type CoinLogRepo struct {
	DB *gorm.DB
}

func (r *CoinLogRepo) Create(log *model.CoinLog) error {
	return r.DB.Create(log).Error
}

func (r *CoinLogRepo) ListByUser(userID uint, logType, page, pageSize int) ([]model.CoinLog, int64, error) {
	var logs []model.CoinLog
	var total int64

	q := r.DB.Model(&model.CoinLog{}).Where("user_id = ?", userID)
	if logType > 0 {
		q = q.Where("type = ?", logType)
	}
	q.Count(&total)
	err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&logs).Error
	return logs, total, err
}
