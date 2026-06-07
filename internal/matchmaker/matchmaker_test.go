package matchmaker

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newTestRedis(t *testing.T) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis not available: %v", err)
	}
	rdb.FlushDB(ctx)
	t.Cleanup(func() {
		rdb.FlushDB(ctx)
		rdb.Close()
	})
	return rdb
}

func TestMatchmakerQueue(t *testing.T) {
	rdb := newTestRedis(t)
	ctx := context.Background()
	q := NewQueue(rdb)

	err := q.Enqueue(ctx, "user1", time.Now())
	if err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}

	err = q.Enqueue(ctx, "user2", time.Now().Add(100*time.Millisecond))
	if err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}

	u1, u2, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}

	if u1 != "user1" {
		t.Errorf("expected user1 first, got %s", u1)
	}
	if u2 != "user2" {
		t.Errorf("expected user2 second, got %s", u2)
	}
}

func TestMatchmakerPosition(t *testing.T) {
	rdb := newTestRedis(t)
	ctx := context.Background()
	q := NewQueue(rdb)

	q.Enqueue(ctx, "user1", time.Now())
	q.Enqueue(ctx, "user2", time.Now().Add(100*time.Millisecond))
	q.Enqueue(ctx, "user3", time.Now().Add(200*time.Millisecond))

	pos, err := q.Position(ctx, "user2")
	if err != nil {
		t.Fatalf("Position failed: %v", err)
	}
	if pos != 2 {
		t.Errorf("expected position 2, got %d", pos)
	}

	pos, err = q.Position(ctx, "user3")
	if err != nil {
		t.Fatalf("Position failed: %v", err)
	}
	if pos != 3 {
		t.Errorf("expected position 3, got %d", pos)
	}
}

func TestMatchmakerRemove(t *testing.T) {
	rdb := newTestRedis(t)
	ctx := context.Background()
	q := NewQueue(rdb)

	q.Enqueue(ctx, "user1", time.Now())
	q.Enqueue(ctx, "user2", time.Now().Add(100*time.Millisecond))

	// Check queue has 2 users
	pos, err := q.Position(ctx, "user2")
	if err != nil {
		t.Fatalf("Position failed: %v", err)
	}
	if pos != 2 {
		t.Errorf("expected position 2 for user2, got %d", pos)
	}

	// Remove user1
	err = q.Remove(ctx, "user1")
	if err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	// user2 should now be at position 1
	pos, err = q.Position(ctx, "user2")
	if err != nil {
		t.Fatalf("Position after remove failed: %v", err)
	}
	if pos != 1 {
		t.Errorf("expected position 1 for user2 after removing user1, got %d", pos)
	}

	// Dequeue requires 2 users, so should return empty (only user2 left)
	u1, u2, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}
	if u1 != "" || u2 != "" {
		t.Errorf("expected empty dequeue with only 1 user, got (%s, %s)", u1, u2)
	}

	// user2 should have been re-added by Dequeue
	pos, err = q.Position(ctx, "user2")
	if err != nil {
		t.Fatalf("Position after dequeue failed: %v", err)
	}
	if pos != 1 {
		t.Errorf("expected position 1 for user2 after dequeue, got %d", pos)
	}

	// Now enqueue a new user to pair with user2
	q.Enqueue(ctx, "user3", time.Now().Add(200*time.Millisecond))
	u1, u2, err = q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}
	if u1 == "" || u2 == "" {
		t.Errorf("expected two users after adding user3, got (%s, %s)", u1, u2)
	}
}

func TestMatchmakerIntegration(t *testing.T) {
	rdb := newTestRedis(t)
	ctx := context.Background()
	q := NewQueue(rdb)

	q.Enqueue(ctx, "player_a", time.Now())
	time.Sleep(10 * time.Millisecond)
	q.Enqueue(ctx, "player_b", time.Now())

	u1, u2, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}
	if u1 == "" || u2 == "" {
		t.Fatal("expected two players to be dequeued")
	}

	if u1 != "player_a" {
		t.Errorf("expected player_a first, got %s", u1)
	}
	if u2 != "player_b" {
		t.Errorf("expected player_b second, got %s", u2)
	}
}
