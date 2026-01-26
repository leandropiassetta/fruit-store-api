package events

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStreamsPublisher struct {
	rdb          *redis.Client
	stream       string
	maxLenApprox int64
}

const (
	defaultStreamName = "stream:user.created"
	defaultMaxLen     = int64(1000)
)

// PublisherOpt is a functional option for RedisStreamsPublisher configuration
type PublisherOpt func(*RedisStreamsPublisher)

// WithStreamName sets the Redis stream name
func WithStreamName(name string) PublisherOpt {
	return func(p *RedisStreamsPublisher) {
		p.stream = name
	}
}

// WithMaxLenApprox sets the maximum approximate length of the stream
// (helps limit memory usage in production)
func WithMaxLenApprox(maxLen int64) PublisherOpt {
	return func(p *RedisStreamsPublisher) {
		p.maxLenApprox = maxLen
	}
}

// NewRedisStreamsPublisher creates a new Redis Streams publisher with optional configuration
func NewRedisStreamsPublisher(rdb *redis.Client, opts ...PublisherOpt) *RedisStreamsPublisher {
	pub := &RedisStreamsPublisher{
		rdb:          rdb,
		stream:       defaultStreamName,
		maxLenApprox: defaultMaxLen,
	}

	for _, opt := range opts {
		opt(pub)
	}

	return pub
}

func (p *RedisStreamsPublisher) PublishUserCreated(ctx context.Context, userID, username, role string) error {
	_, err := p.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: p.stream,
		Approx: true,
		MaxLen: p.maxLenApprox,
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
