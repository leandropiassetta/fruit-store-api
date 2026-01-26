package postgres

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"fruit-store-api/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestFruitRepo_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`INSERT INTO fruits (id, name, price, quantity_in_stock, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
	)).WithArgs(fruit.ID, fruit.Name, fruit.Price, fruit.QuantityInStock, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), fruit)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Create_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`INSERT INTO fruits (id, name, price, quantity_in_stock, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
	)).WithArgs(fruit.ID, fruit.Name, fruit.Price, fruit.QuantityInStock, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("database error"))

	err = repo.Create(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_GetByID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "name", "price", "quantity_in_stock", "created_at", "updated_at"}).
		AddRow("1", "Apple", 1.5, 100, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		WHERE id = $1`,
	)).WithArgs("1").WillReturnRows(rows)

	fruit, err := repo.GetByID(context.Background(), "1")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if fruit.ID != "1" {
		t.Fatalf("expected ID '1', got %s", fruit.ID)
	}
	if fruit.Name != "Apple" {
		t.Fatalf("expected name 'Apple', got %s", fruit.Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		WHERE id = $1`,
	)).WithArgs("999").WillReturnError(sql.ErrNoRows)

	_, err = repo.GetByID(context.Background(), "999")
	if err == nil || err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_GetByID_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		WHERE id = $1`,
	)).WithArgs("1").WillReturnError(errors.New("connection failed"))

	_, err = repo.GetByID(context.Background(), "1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_List_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "name", "price", "quantity_in_stock", "created_at", "updated_at"}).
		AddRow("1", "Apple", 1.5, 100, now, now).
		AddRow("2", "Banana", 0.8, 50, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		ORDER BY created_at DESC`,
	)).WillReturnRows(rows)

	fruits, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(fruits) != 2 {
		t.Fatalf("expected 2 fruits, got %d", len(fruits))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_List_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	rows := sqlmock.NewRows([]string{"id", "name", "price", "quantity_in_stock", "created_at", "updated_at"})

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		ORDER BY created_at DESC`,
	)).WillReturnRows(rows)

	fruits, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(fruits) != 0 {
		t.Fatalf("expected 0 fruits, got %d", len(fruits))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_List_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, price, quantity_in_stock, created_at, updated_at
		FROM fruits
		ORDER BY created_at DESC`,
	)).WillReturnError(errors.New("connection failed"))

	_, err = repo.List(context.Background())
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Update_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple Updated",
		Price:           2.0,
		QuantityInStock: 50,
		UpdatedAt:       time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE fruits
		SET name = $2,
		    price = $3,
		    quantity_in_stock = $4,
		    updated_at = $5
		WHERE id = $1`,
	)).WithArgs(fruit.ID, fruit.Name, fruit.Price, fruit.QuantityInStock, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.Update(context.Background(), fruit)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Update_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	fruit := &domain.Fruit{
		ID:              "999",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
		UpdatedAt:       time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE fruits
		SET name = $2,
		    price = $3,
		    quantity_in_stock = $4,
		    updated_at = $5
		WHERE id = $1`,
	)).WithArgs(fruit.ID, fruit.Name, fruit.Price, fruit.QuantityInStock, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.Update(context.Background(), fruit)
	if err == nil || err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Update_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	fruit := &domain.Fruit{
		ID:              "1",
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
		UpdatedAt:       time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE fruits
		SET name = $2,
		    price = $3,
		    quantity_in_stock = $4,
		    updated_at = $5
		WHERE id = $1`,
	)).WithArgs(fruit.ID, fruit.Name, fruit.Price, fruit.QuantityInStock, sqlmock.AnyArg()).
		WillReturnError(errors.New("connection failed"))

	err = repo.Update(context.Background(), fruit)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Delete_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	mock.ExpectExec(regexp.QuoteMeta(
		`DELETE FROM fruits WHERE id = $1`,
	)).WithArgs("1").WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.Delete(context.Background(), "1")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Delete_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	mock.ExpectExec(regexp.QuoteMeta(
		`DELETE FROM fruits WHERE id = $1`,
	)).WithArgs("999").WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.Delete(context.Background(), "999")
	if err == nil || err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestFruitRepo_Delete_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewFruitRepo(db)

	mock.ExpectExec(regexp.QuoteMeta(
		`DELETE FROM fruits WHERE id = $1`,
	)).WithArgs("1").WillReturnError(errors.New("connection failed"))

	err = repo.Delete(context.Background(), "1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}
