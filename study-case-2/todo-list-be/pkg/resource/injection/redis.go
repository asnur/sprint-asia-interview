package injection

import (
	"context"
	"fmt"
	"todo-list-be/pkg/config"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	*redis.Client
}

func NewRedis(cfg config.RedisConfig, logger Logger) (Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		logger.Errorf("Failed to connect to Redis: %v", err)
		return Redis{}, err
	}

	logger.Info("Redis connected successfully")
	return Redis{Client: client}, nil
}
