package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/ports"
)

var (
	// exposto como "contrato" pro service/handler mapear pra 404
	ErrNotFound = errors.New("not found")
)

type FruitRepo struct {
	db *sql.DB
}

var _ ports.FruitRepository = (*FruitRepo)(nil)

func NewFruitRepo(db *sql.DB) *FruitRepo {
	return &FruitRepo{db: db}
}

func (r *FruitRepo) Create(ctx context.Context, f *domain.Fruit) error {
	logger.Debug(ctx, "fruit_repo.create", logger.String("fruit_id", f.ID), logger.String("name", f.Name))

	const q = `
		INSERT INTO fruits (id, name, price, quantity_in_stock, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, q,
		f.ID,
		f.Name,
		f.Price,
		f.QuantityInStock,
		f.CreatedAt,
		f.UpdatedAt,
	)
	if err != nil {
		logger.Error(ctx, "fruit_repo.create_error", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}
	logger.Debug(ctx, "fruit_repo.fruit_inserted", logger.String("fruit_id", f.ID), logger.String("name", f.Name))
	return nil
}

func (r *FruitRepo) GetByID(ctx context.Context, id string) (*domain.Fruit, error) {
	logger.Debug(ctx, "fruit_repo.get_by_id", logger.String("fruit_id", id))

	const q = `
		SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		WHERE id = $1
	`

	var f domain.Fruit
	var createdAt, updatedAt time.Time

	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&f.ID,
		&f.Name,
		&f.Price,
		&f.QuantityInStock,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logger.Debug(ctx, "fruit_repo.fruit_not_found", logger.String("fruit_id", id))
			return nil, ErrNotFound
		}
		logger.Error(ctx, "fruit_repo.get_by_id_error", logger.String("fruit_id", id), logger.Any("error", err))
		return nil, err
	}

	f.CreatedAt = createdAt
	f.UpdatedAt = updatedAt
	logger.Debug(ctx, "fruit_repo.fruit_found", logger.String("fruit_id", id), logger.String("name", f.Name))
	return &f, nil
}

func (r *FruitRepo) List(ctx context.Context) ([]domain.Fruit, error) {
	logger.Debug(ctx, "fruit_repo.list_started")

	const q = `
		SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		logger.Error(ctx, "fruit_repo.list_query_error", logger.Any("error", err))
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Fruit, 0, 32)

	for rows.Next() {
		var f domain.Fruit
		var createdAt, updatedAt time.Time

		if err := rows.Scan(
			&f.ID,
			&f.Name,
			&f.Price,
			&f.QuantityInStock,
			&createdAt,
			&updatedAt,
		); err != nil {
			logger.Error(ctx, "fruit_repo.list_scan_error", logger.Any("error", err))
			return nil, err
		}
		f.CreatedAt = createdAt
		f.UpdatedAt = updatedAt
		out = append(out, f)
	}

	if err := rows.Err(); err != nil {
		logger.Error(ctx, "fruit_repo.list_rows_error", logger.Any("error", err))
		return nil, err
	}

	logger.Debug(ctx, "fruit_repo.list_completed", logger.Int("count", len(out)))
	return out, nil
}

func (r *FruitRepo) Update(ctx context.Context, f *domain.Fruit) error {
	logger.Debug(ctx, "fruit_repo.update", logger.String("fruit_id", f.ID), logger.String("name", f.Name))

	const q = `
		UPDATE fruits
		SET name = $2,
		    price = $3,
		    quantity_in_stock = $4,
		    updated_at = $5
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, q,
		f.ID,
		f.Name,
		f.Price,
		f.QuantityInStock,
		f.UpdatedAt,
	)
	if err != nil {
		logger.Error(ctx, "fruit_repo.update_error", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		logger.Error(ctx, "fruit_repo.rows_affected_error", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}
	if n == 0 {
		logger.Debug(ctx, "fruit_repo.fruit_not_found_for_update", logger.String("fruit_id", f.ID))
		return ErrNotFound
	}
	logger.Debug(ctx, "fruit_repo.fruit_updated", logger.String("fruit_id", f.ID), logger.String("name", f.Name))
	return nil
}

func (r *FruitRepo) Delete(ctx context.Context, id string) error {
	logger.Debug(ctx, "fruit_repo.delete", logger.String("fruit_id", id))

	const q = `DELETE FROM fruits WHERE id = $1`

	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		logger.Error(ctx, "fruit_repo.delete_error", logger.String("fruit_id", id), logger.Any("error", err))
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		logger.Error(ctx, "fruit_repo.rows_affected_error", logger.String("fruit_id", id), logger.Any("error", err))
		return err
	}
	if n == 0 {
		logger.Debug(ctx, "fruit_repo.fruit_not_found_for_delete", logger.String("fruit_id", id))
		return ErrNotFound
	}
	logger.Debug(ctx, "fruit_repo.fruit_deleted", logger.String("fruit_id", id))
	return nil
}
