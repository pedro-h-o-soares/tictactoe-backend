package matchmaker

import (
	"context"
	"time"
)

type QueueInterface interface {
	Enqueue(ctx context.Context, userID string, timestamp time.Time) error
	Dequeue(ctx context.Context) (userID1, userID2 string, err error)
	Remove(ctx context.Context, userID string) error
	Position(ctx context.Context, userID string) (int, error)
}
