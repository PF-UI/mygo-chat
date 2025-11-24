package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// NewClient 根据地址创建 redis 客户端。
func NewClient(addr, password string) (*goredis.Client, error) {
	if !strings.Contains(addr, ":") {
		return nil, fmt.Errorf("invalid redis addr: %s", addr)
	}
	return goredis.NewClient(&goredis.Options{
		Addr:        addr,
		Password:    password,
		DialTimeout: 5 * time.Second,
		ReadTimeout: 3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}), nil
}

// HealthCheck 简单 ping。
func HealthCheck(ctx context.Context, client *goredis.Client) error {
	if client == nil {
		return fmt.Errorf("redis client is nil")
	}
	return client.Ping(ctx).Err()
}

