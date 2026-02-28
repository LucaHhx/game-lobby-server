package repository

import (
	"time"

	"game-lobby-server/internal/model"

	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}

func (r *UserRepo) FindByPhone(phone string) (*model.User, error) {
	var user model.User
	err := r.DB.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByGoogleID(googleID string) (*model.User, error) {
	var user model.User
	err := r.DB.Where("google_id = ?", googleID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) Create(user *model.User) error {
	return r.DB.Create(user).Error
}

func (r *UserRepo) Update(user *model.User) error {
	return r.DB.Save(user).Error
}

func (r *UserRepo) UpdateCoinBalance(userID uint, amount int64) error {
	return r.DB.Model(&model.User{}).Where("id = ?", userID).
		Update("coin_balance", gorm.Expr("coin_balance + ?", amount)).Error
}

func (r *UserRepo) NicknameExists(nickname string, excludeID uint) bool {
	var count int64
	r.DB.Model(&model.User{}).Where("nickname = ? AND id != ?", nickname, excludeID).Count(&count)
	return count > 0
}

func (r *UserRepo) UpdateLastLogin(userID uint) {
	now := time.Now()
	r.DB.Model(&model.User{}).Where("id = ?", userID).Update("last_login_at", &now)
}

// --- OTP ---

type OTPRepo struct {
	DB *gorm.DB
}

func (r *OTPRepo) Create(otp *model.OTPCode) error {
	return r.DB.Create(otp).Error
}

func (r *OTPRepo) FindLatestValid(target string, otpType int) (*model.OTPCode, error) {
	var otp model.OTPCode
	err := r.DB.Where("target = ? AND type = ? AND used = ? AND expires_at > ?",
		target, otpType, false, time.Now()).
		Order("created_at DESC").First(&otp).Error
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

func (r *OTPRepo) MarkUsed(id uint) error {
	return r.DB.Model(&model.OTPCode{}).Where("id = ?", id).Update("used", true).Error
}

func (r *OTPRepo) CountTodaySent(target string) int64 {
	var count int64
	today := time.Now().Truncate(24 * time.Hour)
	r.DB.Model(&model.OTPCode{}).
		Where("target = ? AND created_at >= ?", target, today).
		Count(&count)
	return count
}

func (r *OTPRepo) LastSentTime(target string) *time.Time {
	var otp model.OTPCode
	err := r.DB.Where("target = ?", target).Order("created_at DESC").First(&otp).Error
	if err != nil {
		return nil
	}
	return &otp.CreatedAt
}

// --- Token Blacklist ---

type TokenBlacklistRepo struct {
	DB *gorm.DB
}

func (r *TokenBlacklistRepo) Add(token string, expiresAt time.Time) error {
	return r.DB.Create(&model.TokenBlacklist{
		Token:     token,
		ExpiresAt: expiresAt,
	}).Error
}

func (r *TokenBlacklistRepo) Exists(token string) bool {
	var count int64
	r.DB.Model(&model.TokenBlacklist{}).Where("token = ?", token).Count(&count)
	return count > 0
}
