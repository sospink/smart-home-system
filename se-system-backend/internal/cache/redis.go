package cache

import (
	"context"
	"fmt"
	"time"

	"smart-home-system/se-system-backend/internal/config"

	"github.com/redis/go-redis/v9"
)

// NewRedis 负责创建 Redis 客户端并在启动阶段完成连通性检查。
func NewRedis(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	// 启动时立即验证 Redis 是否可达，避免服务启动后才发现缓存不可用。
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("Redis Ping 失败: %w", err)
	}

	return client, nil
}
