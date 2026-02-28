package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Mock     MockConfig     `mapstructure:"mock"`
	Coin     CoinConfig     `mapstructure:"coin"`
	CORS     CORSConfig     `mapstructure:"cors"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret        string `mapstructure:"secret"`
	AccessExpire  string `mapstructure:"access_expire"`
	RefreshExpire string `mapstructure:"refresh_expire"`
}

type MockConfig struct {
	Enabled    bool `mapstructure:"enabled"`
	OTPAnyPass bool `mapstructure:"otp_any_pass"`
}

type CoinConfig struct {
	RegisterBonus int64 `mapstructure:"register_bonus"`
	CheckinReward int64 `mapstructure:"checkin_reward"`
}

type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
}

var C Config

func Load(path string) error {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return err
	}
	return viper.Unmarshal(&C)
}
