package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/wayar/golang-monorepo-multiservice-starter/lib/config"
	"github.com/redis/go-redis/v9"
)

// RedisPlugin implements Plugin for Redis
type RedisPlugin struct {
	client *redis.Client
	config config.RedisConfig
}

// NewRedis creates a new Redis plugin instance
func NewRedis(cfg config.RedisConfig) *RedisPlugin {
	return &RedisPlugin{
		config: cfg,
	}
}

func (r *RedisPlugin) Connect(ctx context.Context) error {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", r.config.Host, r.config.Port),
		Password: r.config.Password,
		DB:       r.config.DB,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to redis: %w", err)
	}

	r.client = client
	return nil
}

func (r *RedisPlugin) Disconnect(ctx context.Context) error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}

func (r *RedisPlugin) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *RedisPlugin) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

func (r *RedisPlugin) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *RedisPlugin) Exists(ctx context.Context, key string) (bool, error) {
	val, err := r.client.Exists(ctx, key).Result()
	return val > 0, err
}

func (r *RedisPlugin) GetType() string {
	return "redis"
}

// GetClient returns the underlying redis.Client instance
func (r *RedisPlugin) GetClient() *redis.Client {
	return r.client
}
