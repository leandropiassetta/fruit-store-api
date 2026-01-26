package events

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStreamsPublisher struct {
	rdb    *redis.Client
	stream string
}

func NewRedisStreamsPublisher(rdb *redis.Client, stream string) *RedisStreamsPublisher {
	return &RedisStreamsPublisher{rdb: rdb, stream: stream}
}

func (p *RedisStreamsPublisher) PublishUserCreated(ctx context.Context, userID, username, role string) error {
	_, err := p.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: p.stream,
		Values: map[string]any{
			"event":      "user.created",
			"user_id":    userID,
			"username":   username,
			"role":       role,
			"created_at": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}).Result()
	return err
}
