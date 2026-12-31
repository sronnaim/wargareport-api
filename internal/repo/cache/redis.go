package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	rdb *redis.Client
}

func NewRedisCache(rdb *redis.Client) Cache {
	return Redis{
		rdb: rdb,
	}
}

func (r Redis) Get(ctx context.Context, key string, dst any) (bool, error) {
	b, err := r.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if err := json.Unmarshal(b, dst); err != nil {
		return false, nil
	}

	return true, nil
}

func (r Redis) Set(ctx context.Context, key string, val any, exp time.Duration) error {
	out, err := json.Marshal(val)

	if err != nil {
		return err
	}

	if err := r.rdb.Set(ctx, key, string(out), exp).Err(); err != nil {
		return err
	}

	return nil
}

func (r Redis) Incr(ctx context.Context, key string) error {
	return r.rdb.Incr(ctx, key).Err()
}

func (r Redis) Del(ctx context.Context, keys ...string) error {
	return r.rdb.Del(ctx, keys...).Err()
}
