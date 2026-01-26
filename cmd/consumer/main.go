package main

import (
	"context"
	"database/sql"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"

	"fruit-store-api/internal/logger"
)

func main() {
	// Initialize structured logger
	logger.Init("info")
	log := logger.Logger()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	redisAddr := mustEnv("REDIS_ADDR")
	stream := getEnv("USER_CREATED_STREAM", "stream:user.created")
	streamDLQ := getEnv("USER_CREATED_DLQ", "stream:user.created:dlq")
	group := getEnv("USER_CREATED_GROUP", "group:user-audit")
	consumerName := getEnv("USER_CREATED_CONSUMER", "consumer-1")
	startID := getEnv("STREAM_START_ID", "$") // "$" = novas apenas, "0" = replay tudo
	auditDSN := mustEnv("AUDIT_DB_DSN")

	// Redis
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Error("consumer_init_redis_ping_failed", slog.String("addr", redisAddr), slog.String("error", err.Error()))
		return
	}
	logger.Info(ctx, "consumer_connected_to_redis", logger.String("addr", redisAddr))

	// Postgres (consumer DB)
	db, err := sql.Open("postgres", auditDSN)
	if err != nil {
		log.Error("consumer_init_db_open_failed", slog.String("error", err.Error()))
		return
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Error("consumer_init_db_ping_failed", slog.String("error", err.Error()))
		return
	}
	logger.Info(ctx, "consumer_connected_to_postgres")

	// Create consumer group
	if err := ensureGroup(ctx, rdb, stream, group, startID); err != nil {
		log.Error("consumer_ensure_group_failed", slog.String("error", err.Error()))
		return
	}

	logger.Info(ctx, "consumer_started", logger.String("stream", stream), logger.String("group", group), logger.String("consumer", consumerName), logger.String("start_id", startID))

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "consumer_shutting_down")
			return
		default:
		}

		res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    group,
			Consumer: consumerName,
			Streams:  []string{stream, ">"},
			Count:    10,
			Block:    5 * time.Second,
		}).Result()

		if err != nil {
			if err == redis.Nil {
				continue
			}
			if ctx.Err() != nil {
				return
			}
			logger.Debug(ctx, "consumer_xreadgroup_error", logger.Any("error", err))
			continue
		}

		for _, s := range res {
			for _, msg := range s.Messages {
				// Gerar request_id para rastreamento da mensagem
				msgCtx := logger.WithRequestID(ctx, uuid.New().String())

				logger.Debug(msgCtx, "consumer_message_received", logger.String("msg_id", msg.ID), logger.Any("values", msg.Values))

				userID, _ := msg.Values["user_id"].(string)
				username, _ := msg.Values["username"].(string)
				role, _ := msg.Values["role"].(string)

				if userID == "" || username == "" || role == "" {
					logger.Warn(msgCtx, "consumer_invalid_message", logger.String("msg_id", msg.ID), logger.String("reason", "missing_fields"))
					// Move to DLQ instead of just leaving pending
					if err := sendToDLQ(msgCtx, rdb, streamDLQ, msg.ID, msg.Values, "invalid_fields"); err != nil {
						logger.Error(msgCtx, "consumer_send_to_dlq_failed", logger.String("msg_id", msg.ID), logger.Any("error", err))
					}
					if err := rdb.XAck(msgCtx, stream, group, msg.ID).Err(); err != nil {
						logger.Error(msgCtx, "consumer_xack_failed", logger.String("msg_id", msg.ID), logger.Any("error", err))
					}
					continue
				}

				logger.Debug(msgCtx, "consumer_processing_message", logger.String("msg_id", msg.ID), logger.String("user_id", userID), logger.String("username", username))

				// Persist first (idempotent)
				if err := upsertUserAudit(msgCtx, db, userID, username, role); err != nil {
					logger.Error(msgCtx, "consumer_db_upsert_failed", logger.String("msg_id", msg.ID), logger.String("user_id", userID), logger.Any("error", err))
					// Move to DLQ after max retries (in production, implement retry counter)
					if err := sendToDLQ(msgCtx, rdb, streamDLQ, msg.ID, msg.Values, "db_error: "+err.Error()); err != nil {
						logger.Error(msgCtx, "consumer_send_to_dlq_failed", logger.String("msg_id", msg.ID), logger.Any("error", err))
					}
					if err := rdb.XAck(msgCtx, stream, group, msg.ID).Err(); err != nil {
						logger.Error(msgCtx, "consumer_xack_failed", logger.String("msg_id", msg.ID), logger.Any("error", err))
					}
					continue
				}

				logger.Debug(msgCtx, "consumer_db_upsert_success", logger.String("msg_id", msg.ID), logger.String("user_id", userID))

				// ACK only after successful persist
				if err := rdb.XAck(msgCtx, stream, group, msg.ID).Err(); err != nil {
					logger.Error(msgCtx, "consumer_xack_failed", logger.String("msg_id", msg.ID), logger.Any("error", err))
				} else {
					logger.Info(msgCtx, "consumer_message_processed", logger.String("msg_id", msg.ID), logger.String("user_id", userID), logger.String("username", username))
				}
			}
		}
	}
}

func ensureGroup(ctx context.Context, rdb *redis.Client, stream, group, startID string) error {
	// startID pode ser:
	// "$" = começa do fim (só novas mensagens após o consumer iniciar)
	// "0" = replays histórico completo desde o início
	// Definido via STREAM_START_ID env var
	log := logger.Logger()

	err := rdb.XGroupCreateMkStream(ctx, stream, group, startID).Err()
	if err == nil {
		log.Info("consumer_group_created", slog.String("group", group), slog.String("startID", startID))
		return nil
	}
	if err != nil && strings.Contains(err.Error(), "BUSYGROUP") {
		log.Debug("consumer_group_already_exists", slog.String("group", group))
		return nil
	}
	log.Error("consumer_ensure_group_failed", slog.String("error", err.Error()))
	return err
}

func upsertUserAudit(ctx context.Context, db *sql.DB, id, username, role string) error {
	logger.Debug(ctx, "consumer_upserting_user_audit", logger.String("user_id", id), logger.String("username", username), logger.String("role", role))

	_, err := db.ExecContext(ctx, `
		INSERT INTO user_audit (id, username, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET
		  username = EXCLUDED.username,
		  role = EXCLUDED.role
	`, id, username, role)

	if err != nil {
		logger.Error(ctx, "consumer_upsert_error", logger.String("user_id", id), logger.Any("error", err))
		return err
	}

	logger.Debug(ctx, "consumer_user_audit_upserted", logger.String("user_id", id))
	return nil
}

func sendToDLQ(ctx context.Context, rdb *redis.Client, dlqStream, msgID string, values map[string]any, reason string) error {
	logger.Debug(ctx, "consumer_sending_to_dlq", logger.String("msg_id", msgID), logger.String("reason", reason), logger.String("dlq_stream", dlqStream))

	dlqValues := make(map[string]any)
	for k, v := range values {
		dlqValues[k] = v
	}
	dlqValues["original_msg_id"] = msgID
	dlqValues["failed_reason"] = reason
	dlqValues["failed_at"] = time.Now().UTC().Format(time.RFC3339Nano)

	_, err := rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: dlqStream,
		Values: dlqValues,
	}).Result()

	if err != nil {
		logger.Error(ctx, "consumer_send_to_dlq_error", logger.String("msg_id", msgID), logger.Any("error", err))
		return err
	}

	logger.Debug(ctx, "consumer_sent_to_dlq", logger.String("msg_id", msgID), logger.String("dlq_stream", dlqStream))
	return nil
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing required env: %s", k)
	}
	return v
}

func getEnv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
