package service

import (
	"time"

	"game-lobby-server/config"
	"game-lobby-server/internal/model"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/repository"

	"gorm.io/gorm"
)

type CheckinService struct {
	DB          *gorm.DB
	CheckinRepo *repository.CheckinRepo
	UserRepo    *repository.UserRepo
	CoinLogRepo *repository.CoinLogRepo
}

type WeekRecord struct {
	Date    string `json:"date"`
	Day     string `json:"day"`
	Checked bool   `json:"checked"`
}

type CheckinStatus struct {
	TodayChecked bool         `json:"today_checked"`
	RewardAmount int64        `json:"reward_amount"`
	WeekRecords  []WeekRecord `json:"week_records"`
	CoinBalance  int64        `json:"coin_balance"`
}

type CheckinResult struct {
	RewardAmount int64 `json:"reward_amount"`
	CoinBalance  int64 `json:"coin_balance"`
}

func (s *CheckinService) GetStatus(userID uint) (*CheckinStatus, error) {
	today := time.Now().UTC().Format("2006-01-02")
	todayChecked := s.CheckinRepo.HasCheckedToday(userID, today)

	// 获取本周日期
	now := time.Now().UTC()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := now.AddDate(0, 0, -(weekday - 1))

	dates := make([]string, 7)
	for i := 0; i < 7; i++ {
		dates[i] = monday.AddDate(0, 0, i).Format("2006-01-02")
	}

	checkedDates := s.CheckinRepo.GetWeekRecords(userID, dates)
	checkedSet := make(map[string]bool)
	for _, d := range checkedDates {
		checkedSet[d] = true
	}

	dayNames := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	weekRecords := make([]WeekRecord, 7)
	for i, d := range dates {
		weekRecords[i] = WeekRecord{
			Date:    d,
			Day:     dayNames[i],
			Checked: checkedSet[d],
		}
	}

	user, _ := s.UserRepo.FindByID(userID)
	balance := int64(0)
	if user != nil {
		balance = user.CoinBalance
	}

	return &CheckinStatus{
		TodayChecked: todayChecked,
		RewardAmount: config.C.Coin.CheckinReward,
		WeekRecords:  weekRecords,
		CoinBalance:  balance,
	}, nil
}

func (s *CheckinService) DoCheckin(userID uint) (*CheckinResult, error) {
	today := time.Now().UTC().Format("2006-01-02")
	if s.CheckinRepo.HasCheckedToday(userID, today) {
		return nil, pkg.ErrAlreadyCheckedIn
	}

	reward := config.C.Coin.CheckinReward

	// 事务：签到 + 加金币 + 记流水
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		checkinRepo := &repository.CheckinRepo{DB: tx}
		if err := checkinRepo.Create(&model.Checkin{
			UserID:       userID,
			CheckinDate:  today,
			RewardAmount: reward,
		}); err != nil {
			return err
		}

		userRepo := &repository.UserRepo{DB: tx}
		if err := userRepo.UpdateCoinBalance(userID, reward); err != nil {
			return err
		}

		user, err := userRepo.FindByID(userID)
		if err != nil {
			return err
		}

		coinRepo := &repository.CoinLogRepo{DB: tx}
		return coinRepo.Create(&model.CoinLog{
			UserID:       userID,
			Type:         model.CoinLogTypeCheckin,
			Amount:       reward,
			BalanceAfter: user.CoinBalance,
			Remark:       "每日签到奖励",
		})
	})
	if err != nil {
		return nil, pkg.ErrInternal
	}

	user, _ := s.UserRepo.FindByID(userID)
	return &CheckinResult{
		RewardAmount: reward,
		CoinBalance:  user.CoinBalance,
	}, nil
}
