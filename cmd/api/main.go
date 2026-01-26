package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"

	"fruit-store-api/internal/adapters/auth"
	fruitcache "fruit-store-api/internal/adapters/cache/redis"
	"fruit-store-api/internal/adapters/events"
	postgres "fruit-store-api/internal/adapters/repositories/postgres"
	"fruit-store-api/internal/adapters/security"
	httpapi "fruit-store-api/internal/api/http"
	"fruit-store-api/internal/api/http/handlers"
	"fruit-store-api/internal/api/http/middleware"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/services"
)

func main() {
	// Initialize structured logger
	logger.Init("info")
	log := logger.Logger()

	dbDSN := mustEnv("DB_DSN")
	redisAddr := mustEnv("REDIS_ADDR")
	stream := getEnv("USER_CREATED_STREAM", "stream:user.created")
	port := getEnv("PORT", "8080")

	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-me")
	jwtTTL := getEnvDuration("JWT_TTL", time.Hour)

	// Postgres (API)
	log.Info("api_init_database_connecting", slog.String("addr", "postgres"))
	db, err := sql.Open("postgres", dbDSN)
	if err != nil {
		log.Error("api_init_db_open_failed", slog.String("error", err.Error()))
		return
	}
	if err := db.Ping(); err != nil {
		log.Error("api_init_db_ping_failed", slog.String("error", err.Error()))
		return
	}
	log.Info("api_connected_to_postgres")

	// Redis
	log.Info("api_init_redis_connecting", slog.String("addr", redisAddr))
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Error("api_init_redis_ping_failed", slog.String("error", err.Error()))
		return
	}
	log.Info("api_connected_to_redis", slog.String("addr", redisAddr))

	// -------------------------
	// Adapters
	// -------------------------
	log.Info("api_init_adapters")
	userRepo := postgres.NewUserRepository(db)
	fruitRepo := postgres.NewFruitRepo(db)

	hasher := security.NewBcryptHasher()
	jwtp := auth.NewJWTProvider(jwtSecret, jwtTTL)
	publisher := events.NewRedisStreamsPublisher(rdb,
		events.WithStreamName(stream),
		events.WithMaxLenApprox(1000),
	)

	fruitCache := fruitcache.NewFruitCache(rdb,
		fruitcache.WithTTL(30*time.Second),
		fruitcache.WithKeyPrefix("cache:fruits:list:v1"),
	)
	log.Debug("api_adapters_initialized")

	// -------------------------
	// Services
	// -------------------------
	log.Info("api_init_services")
	authService := services.NewAuthService(
		services.WithUserRepo(userRepo),
		services.WithPasswordHasher(hasher),
		services.WithTokenProvider(jwtp),
	)

	userService := services.NewUserService(
		services.WithUserWriter(userRepo), // mantenho seu padrão
		services.WithHasher(hasher),
		services.WithPublisher(publisher),
	)

	fruitService := services.NewFruitService(
		services.WithFruitRepo(fruitRepo),
		services.WithFruitCache(fruitCache),
		services.WithFruitListTTL(30*time.Second),
	)
	log.Debug("api_services_initialized")

	// -------------------------
	// HTTP handlers + middleware
	// -------------------------
	log.Info("api_init_http_handlers")
	authHandler := handlers.NewAuthHandler(authService)
	usersHandler := handlers.NewUsersHandler(userService)
	fruitHandler := handlers.NewFruitHandler(fruitService)

	jwtAuth := middleware.NewJWTAuth(jwtSecret)

	log.Info("api_init_router")
	loggingMiddleware := logger.NewLoggingMiddleware(httpapi.NewRouter(authHandler, usersHandler, fruitHandler, jwtAuth))
	log.Debug("api_router_initialized")

	log.Info("api_server_starting", slog.String("port", port))
	if err := http.ListenAndServe(":"+port, loggingMiddleware); err != nil {
		log.Error("api_server_error", slog.String("error", err.Error()))
		return
	}
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		logger.Logger().Error("missing_required_env", slog.String("key", k))
		os.Exit(1)
	}
	return v
}

func getEnv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func getEnvDuration(k string, fallback time.Duration) time.Duration {
	v := os.Getenv(k)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		logger.Logger().Error("invalid_duration_env", slog.String("key", k), slog.String("error", err.Error()))
		os.Exit(1)
	}
	return d
}
