package cache

import (
	"context"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string, dst any) (bool, error)
	Set(ctx context.Context, key string, val any, exp time.Duration) error
	Incr(ctx context.Context, key string) error
	Del(ctx context.Context, keys ...string) error
}
