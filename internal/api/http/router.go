package httpapi

import (
	"net/http"
	"strings"

	"fruit-store-api/internal/api/http/handlers"
	"fruit-store-api/internal/api/http/middleware"
	"fruit-store-api/internal/httpx"
)

func NewRouter(
	authHandler *handlers.AuthHandler,
	usersHandler *handlers.UsersHandler,
	fruitHandler *handlers.FruitHandler,
	jwtAuth *middleware.JWTAuth,
) http.Handler {
	mux := http.NewServeMux()

	// public
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/auth/login", authHandler.Login)

	// wrappers
	jwt := func(h http.Handler) http.Handler { return jwtAuth.Middleware(h) }
	admin := func(h http.Handler) http.Handler { return middleware.RequireAdmin(h) }

	// -------------------------
	// /users (admin only)
	// POST /users  -> create
	// GET  /users  -> list
	// -------------------------
	mux.Handle("/users", jwt(admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			usersHandler.Create(w, r)
		case http.MethodGet:
			usersHandler.List(w, r)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed, httpx.ErrCodeMethodNotAllowed, "method not allowed", nil)
		}
	}))))

	// -------------------------
	// /fruits
	// POST /fruits -> admin
	// GET  /fruits -> admin/user (cache no service)
	// -------------------------
	mux.Handle("/fruits", jwt(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fruitHandler.List(w, r)
		case http.MethodPost:
			admin(http.HandlerFunc(fruitHandler.Create)).ServeHTTP(w, r)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed, httpx.ErrCodeMethodNotAllowed, "method not allowed", nil)
		}
	})))

	// -------------------------
	// /fruits/{id}
	// GET    -> admin/user
	// PUT    -> admin
	// DELETE -> admin
	// -------------------------
	mux.Handle("/fruits/", jwt(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/fruits/")
		if id == "" || strings.Contains(id, "/") {
			http.NotFound(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			fruitHandler.GetByID(w, r, id)

		case http.MethodPut:
			admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fruitHandler.Update(w, r, id)
			})).ServeHTTP(w, r)

		case http.MethodDelete:
			admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fruitHandler.Delete(w, r, id)
			})).ServeHTTP(w, r)

		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed, httpx.ErrCodeMethodNotAllowed, "method not allowed", nil)
		}
	})))

	return mux
}
