package postgres

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/services"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestUserRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	user := &domain.User{
		ID:           "1",
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
	)).WithArgs(user.ID, user.Username, user.PasswordHash, string(user.Role), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_Create_DuplicateUsername(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	user := &domain.User{
		ID:           "1",
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
	)).WithArgs(user.ID, user.Username, user.PasswordHash, string(user.Role), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("pq: duplicate key value violates unique constraint \"users_username_key\""))

	err = repo.Create(context.Background(), user)
	if err == nil || err != services.ErrUserAlreadyExists {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_Create_OtherDuplicateError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	user := &domain.User{
		ID:           "1",
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
	)).WithArgs(user.ID, user.Username, user.PasswordHash, string(user.Role), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("duplicate key value violates unique constraint"))

	err = repo.Create(context.Background(), user)
	if err == nil || err != services.ErrUserAlreadyExists {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_Create_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	user := &domain.User{
		ID:           "1",
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
	)).WithArgs(user.ID, user.Username, user.PasswordHash, string(user.Role), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("connection failed"))

	err = repo.Create(context.Background(), user)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_GetByUsername_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "username", "password_hash", "role", "created_at", "updated_at"}).
		AddRow("1", "testuser", "hashed_password", "admin", now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = $1`,
	)).WithArgs("testuser").WillReturnRows(rows)

	user, err := repo.GetByUsername(context.Background(), "testuser")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if user.ID != "1" {
		t.Fatalf("expected ID '1', got %s", user.ID)
	}
	if user.Username != "testuser" {
		t.Fatalf("expected username 'testuser', got %s", user.Username)
	}
	if user.Role != domain.RoleAdmin {
		t.Fatalf("expected role 'admin', got %s", user.Role)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_GetByUsername_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = $1`,
	)).WithArgs("nonexistent").WillReturnError(sql.ErrNoRows)

	_, err = repo.GetByUsername(context.Background(), "nonexistent")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_GetByUsername_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = $1`,
	)).WithArgs("testuser").WillReturnError(errors.New("connection failed"))

	_, err = repo.GetByUsername(context.Background(), "testuser")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_List_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "username", "password_hash", "role", "created_at", "updated_at"}).
		AddRow("1", "user1", "hash1", "user", now, now).
		AddRow("2", "admin1", "hash2", "admin", now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC`,
	)).WillReturnRows(rows)

	users, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	if users[0].Username != "user1" {
		t.Fatalf("expected first user 'user1', got %s", users[0].Username)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_List_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"id", "username", "password_hash", "role", "created_at", "updated_at"})

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC`,
	)).WillReturnRows(rows)

	users, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 0 {
		t.Fatalf("expected 0 users, got %d", len(users))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_List_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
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

func TestUserRepository_List_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"id", "username", "password_hash", "role", "created_at", "updated_at"}).
		AddRow("1", "user1", "hash1", nil, time.Now(), time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC`,
	)).WillReturnRows(rows)

	_, err = repo.List(context.Background())
	if err == nil {
		t.Fatalf("expected scan error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestUserRepository_List_RowsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "username", "password_hash", "role", "created_at", "updated_at"}).
		AddRow("1", "user1", "hash1", "user", now, now).
		RowError(0, errors.New("row iteration error"))

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, username, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC`,
	)).WillReturnRows(rows)

	_, err = repo.List(context.Background())
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}
