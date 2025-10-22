package cache

import (
	"context"
	"time"
)

// Plugin defines the cache plugin interface
type Plugin interface {
	Connect(ctx context.Context) error
	Disconnect(ctx context.Context) error
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	GetType() string
}
