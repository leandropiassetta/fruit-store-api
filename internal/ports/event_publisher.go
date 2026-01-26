package ports

import "context"

type EventPublisher interface {
	PublishUserCreated(ctx context.Context, userID, username, role string) error
}
