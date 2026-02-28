package mock

import (
	"fmt"

	"go.uber.org/zap"
)

// OTPSender 验证码发送接口
type OTPSender interface {
	Send(target string, code string) error
}

// GameAdapter 游戏厂商适配器接口
type GameAdapter interface {
	LaunchGame(userID uint, gameCode string) (gameURL string, err error)
}

// --- Mock 实现 ---

// MockOTPSender Mock短信/邮件发送（不实际发送）
type MockOTPSender struct {
	Logger *zap.Logger
}

func (m *MockOTPSender) Send(target, code string) error {
	m.Logger.Info("Mock OTP sent", zap.String("target", target), zap.String("code", code))
	return nil
}

// MockGameAdapter Mock游戏厂商适配器
type MockGameAdapter struct {
	Logger *zap.Logger
}

func (m *MockGameAdapter) LaunchGame(userID uint, gameCode string) (string, error) {
	url := fmt.Sprintf("https://mock-game.example.com/play?user=%d&game=%s&demo=true", userID, gameCode)
	m.Logger.Info("Mock game launch", zap.Uint("user_id", userID), zap.String("game", gameCode))
	return url, nil
}
