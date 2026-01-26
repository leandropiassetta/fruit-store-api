package ports

import (
	"context"
	"fruit-store-api/internal/domain"
)

type UserWriterRepository interface {
	Create(ctx context.Context, u *domain.User) error
	List(ctx context.Context) ([]domain.User, error)
}
