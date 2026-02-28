package repository

import (
	"game-lobby-server/internal/model"

	"gorm.io/gorm"
)

type CheckinRepo struct {
	DB *gorm.DB
}

func (r *CheckinRepo) HasCheckedToday(userID uint, date string) bool {
	var count int64
	r.DB.Model(&model.Checkin{}).
		Where("user_id = ? AND checkin_date = ?", userID, date).
		Count(&count)
	return count > 0
}

func (r *CheckinRepo) Create(checkin *model.Checkin) error {
	return r.DB.Create(checkin).Error
}

func (r *CheckinRepo) GetWeekRecords(userID uint, dates []string) []string {
	var checkedDates []string
	r.DB.Model(&model.Checkin{}).
		Where("user_id = ? AND checkin_date IN ?", userID, dates).
		Pluck("checkin_date", &checkedDates)
	return checkedDates
}
