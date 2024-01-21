package cache

import (
	"context"
	"time"
)

type ICache interface {
	Get(ctx context.Context, key string, target any) error
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
}
