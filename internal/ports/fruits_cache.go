package ports

import (
	"context"
	"time"

	"fruit-store-api/internal/domain"
)

type FruitCache interface {
	GetList(ctx context.Context) ([]domain.Fruit, bool, error)
	SetList(ctx context.Context, fruits []domain.Fruit, ttl time.Duration) error
	InvalidateList(ctx context.Context) error
}
