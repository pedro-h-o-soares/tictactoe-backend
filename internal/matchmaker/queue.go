package matchmaker

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const queueKey = "matchmaking:queue"

type Queue struct {
	rdb *redis.Client
}

func NewQueue(rdb *redis.Client) *Queue {
	return &Queue{rdb: rdb}
}

func (q *Queue) Enqueue(ctx context.Context, userID string, timestamp time.Time) error {
	return q.rdb.ZAdd(ctx, queueKey, redis.Z{
		Score:  float64(timestamp.UnixMilli()),
		Member: userID,
	}).Err()
}

func (q *Queue) Dequeue(ctx context.Context) (userID1, userID2 string, err error) {
	res, err := q.rdb.ZPopMin(ctx, queueKey, 2).Result()
	if err != nil {
		return "", "", err
	}
	if len(res) < 2 {
		if len(res) == 1 {
			q.rdb.ZAdd(ctx, queueKey, res[0])
		}
		return "", "", nil
	}
	return res[0].Member.(string), res[1].Member.(string), nil
}

func (q *Queue) Remove(ctx context.Context, userID string) error {
	return q.rdb.ZRem(ctx, queueKey, userID).Err()
}

func (q *Queue) Position(ctx context.Context, userID string) (int, error) {
	rank, err := q.rdb.ZRank(ctx, queueKey, userID).Result()
	if err != nil {
		return -1, err
	}
	return int(rank) + 1, nil
}

func (q *Queue) Len(ctx context.Context) (int64, error) {
	return q.rdb.ZCard(ctx, queueKey).Result()
}
