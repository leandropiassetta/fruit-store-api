package redis

import (
	"context"
	"encoding/json"
	"time"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/ports"

	goredis "github.com/redis/go-redis/v9"
)

type FruitCache struct {
	rdb        *goredis.Client
	key        string
	defaultTTL time.Duration
}

var _ ports.FruitCache = (*FruitCache)(nil)

const (
	defaultFruitListCacheKey = "cache:fruits:list:v1"
	defaultFruitCacheTTL     = 30 * time.Second
)

// FruitCacheOpt is a functional option for FruitCache configuration
type FruitCacheOpt func(*FruitCache)

// WithTTL sets the default TTL for fruit list cache entries
func WithTTL(ttl time.Duration) FruitCacheOpt {
	return func(c *FruitCache) {
		c.defaultTTL = ttl
	}
}

// WithKeyPrefix sets a custom cache key for fruit list
func WithKeyPrefix(prefix string) FruitCacheOpt {
	return func(c *FruitCache) {
		c.key = prefix
	}
}

// NewFruitCache creates a new Redis-based fruit cache with optional configuration
func NewFruitCache(rdb *goredis.Client, opts ...FruitCacheOpt) *FruitCache {
	cache := &FruitCache{
		rdb:        rdb,
		key:        defaultFruitListCacheKey,
		defaultTTL: defaultFruitCacheTTL,
	}

	for _, opt := range opts {
		opt(cache)
	}

	return cache
}

// GetList returns (fruits, hit, err)
func (c *FruitCache) GetList(ctx context.Context) ([]domain.Fruit, bool, error) {
	raw, err := c.rdb.Get(ctx, c.key).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, false, nil // cache miss
		}
		return nil, false, err
	}

	var fruits []domain.Fruit
	if err := json.Unmarshal([]byte(raw), &fruits); err != nil {
		// Corrupted cache data: invalidate and treat as miss
		_ = c.rdb.Del(ctx, c.key).Err()
		return nil, false, nil
	}

	return fruits, true, nil
}

func (c *FruitCache) SetList(ctx context.Context, fruits []domain.Fruit, ttl time.Duration) error {
	b, err := json.Marshal(fruits)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, c.key, b, ttl).Err()
}

func (c *FruitCache) InvalidateList(ctx context.Context) error {
	return c.rdb.Del(ctx, c.key).Err()
}
