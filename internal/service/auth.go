package service

import (
	"fmt"
	"math/rand"
	"time"

	"game-lobby-server/config"
	"game-lobby-server/internal/mock"
	"game-lobby-server/internal/model"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/repository"

	"gorm.io/gorm"
)

type AuthService struct {
	DB            *gorm.DB
	UserRepo      *repository.UserRepo
	OTPRepo       *repository.OTPRepo
	BlacklistRepo *repository.TokenBlacklistRepo
	CoinLogRepo   *repository.CoinLogRepo
	NotifRepo     *repository.NotificationRepo
	OTPSender     mock.OTPSender
}

type LoginResult struct {
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
	ExpiresIn    int        `json:"expires_in"`
	IsNewUser    bool       `json:"is_new_user"`
	User         model.User `json:"user"`
}

func (s *AuthService) SendOTP(target string, otpType int) error {
	// 检查 60s 间隔
	lastSent := s.OTPRepo.LastSentTime(target)
	if lastSent != nil && time.Since(*lastSent) < 60*time.Second {
		return pkg.ErrOTPTooFreq
	}

	// 检查每日上限
	if s.OTPRepo.CountTodaySent(target) >= 10 {
		return pkg.ErrOTPDailyLimit
	}

	// 生成 6 位验证码
	code := fmt.Sprintf("%06d", rand.Intn(1000000))

	// 存入 DB
	otp := &model.OTPCode{
		Target:    target,
		Code:      code,
		Type:      otpType,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	if err := s.OTPRepo.Create(otp); err != nil {
		return pkg.ErrInternal
	}

	// 发送（Mock 模式不实际发送）
	return s.OTPSender.Send(target, code)
}

func (s *AuthService) Login(target string, otpType int, code string) (*LoginResult, error) {
	// Mock 模式：任意 6 位数字通过
	if !config.C.Mock.OTPAnyPass {
		otp, err := s.OTPRepo.FindLatestValid(target, otpType)
		if err != nil {
			return nil, pkg.ErrOTPInvalid
		}
		if otp.Code != code {
			return nil, pkg.ErrOTPInvalid
		}
		s.OTPRepo.MarkUsed(otp.ID)
	}

	// 查找或创建用户
	var user *model.User
	var isNew bool
	var err error

	if otpType == 1 {
		user, err = s.UserRepo.FindByPhone(target)
	} else {
		user, err = s.UserRepo.FindByEmail(target)
	}

	if err != nil {
		// 新用户自动注册
		user = &model.User{
			Nickname:    generateNickname(target, otpType),
			Avatar:      fmt.Sprintf("preset_%02d", rand.Intn(12)+1),
			CoinBalance: config.C.Coin.RegisterBonus,
			Status:      1,
		}
		if otpType == 1 {
			user.Phone = model.StrPtr(target)
		} else {
			user.Email = model.StrPtr(target)
		}
		if err := s.UserRepo.Create(user); err != nil {
			return nil, pkg.ErrInternal
		}
		isNew = true

		// 记录注册金币
		s.CoinLogRepo.Create(&model.CoinLog{
			UserID:       user.ID,
			Type:         model.CoinLogTypeRegister,
			Amount:       config.C.Coin.RegisterBonus,
			BalanceAfter: user.CoinBalance,
			Remark:       "新用户注册赠送",
		})

		// 发送欢迎通知
		s.NotifRepo.Create(&model.Notification{
			UserID:  user.ID,
			Title:   "欢迎来到游戏大厅",
			Content: fmt.Sprintf("您已获得%d金币，快去试试手气吧！", config.C.Coin.RegisterBonus),
			Type:    2,
		})
	}

	s.UserRepo.UpdateLastLogin(user.ID)

	return s.buildLoginResult(user, isNew)
}

func (s *AuthService) GoogleLogin(idToken string) (*LoginResult, error) {
	// Mock 模式：用 idToken 作为 googleID
	googleID := idToken
	if config.C.Mock.Enabled {
		// Mock: 直接用 token 值当 ID
		if googleID == "" {
			googleID = fmt.Sprintf("mock_google_%d", time.Now().UnixNano())
		}
	}

	user, err := s.UserRepo.FindByGoogleID(googleID)
	isNew := false
	if err != nil {
		user = &model.User{
			GoogleID:    model.StrPtr(googleID),
			Nickname:    fmt.Sprintf("User%04d", rand.Intn(10000)),
			Avatar:      fmt.Sprintf("preset_%02d", rand.Intn(12)+1),
			CoinBalance: config.C.Coin.RegisterBonus,
			Status:      1,
		}
		if err := s.UserRepo.Create(user); err != nil {
			return nil, pkg.ErrInternal
		}
		isNew = true

		s.CoinLogRepo.Create(&model.CoinLog{
			UserID:       user.ID,
			Type:         model.CoinLogTypeRegister,
			Amount:       config.C.Coin.RegisterBonus,
			BalanceAfter: user.CoinBalance,
			Remark:       "新用户注册赠送",
		})

		s.NotifRepo.Create(&model.Notification{
			UserID:  user.ID,
			Title:   "欢迎来到游戏大厅",
			Content: fmt.Sprintf("您已获得%d金币，快去试试手气吧！", config.C.Coin.RegisterBonus),
			Type:    2,
		})
	}

	s.UserRepo.UpdateLastLogin(user.ID)

	return s.buildLoginResult(user, isNew)
}

func (s *AuthService) RefreshToken(refreshToken string) (string, error) {
	claims, err := pkg.ParseToken(refreshToken)
	if err != nil {
		return "", pkg.ErrRefreshExpired
	}
	if claims.Subject != "refresh" {
		return "", pkg.ErrRefreshExpired
	}
	if s.BlacklistRepo.Exists(refreshToken) {
		return "", pkg.ErrRefreshExpired
	}

	accessToken, err := pkg.GenerateAccessToken(claims.UserID)
	if err != nil {
		return "", pkg.ErrInternal
	}
	return accessToken, nil
}

func (s *AuthService) Logout(token string) error {
	claims, err := pkg.ParseToken(token)
	if err != nil {
		return nil
	}
	return s.BlacklistRepo.Add(token, claims.ExpiresAt.Time)
}

func (s *AuthService) buildLoginResult(user *model.User, isNew bool) (*LoginResult, error) {
	accessToken, err := pkg.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, pkg.ErrInternal
	}
	refreshToken, err := pkg.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, pkg.ErrInternal
	}

	return &LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    86400,
		IsNewUser:    isNew,
		User:         *user,
	}, nil
}

func generateNickname(target string, otpType int) string {
	if otpType == 1 && len(target) >= 4 {
		return "Player" + target[len(target)-4:]
	}
	for i, c := range target {
		if c == '@' {
			return target[:i]
		}
	}
	return fmt.Sprintf("Player%04d", rand.Intn(10000))
}
