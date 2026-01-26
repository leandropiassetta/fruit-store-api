package ports

import "fruit-store-api/internal/domain"

type TokenProvider interface {
	Generate(user *domain.User) (token string, expiresInSeconds int64, err error)
}
