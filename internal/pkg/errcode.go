package pkg

// AppError 应用错误
type AppError struct {
	Code int
	Msg  string
}

func (e *AppError) Error() string {
	return e.Msg
}

func NewError(code int, msg string) *AppError {
	return &AppError{Code: code, Msg: msg}
}

// 通用错误 1000-1099
var (
	ErrParam      = NewError(1000, "参数错误")
	ErrUnauth     = NewError(1001, "未认证或Token无效")
	ErrForbidden  = NewError(1002, "权限不足")
	ErrInternal   = NewError(1003, "服务器内部错误")
)

// Auth 错误 1100-1199
var (
	ErrOTPInvalid    = NewError(1100, "验证码错误")
	ErrOTPExpired    = NewError(1101, "验证码已过期")
	ErrOTPTooFreq    = NewError(1102, "发送过于频繁，请60秒后重试")
	ErrOTPDailyLimit = NewError(1103, "今日发送次数已达上限")
	ErrOTPLocked     = NewError(1104, "验证码错误次数过多，请15分钟后重试")
	ErrRefreshExpired = NewError(1105, "Refresh Token已过期")
)

// Game 错误 1200-1299
var (
	ErrGameNotFound    = NewError(1200, "游戏不存在")
	ErrGameMaintenance = NewError(1201, "游戏维护中")
)

// Checkin 错误 1300-1399
var (
	ErrAlreadyCheckedIn = NewError(1300, "今日已签到")
)

// User 错误 1400-1499
var (
	ErrNicknameTaken = NewError(1400, "昵称已被使用")
	ErrUserNotFound  = NewError(1401, "用户不存在")
)

// Coin 错误 1500-1599
var (
	ErrInsufficientCoin = NewError(1500, "金币余额不足")
)
