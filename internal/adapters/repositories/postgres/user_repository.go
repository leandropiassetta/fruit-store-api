package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/services"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	logger.Debug(ctx, "user_repo.get_by_username", logger.String("username", username))

	const query = `
		SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	row := r.db.QueryRowContext(ctx, query, username)

	var u domain.User
	if err := row.Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logger.Debug(ctx, "user_repo.user_not_found", logger.String("username", username))
			return nil, err
		}
		logger.Error(ctx, "user_repo.query_error", logger.String("username", username), logger.Any("error", err))
		return nil, err
	}
	logger.Debug(ctx, "user_repo.user_found", logger.String("user_id", u.ID), logger.String("username", username))
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	logger.Debug(ctx, "user_repo.create", logger.String("user_id", u.ID), logger.String("username", u.Username), logger.String("role", string(u.Role)))

	const query = `
		INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		u.ID,
		u.Username,
		u.PasswordHash,
		string(u.Role),
		u.CreatedAt,
		u.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") || strings.Contains(err.Error(), "users_username_key") {
			logger.Warn(ctx, "user_repo.duplicate_user", logger.String("username", u.Username))
			return services.ErrUserAlreadyExists
		}
		logger.Error(ctx, "user_repo.create_error", logger.String("user_id", u.ID), logger.Any("error", err))
		return err
	}
	logger.Debug(ctx, "user_repo.user_inserted", logger.String("user_id", u.ID), logger.String("username", u.Username))
	return nil
}

func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	logger.Debug(ctx, "user_repo.list_started")

	const query = `
		SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		logger.Error(ctx, "user_repo.list_query_error", logger.Any("error", err))
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID,
			&u.Username,
			&u.PasswordHash,
			&u.Role,
			&u.CreatedAt,
			&u.UpdatedAt,
		); err != nil {
			logger.Error(ctx, "user_repo.list_scan_error", logger.Any("error", err))
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		logger.Error(ctx, "user_repo.list_rows_error", logger.Any("error", err))
		return nil, err
	}

	return users, nil
}
