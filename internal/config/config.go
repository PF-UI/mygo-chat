package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

// Config 汇总所有微服务需要的关键配置。
type Config struct {
	Env              string `envconfig:"ENV" default:"development"`
	HTTPPort         int    `envconfig:"HTTP_PORT" default:"8080"`
	WSPort           int    `envconfig:"WS_PORT" default:"8081"`
	RedisAddr        string `envconfig:"REDIS_ADDR" default:"localhost:6379"`
	RedisPassword    string `envconfig:"REDIS_PASSWORD" default:""`
	DatabaseDriver   string `envconfig:"DATABASE_DRIVER" default:"mysql"`
	DatabaseURL      string `envconfig:"DATABASE_URL" default:"visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local"`
	JWTSecret        string `envconfig:"JWT_SECRET" default:"change-me"`
	StoragePath      string `envconfig:"STORAGE_PATH" default:"./uploads"`
	MaxUploadBytesMB int64  `envconfig:"MAX_UPLOAD_MB" default:"100"`
}

// Load 从环境变量解析配置。
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("CHAT", &cfg); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return &cfg, nil
}
