package cache

import (
	"context"
	"encoding/json"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"time"
)

var ErrNotFound = errors.New("cache: key not found")

// RedisStore хранит кеш в redis.
type RedisStore struct {
	redis     *redis.Client
	namespace string
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		redis: client,
	}
}

func (s *RedisStore) Get(ctx context.Context, key string, target any) error {
	data, err := s.redis.Get(ctx, s.buildKey(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return ErrNotFound
	}
	if err != nil {
		return errors.WithStack(err)
	}
	err = json.Unmarshal(data, target)
	return errors.WithStack(err)
}

func (s *RedisStore) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return errors.WithStack(err)
	}
	err = s.redis.Set(ctx, s.buildKey(key), data, ttl).Err()
	return errors.WithStack(err)
}

func (s *RedisStore) Delete(ctx context.Context, key string) error {
	err := s.redis.Del(ctx, s.buildKey(key)).Err()
	return errors.WithStack(err)
}

func (s *RedisStore) WithNamespace(namespace string) *RedisStore {
	clone := *s
	clone.namespace = namespace
	return &clone
}

func (s *RedisStore) buildKey(key string) string {
	return s.namespace + key
}
