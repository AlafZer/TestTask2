package redis

import (
	"TestTask2/internal/config"
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func ConnectToRedis(ctx context.Context) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:            config.CfgHolder.Get().Redis.Host,
		Password:        config.CfgHolder.Get().Redis.Password,
		DB:              config.CfgHolder.Get().Redis.DB,
		MaxRetries:      5,
		MinRetryBackoff: time.Second * 1,
		MaxRetryBackoff: time.Second * 10,
	})
}
