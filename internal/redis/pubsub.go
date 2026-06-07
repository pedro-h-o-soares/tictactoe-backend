package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type PubSub struct {
	rdb *redis.Client
}

func NewPubSub(rdb *redis.Client) *PubSub {
	return &PubSub{rdb: rdb}
}

func (ps *PubSub) Publish(ctx context.Context, matchID string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return ps.rdb.Publish(ctx, "match:"+matchID, data).Err()
}

func (ps *PubSub) Subscribe(ctx context.Context, matchID string, handler func([]byte)) {
	pubsub := ps.rdb.Subscribe(ctx, "match:"+matchID)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			handler([]byte(msg.Payload))
		}
	}
}

func RefreshInstanceKey(ctx context.Context, rdb *redis.Client, userID, instanceID string) {
	rdb.Set(ctx, "session:"+userID+":instance", instanceID, 35*time.Second)
}
