package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"fruit-store-api/internal/domain"
)

type mockFruitRepo struct {
	fruits      map[string]*domain.Fruit
	shouldFail  bool
	shouldFail2 bool
}

func (m *mockFruitRepo) Create(ctx context.Context, f *domain.Fruit) error {
	if m.shouldFail {
		return errors.New("create failed")
	}
	m.fruits[f.ID] = f
	return nil
}

func (m *mockFruitRepo) GetByID(ctx context.Context, id string) (*domain.Fruit, error) {
	if m.shouldFail {
		return nil, errors.New("get failed")
	}
	f, ok := m.fruits[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return f, nil
}

func (m *mockFruitRepo) List(ctx context.Context) ([]domain.Fruit, error) {
	if m.shouldFail {
		return nil, errors.New("list failed")
	}
	result := make([]domain.Fruit, 0, len(m.fruits))
	for _, f := range m.fruits {
		result = append(result, *f)
	}
	return result, nil
}

func (m *mockFruitRepo) Update(ctx context.Context, f *domain.Fruit) error {
	if m.shouldFail {
		return errors.New("update failed")
	}
	if _, ok := m.fruits[f.ID]; !ok {
		return errors.New("not found")
	}
	m.fruits[f.ID] = f
	return nil
}

func (m *mockFruitRepo) Delete(ctx context.Context, id string) error {
	if m.shouldFail {
		return errors.New("delete failed")
	}
	if _, ok := m.fruits[id]; !ok {
		return errors.New("not found")
	}
	delete(m.fruits, id)
	return nil
}

type mockFruitCache struct {
	data        map[string][]domain.Fruit
	shouldFail  bool
	shouldFail2 bool
	cacheHit    bool
}

func (m *mockFruitCache) GetList(ctx context.Context) ([]domain.Fruit, bool, error) {
	if m.shouldFail {
		return nil, false, errors.New("cache get failed")
	}
	if m.cacheHit {
		return m.data["list"], true, nil
	}
	return nil, false, nil
}

func (m *mockFruitCache) SetList(ctx context.Context, fruits []domain.Fruit, ttl time.Duration) error {
	if m.shouldFail2 {
		return errors.New("cache set failed")
	}
	m.data["list"] = fruits
	return nil
}

func (m *mockFruitCache) InvalidateList(ctx context.Context) error {
	delete(m.data, "list")
	return nil
}

func TestFruitService_Create_Success(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}

	err := svc.Create(context.Background(), fruit)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if _, ok := repo.fruits[fruit.ID]; !ok {
		t.Fatalf("fruit not created in repo")
	}
}

func TestFruitService_Create_ValidationError(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "",
		Price:           1.5,
		QuantityInStock: 100,
	}

	err := svc.Create(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestFruitService_Create_NegativePrice(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           -1.0,
		QuantityInStock: 100,
	}

	err := svc.Create(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected validation error for negative price")
	}
}

func TestFruitService_Create_NegativeQuantity(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: -10,
	}

	err := svc.Create(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected validation error for negative quantity")
	}
}

func TestFruitService_Create_RepoError(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit), shouldFail: true}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}

	err := svc.Create(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected repo error")
	}
}

func TestFruitService_Create_InvalidatesCacheOnSuccess(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	cache.data["list"] = []domain.Fruit{{ID: "old"}}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}

	svc.Create(context.Background(), fruit)

	if _, ok := cache.data["list"]; ok {
		t.Fatalf("expected cache to be invalidated")
	}
}

func TestFruitService_Update_Success(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}
	repo.fruits["1"] = fruit

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit.Price = 2.0
	err := svc.Update(context.Background(), fruit)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestFruitService_Update_ValidationError(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "",
		Price:           1.5,
		QuantityInStock: 100,
	}

	err := svc.Update(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestFruitService_Update_RepoError(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit), shouldFail: true}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}

	err := svc.Update(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected repo error")
	}
}

func TestFruitService_Delete_Success(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	repo.fruits["1"] = &domain.Fruit{ID: "1", Name: "Apple"}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	err := svc.Delete(context.Background(), "1")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if _, ok := repo.fruits["1"]; ok {
		t.Fatalf("fruit should be deleted")
	}
}

func TestFruitService_Delete_RepoError(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit), shouldFail: true}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	err := svc.Delete(context.Background(), "1")
	if err == nil {
		t.Fatalf("expected repo error")
	}
}

func TestFruitService_GetByID_Success(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	fruit := &domain.Fruit{
		ID:    "1",
		Name:  "Apple",
		Price: 1.5,
	}
	repo.fruits["1"] = fruit

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	retrieved, err := svc.GetByID(context.Background(), "1")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if retrieved.ID != "1" {
		t.Fatalf("expected fruit id 1, got %s", retrieved.ID)
	}
}

func TestFruitService_GetByID_NotFound(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	_, err := svc.GetByID(context.Background(), "nonexistent")
	if err == nil {
		t.Fatalf("expected error for nonexistent fruit")
	}
}

func TestFruitService_List_CacheHit(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit), cacheHit: true}

	cachedFruits := []domain.Fruit{
		{ID: "1", Name: "Cached Apple"},
	}
	cache.data["list"] = cachedFruits

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruits, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(fruits) != 1 || fruits[0].ID != "1" {
		t.Fatalf("expected cached fruit")
	}
}

func TestFruitService_List_CacheMiss(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit), cacheHit: false}

	repo.fruits["1"] = &domain.Fruit{ID: "1", Name: "Apple"}
	repo.fruits["2"] = &domain.Fruit{ID: "2", Name: "Banana"}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	fruits, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(fruits) != 2 {
		t.Fatalf("expected 2 fruits, got %d", len(fruits))
	}

	if cached, ok := cache.data["list"]; !ok || len(cached) != 2 {
		t.Fatalf("expected cache to be populated")
	}
}

func TestFruitService_List_RepoError(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit), shouldFail: true}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
	)

	_, err := svc.List(context.Background())
	if err == nil {
		t.Fatalf("expected repo error")
	}
}

func TestFruitService_List_WithoutCache(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}

	repo.fruits["1"] = &domain.Fruit{ID: "1", Name: "Apple"}

	svc := NewFruitService(
		WithFruitRepo(repo),
	)

	fruits, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(fruits) != 1 {
		t.Fatalf("expected 1 fruit, got %d", len(fruits))
	}
}

func TestFruitService_Create_WithoutCache(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
	)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}

	err := svc.Create(context.Background(), fruit)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestFruitService_CustomTTL(t *testing.T) {
	repo := &mockFruitRepo{fruits: make(map[string]*domain.Fruit)}
	cache := &mockFruitCache{data: make(map[string][]domain.Fruit)}

	svc := NewFruitService(
		WithFruitRepo(repo),
		WithFruitCache(cache),
		WithFruitListTTL(1*time.Minute),
	)

	repo.fruits["1"] = &domain.Fruit{ID: "1", Name: "Apple"}

	fruits, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(fruits) != 1 {
		t.Fatalf("expected 1 fruit")
	}
}

func TestFruitService_PanicNilRepo(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic when repo is nil")
		}
	}()

	NewFruitService()
}
