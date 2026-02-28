package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户表
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Phone        *string        `gorm:"uniqueIndex;size:32" json:"phone"`
	Email        *string        `gorm:"uniqueIndex;size:128" json:"email"`
	GoogleID     *string        `gorm:"uniqueIndex;size:128" json:"google_id"`
	Nickname     string         `gorm:"size:32" json:"nickname"`
	Avatar       string         `gorm:"size:32;default:preset_01" json:"avatar"`
	CoinBalance  int64          `gorm:"default:0" json:"coin_balance"`
	Status       int            `gorm:"default:1" json:"status"` // 1=正常 2=封禁
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// Helper to get string value from *string
func StrVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func StrPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// OTPCode 验证码表
type OTPCode struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Target    string    `gorm:"size:128;index" json:"target"`
	Code      string    `gorm:"size:6" json:"code"`
	Type      int       `json:"type"` // 1=手机 2=邮箱
	Used      bool      `gorm:"default:false" json:"used"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TokenBlacklist Token黑名单
type TokenBlacklist struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Token     string    `gorm:"size:512;uniqueIndex" json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// GameProvider 游戏厂商表
type GameProvider struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"size:64" json:"name"`
	Code      string `gorm:"size:32;uniqueIndex" json:"code"`
	Logo      string `gorm:"size:256" json:"logo"`
	Status    int    `gorm:"default:1" json:"status"` // 1=启用 2=停用
	SortOrder int    `gorm:"default:0" json:"sort_order"`
}

// Game 游戏表
type Game struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	ProviderID    uint         `gorm:"index" json:"provider_id"`
	Provider      GameProvider `gorm:"foreignKey:ProviderID" json:"provider,omitempty"`
	Name          string       `gorm:"size:128" json:"name"`
	Icon          string       `gorm:"size:256" json:"icon"`
	Category      string       `gorm:"size:32;index" json:"category"` // slots/table/crash/live/fishing/lotto
	Status        int          `gorm:"default:1" json:"status"`       // 1=上线 2=维护 3=下线
	SortOrder     int          `gorm:"default:0" json:"sort_order"`
	IsHot         bool         `gorm:"default:false" json:"is_hot"`
	IsNew         bool         `gorm:"default:false" json:"is_new"`
	IsRecommended bool         `gorm:"default:false" json:"is_recommended"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// Banner 轮播图表
type Banner struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Title     string     `gorm:"size:128" json:"title"`
	ImageURL  string     `gorm:"size:256" json:"image_url"`
	LinkType  int        `json:"link_type"` // 1=游戏 2=签到 3=外链 4=无动作
	LinkValue string     `gorm:"size:256" json:"link_value"`
	SortOrder int        `gorm:"default:0" json:"sort_order"`
	Status    int        `gorm:"default:1" json:"status"` // 1=上线 2=下线
	StartAt   *time.Time `json:"start_at"`
	EndAt     *time.Time `json:"end_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// Checkin 签到记录表
type Checkin struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	CheckinDate  string    `gorm:"size:10;index" json:"checkin_date"` // YYYY-MM-DD
	RewardAmount int64     `json:"reward_amount"`
	CreatedAt    time.Time `json:"created_at"`
}

// CoinLog 金币流水表
type CoinLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	Type         int       `json:"type"` // 1=注册赠送 2=签到 3=游戏投注 4=游戏赢取
	Amount       int64     `json:"amount"`
	BalanceAfter int64     `json:"balance_after"`
	RefID        string    `gorm:"size:64" json:"ref_id"`
	Remark       string    `gorm:"size:256" json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
}

// Favorite 收藏表
type Favorite struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex:idx_user_game" json:"user_id"`
	GameID    uint      `gorm:"uniqueIndex:idx_user_game" json:"game_id"`
	CreatedAt time.Time `json:"created_at"`
}

// GameRecord 游戏记录表
type GameRecord struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UserID       uint       `gorm:"index" json:"user_id"`
	GameID       uint       `gorm:"index" json:"game_id"`
	Game         Game       `gorm:"foreignKey:GameID" json:"game,omitempty"`
	ProviderCode string     `gorm:"size:32" json:"provider_code"`
	BetAmount    int64      `json:"bet_amount"`
	WinAmount    int64      `json:"win_amount"`
	Status       int        `gorm:"default:1" json:"status"` // 1=进行中 2=已结算
	RoundID      string     `gorm:"size:64" json:"round_id"`
	CreatedAt    time.Time  `json:"created_at"`
	SettledAt    *time.Time `json:"settled_at"`
}

// Notification 通知表
type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"` // 0=全局通知
	Title     string    `gorm:"size:128" json:"title"`
	Content   string    `gorm:"size:1024" json:"content"`
	Type      int       `json:"type"` // 1=系统公告 2=个人通知
	IsRead    bool      `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// HotSearchTag 热门搜索标签
type HotSearchTag struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"size:32" json:"name"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
	Status    int    `gorm:"default:1" json:"status"` // 1=启用 2=停用
}

// CoinLogType 金币流水类型常量
const (
	CoinLogTypeRegister = 1
	CoinLogTypeCheckin  = 2
	CoinLogTypeBet      = 3
	CoinLogTypeWin      = 4
)

// CoinLogTypeLabel 金币流水类型标签
func CoinLogTypeLabel(t int) string {
	switch t {
	case CoinLogTypeRegister:
		return "注册赠送"
	case CoinLogTypeCheckin:
		return "每日签到"
	case CoinLogTypeBet:
		return "游戏投注"
	case CoinLogTypeWin:
		return "游戏赢取"
	default:
		return "未知"
	}
}
