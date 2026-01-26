package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fruit-store-api/internal/adapters/auth"
	"fruit-store-api/internal/domain"
)

func TestJWTAuth_Middleware_ValidToken(t *testing.T) {
	secret := "test-secret"
	jwtAuth := NewJWTAuth(secret)

	// Generate a valid token
	provider := auth.NewJWTProvider(secret, 1*time.Hour)
	user := &domain.User{
		ID:   "user123",
		Role: domain.RoleAdmin,
	}
	token, _, err := provider.Generate(user)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			t.Fatalf("expected user_id in context")
		}
		if userID != "user123" {
			t.Fatalf("expected user_id 'user123', got %s", userID)
		}

		role, ok := RoleFromContext(r.Context())
		if !ok {
			t.Fatalf("expected role in context")
		}
		if role != string(domain.RoleAdmin) {
			t.Fatalf("expected role 'admin', got %s", role)
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	middleware := jwtAuth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if !nextCalled {
		t.Fatalf("expected next handler to be called")
	}
}

func TestJWTAuth_Middleware_MissingBearerToken(t *testing.T) {
	auth := NewJWTAuth("secret")

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	middleware := auth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestJWTAuth_Middleware_InvalidBearerFormat(t *testing.T) {
	auth := NewJWTAuth("secret")

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat")
	w := httptest.NewRecorder()

	middleware := auth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestJWTAuth_Middleware_InvalidToken(t *testing.T) {
	auth := NewJWTAuth("secret")

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid_token_here")
	w := httptest.NewRecorder()

	middleware := auth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestJWTAuth_Middleware_WrongSigningMethod(t *testing.T) {
	auth := NewJWTAuth("secret")

	// Token with RS256 instead of HS256
	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.POdHcP8r0iX3ImzJ4O-r9OnXVHGXzjAT6ysUbCJuKUs"

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	middleware := auth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestJWTAuth_Middleware_InvalidClaims(t *testing.T) {
	auth := NewJWTAuth("secret")

	// Token without sub or role
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpYXQiOjEwMDAwMDAwMDAsImV4cCI6MjAwMDAwMDAwMH0.PZJFJ1Q1Z1Q1Z1Q1Z1Q1Z1Q1Z1Q1Z1Q1Z1Q1Z1Q1Z1"

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	middleware := auth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestJWTAuth_Middleware_EmptyAuthHeader(t *testing.T) {
	auth := NewJWTAuth("secret")

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "")
	w := httptest.NewRecorder()

	middleware := auth.Middleware(nextHandler)
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestJWTAuth_ContextExtraction_UserID(t *testing.T) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, ctxUserIDKey, "test_user_id")

	userID, ok := UserIDFromContext(ctx)
	if !ok {
		t.Fatalf("expected to extract user_id from context")
	}
	if userID != "test_user_id" {
		t.Fatalf("expected user_id 'test_user_id', got %s", userID)
	}
}

func TestJWTAuth_ContextExtraction_Role(t *testing.T) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, ctxRoleKey, "admin")

	role, ok := RoleFromContext(ctx)
	if !ok {
		t.Fatalf("expected to extract role from context")
	}
	if role != "admin" {
		t.Fatalf("expected role 'admin', got %s", role)
	}
}

func TestJWTAuth_ContextExtraction_MissingUserID(t *testing.T) {
	ctx := context.Background()

	userID, ok := UserIDFromContext(ctx)
	if ok {
		t.Fatalf("expected no user_id in context")
	}
	if userID != "" {
		t.Fatalf("expected empty string, got %s", userID)
	}
}

func TestJWTAuth_ContextExtraction_MissingRole(t *testing.T) {
	ctx := context.Background()

	role, ok := RoleFromContext(ctx)
	if ok {
		t.Fatalf("expected no role in context")
	}
	if role != "" {
		t.Fatalf("expected empty string, got %s", role)
	}
}

func TestRequireAdmin_Success(t *testing.T) {
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	ctx := context.WithValue(req.Context(), ctxRoleKey, "admin")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	middlewareHandler := RequireAdmin(nextHandler)
	middlewareHandler.ServeHTTP(w, req)

	if !nextCalled {
		t.Fatalf("expected next handler to be called")
	}
}

func TestRequireAdmin_Forbidden_UserRole(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	ctx := context.WithValue(req.Context(), ctxRoleKey, "user")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	middlewareHandler := RequireAdmin(nextHandler)
	middlewareHandler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
}

func TestRequireAdmin_Forbidden_NoRole(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	middlewareHandler := RequireAdmin(nextHandler)
	middlewareHandler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
}

func TestRequireAdmin_Forbidden_InvalidRole(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	ctx := context.WithValue(req.Context(), ctxRoleKey, "invalid")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	middlewareHandler := RequireAdmin(nextHandler)
	middlewareHandler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
}
