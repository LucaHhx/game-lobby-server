package repository

import (
	"time"

	"game-lobby-server/internal/model"

	"gorm.io/gorm"
)

type BannerRepo struct {
	DB *gorm.DB
}

func (r *BannerRepo) ListActive() ([]model.Banner, error) {
	var banners []model.Banner
	now := time.Now()
	err := r.DB.Where("status = 1 AND start_at <= ? AND end_at >= ?", now, now).
		Order("sort_order ASC").
		Find(&banners).Error
	return banners, err
}
