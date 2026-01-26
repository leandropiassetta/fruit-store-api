package memory

import (
	"context"
	"testing"
	"time"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/services"
)

func TestUserRepo_Create_Success(t *testing.T) {
	repo := NewUserRepo()

	user := &domain.User{
		ID:       "1",
		Username: "testuser",
		Role:     domain.RoleUser,
	}

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestUserRepo_Create_Duplicate(t *testing.T) {
	repo := NewUserRepo()

	user1 := &domain.User{
		ID:       "1",
		Username: "testuser",
		Role:     domain.RoleUser,
	}

	err := repo.Create(context.Background(), user1)
	if err != nil {
		t.Fatalf("first create failed: %v", err)
	}

	user2 := &domain.User{
		ID:       "2",
		Username: "testuser",
		Role:     domain.RoleAdmin,
	}

	err = repo.Create(context.Background(), user2)
	if err == nil || err != services.ErrUserAlreadyExists {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestUserRepo_GetByUsername_Success(t *testing.T) {
	repo := NewUserRepo()

	user := &domain.User{
		ID:       "1",
		Username: "testuser",
		Role:     domain.RoleAdmin,
	}

	repo.Create(context.Background(), user)

	retrieved, err := repo.GetByUsername(context.Background(), "testuser")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if retrieved.ID != "1" {
		t.Fatalf("expected ID '1', got %s", retrieved.ID)
	}
	if retrieved.Username != "testuser" {
		t.Fatalf("expected username 'testuser', got %s", retrieved.Username)
	}
	if retrieved.Role != domain.RoleAdmin {
		t.Fatalf("expected role admin, got %s", retrieved.Role)
	}
}

func TestUserRepo_GetByUsername_NotFound(t *testing.T) {
	repo := NewUserRepo()

	_, err := repo.GetByUsername(context.Background(), "nonexistent")
	if err == nil {
		t.Fatalf("expected error for nonexistent user")
	}
}

func TestUserRepo_GetByUsername_Empty(t *testing.T) {
	repo := NewUserRepo()

	_, err := repo.GetByUsername(context.Background(), "")
	if err == nil {
		t.Fatalf("expected error for empty username")
	}
}

func TestUserRepo_List_Empty(t *testing.T) {
	repo := NewUserRepo()

	users, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 0 {
		t.Fatalf("expected empty list, got %d users", len(users))
	}
}

func TestUserRepo_List_Multiple(t *testing.T) {
	repo := NewUserRepo()

	user1 := &domain.User{
		ID:       "1",
		Username: "user1",
		Role:     domain.RoleUser,
	}

	user2 := &domain.User{
		ID:       "2",
		Username: "user2",
		Role:     domain.RoleAdmin,
	}

	user3 := &domain.User{
		ID:       "3",
		Username: "user3",
		Role:     domain.RoleUser,
	}

	repo.Create(context.Background(), user1)
	repo.Create(context.Background(), user2)
	repo.Create(context.Background(), user3)

	users, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 3 {
		t.Fatalf("expected 3 users, got %d", len(users))
	}
}

func TestUserRepo_List_ContainsAllUsers(t *testing.T) {
	repo := NewUserRepo()

	user1 := &domain.User{
		ID:       "1",
		Username: "user1",
		Role:     domain.RoleUser,
	}

	user2 := &domain.User{
		ID:       "2",
		Username: "user2",
		Role:     domain.RoleAdmin,
	}

	repo.Create(context.Background(), user1)
	repo.Create(context.Background(), user2)

	users, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	found1 := false
	found2 := false

	for _, u := range users {
		if u.Username == "user1" {
			found1 = true
		}
		if u.Username == "user2" {
			found2 = true
		}
	}

	if !found1 || !found2 {
		t.Fatalf("expected both users in list")
	}
}

func TestUserRepo_ConcurrentCreate(t *testing.T) {
	repo := NewUserRepo()

	done := make(chan bool, 3)

	go func() {
		repo.Create(context.Background(), &domain.User{ID: "1", Username: "user1", Role: domain.RoleUser})
		done <- true
	}()

	go func() {
		repo.Create(context.Background(), &domain.User{ID: "2", Username: "user2", Role: domain.RoleUser})
		done <- true
	}()

	go func() {
		repo.Create(context.Background(), &domain.User{ID: "3", Username: "user3", Role: domain.RoleUser})
		done <- true
	}()

	<-done
	<-done
	<-done

	users, _ := repo.List(context.Background())
	if len(users) != 3 {
		t.Fatalf("expected 3 users after concurrent creates, got %d", len(users))
	}
}

func TestUserRepo_ConcurrentRead(t *testing.T) {
	repo := NewUserRepo()

	repo.Create(context.Background(), &domain.User{ID: "1", Username: "user1", Role: domain.RoleUser})

	done := make(chan bool, 3)

	go func() {
		repo.GetByUsername(context.Background(), "user1")
		done <- true
	}()

	go func() {
		repo.List(context.Background())
		done <- true
	}()

	go func() {
		repo.GetByUsername(context.Background(), "user1")
		done <- true
	}()

	<-done
	<-done
	<-done
}

func TestUserRepo_Context(t *testing.T) {
	repo := NewUserRepo()

	user := &domain.User{
		ID:       "1",
		Username: "testuser",
		Role:     domain.RoleUser,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	retrieved, err := repo.GetByUsername(ctx, "testuser")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if retrieved.Username != "testuser" {
		t.Fatalf("expected testuser, got %s", retrieved.Username)
	}
}
