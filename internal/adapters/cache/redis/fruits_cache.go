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
	rdb *goredis.Client
	key string
}

var _ ports.FruitCache = (*FruitCache)(nil)

const defaultFruitListCacheKey = "cache:fruits:list:v1"

func NewFruitCache(rdb *goredis.Client) *FruitCache {
	return &FruitCache{
		rdb: rdb,
		key: defaultFruitListCacheKey,
	}
}

// GetList retorna (fruits, hit, err)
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
		// dado corrompido no cache: invalida e trata como miss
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
