package cache

import (
	"context"
	"encoding/json"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"time"
)

var ErrNotFound = errors.New("cache: key not found")

type RedisCache struct {
	redis     *redis.Client
	namespace string
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{
		redis: client,
	}
}

func (c *RedisCache) Get(ctx context.Context, key string, target any) error {
	data, err := c.redis.Get(ctx, c.buildKey(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return ErrNotFound
	}
	if err != nil {
		return errors.WithStack(err)
	}
	err = json.Unmarshal(data, target)
	return errors.WithStack(err)
}

func (c *RedisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return errors.WithStack(err)
	}
	err = c.redis.Set(ctx, c.buildKey(key), data, ttl).Err()
	return errors.WithStack(err)
}

func (c *RedisCache) WithNamespace(namespace string) *RedisCache {
	clone := *c
	clone.namespace = namespace
	return &clone
}

func (c *RedisCache) buildKey(key string) string {
	return c.namespace + key
}
