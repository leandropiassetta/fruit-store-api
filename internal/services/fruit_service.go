package services

import (
	"context"
	"time"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/ports"
)

type FruitService struct {
	repo  ports.FruitRepository
	cache ports.FruitCache

	listTTL time.Duration
}

type FruitServiceOption func(*FruitService)

func WithFruitRepo(r ports.FruitRepository) FruitServiceOption {
	return func(s *FruitService) {
		s.repo = r
	}
}

func WithFruitCache(c ports.FruitCache) FruitServiceOption {
	return func(s *FruitService) {
		s.cache = c
	}
}

func WithFruitListTTL(ttl time.Duration) FruitServiceOption {
	return func(s *FruitService) {
		s.listTTL = ttl
	}
}

func NewFruitService(opts ...FruitServiceOption) *FruitService {
	s := &FruitService{
		listTTL: 30 * time.Second, // default seguro
	}

	for _, opt := range opts {
		opt(s)
	}

	if s.repo == nil {
		panic("FruitService requires FruitRepository")
	}

	return s
}

// --------------------
// Commands
// --------------------

func (s *FruitService) Create(ctx context.Context, f *domain.Fruit) error {
	logger.Debug(ctx, "fruit_service.create_started", logger.String("fruit_id", f.ID), logger.String("name", f.Name))

	if err := f.Validate(); err != nil {
		logger.Debug(ctx, "fruit_service.validation_failed", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}

	if err := s.repo.Create(ctx, f); err != nil {
		logger.Error(ctx, "fruit_service.create_failed", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}

	// Any change invalidates the list cache
	if s.cache != nil {
		_ = s.cache.InvalidateList(ctx)
		logger.Debug(ctx, "fruit_service.cache_invalidated")
	}

	logger.Info(ctx, "fruit_service.fruit_created", logger.String("fruit_id", f.ID), logger.String("name", f.Name))
	return nil
}

func (s *FruitService) Update(ctx context.Context, f *domain.Fruit) error {
	logger.Debug(ctx, "fruit_service.update_started", logger.String("fruit_id", f.ID), logger.String("name", f.Name))

	if err := f.Validate(); err != nil {
		logger.Debug(ctx, "fruit_service.validation_failed", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}

	if err := s.repo.Update(ctx, f); err != nil {
		logger.Error(ctx, "fruit_service.update_failed", logger.String("fruit_id", f.ID), logger.Any("error", err))
		return err
	}

	if s.cache != nil {
		_ = s.cache.InvalidateList(ctx)
		logger.Debug(ctx, "fruit_service.cache_invalidated")
	}

	logger.Info(ctx, "fruit_service.fruit_updated", logger.String("fruit_id", f.ID), logger.String("name", f.Name))
	return nil
}

func (s *FruitService) Delete(ctx context.Context, id string) error {
	logger.Debug(ctx, "fruit_service.delete_started", logger.String("fruit_id", id))

	if err := s.repo.Delete(ctx, id); err != nil {
		logger.Error(ctx, "fruit_service.delete_failed", logger.String("fruit_id", id), logger.Any("error", err))
		return err
	}

	if s.cache != nil {
		_ = s.cache.InvalidateList(ctx)
		logger.Debug(ctx, "fruit_service.cache_invalidated")
	}

	logger.Info(ctx, "fruit_service.fruit_deleted", logger.String("fruit_id", id))
	return nil
}

// --------------------
// Queries
// --------------------

func (s *FruitService) GetByID(ctx context.Context, id string) (*domain.Fruit, error) {
	logger.Debug(ctx, "fruit_service.get_by_id_started", logger.String("fruit_id", id))

	f, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Debug(ctx, "fruit_service.get_by_id_failed", logger.String("fruit_id", id), logger.Any("error", err))
		return nil, err
	}

	logger.Debug(ctx, "fruit_service.fruit_retrieved", logger.String("fruit_id", id), logger.String("name", f.Name))
	return f, nil
}

func (s *FruitService) List(ctx context.Context) ([]domain.Fruit, error) {
	logger.Debug(ctx, "fruit_service.list_started")

	// 1) tenta cache
	if s.cache != nil {
		if fruits, hit, err := s.cache.GetList(ctx); err == nil && hit {
			logger.Debug(ctx, "fruit_service.cache_hit", logger.Int("count", len(fruits)))
			return fruits, nil
		}
		logger.Debug(ctx, "fruit_service.cache_miss")
	}

	// 2) cache miss → busca no repo
	logger.Debug(ctx, "fruit_service.loading_from_repo")
	fruits, err := s.repo.List(ctx)
	if err != nil {
		logger.Error(ctx, "fruit_service.list_failed", logger.Any("error", err))
		return nil, err
	}

	logger.Debug(ctx, "fruit_service.repo_loaded", logger.Int("count", len(fruits)))

	// 3) salva no cache
	if s.cache != nil {
		if err := s.cache.SetList(ctx, fruits, s.listTTL); err != nil {
			logger.Warn(ctx, "fruit_service.cache_set_failed", logger.Any("error", err))
		} else {
			logger.Debug(ctx, "fruit_service.cached", logger.Int("count", len(fruits)))
		}
	}

	logger.Info(ctx, "fruit_service.list_completed", logger.Int("count", len(fruits)))
	return fruits, nil
}
