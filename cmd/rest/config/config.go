package config

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

type Config struct {
	Address           string        `mapstructure:"address"`
	Timeouts          Timeouts      `mapstructure:"timeouts"`
	PostLoginRedirect string        `mapstructure:"post_login_redirect"`
	LogLevel          slog.Level    `mapstructure:"log_level"`
	JWTTTL            time.Duration `mapstructure:"jwt_ttl"`
	RefreshTokenTTL   time.Duration `mapstructure:"refresh_token_ttl"`

	DatabaseURL        string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	JWTSecret          string
}

type Timeouts struct {
	Shutdown     time.Duration `mapstructure:"shutdown"`
	RequestRead  time.Duration `mapstructure:"request_read"`
	RequestWrite time.Duration `mapstructure:"request_write"`
}

func New(file string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(file)

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg, viper.DecodeHook(
		mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.TextUnmarshallerHookFunc(),
		),
	)); err != nil {
		return nil, err
	}

	if err := loadEnv(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func requiredEnv(key string) (string, error) {
	val := os.Getenv(key)
	if val == "" {
		return "", fmt.Errorf("required environment variable %s is not set", key)
	}
	return val, nil
}

func loadEnv(cfg *Config) error {
	var err error

	if cfg.DatabaseURL, err = requiredEnv("DATABASE_URL"); err != nil {
		return err
	}
	if cfg.GoogleClientID, err = requiredEnv("GOOGLE_CLIENT_ID"); err != nil {
		return err
	}
	if cfg.GoogleClientSecret, err = requiredEnv("GOOGLE_CLIENT_SECRET"); err != nil {
		return err
	}
	if cfg.GoogleRedirectURL, err = requiredEnv("GOOGLE_REDIRECT_URL"); err != nil {
		return err
	}
	if cfg.JWTSecret, err = requiredEnv("JWT_SECRET"); err != nil {
		return err
	}

	return nil
}
