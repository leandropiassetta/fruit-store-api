package ports

import (
	"context"

	"fruit-store-api/internal/domain"
)

type FruitRepository interface {
	Create(ctx context.Context, f *domain.Fruit) error
	GetByID(ctx context.Context, id string) (*domain.Fruit, error)
	List(ctx context.Context) ([]domain.Fruit, error)
	Update(ctx context.Context, f *domain.Fruit) error
	Delete(ctx context.Context, id string) error
}
