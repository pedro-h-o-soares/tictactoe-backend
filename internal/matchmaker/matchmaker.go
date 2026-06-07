package matchmaker

import (
	"context"
	"log"
	"time"

	"github.com/pedro/tictactoe/internal/types"
)

type SessionProvider interface {
	LookupByString(id string) *types.Session
}

type Matchmaker struct {
	queue      QueueInterface
	sessionMgr SessionProvider
}

func NewMatchmaker(q QueueInterface) *Matchmaker {
	return &Matchmaker{
		queue: q,
	}
}

func (m *Matchmaker) Start(ctx context.Context, onMatch func(playerX, playerO *types.Session)) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.poll(ctx, onMatch)
		}
	}
}

func (m *Matchmaker) poll(ctx context.Context, onMatch func(playerX, playerO *types.Session)) {
	u1, u2, err := m.queue.Dequeue(ctx)
	if err != nil {
		log.Printf("matchmaker dequeue error: %v", err)
		return
	}
	if u1 == "" || u2 == "" {
		return
	}

	if onMatch != nil && m.sessionMgr != nil {
		s1 := m.sessionMgr.LookupByString(u1)
		s2 := m.sessionMgr.LookupByString(u2)
		if s1 != nil && s2 != nil {
			onMatch(s1, s2)
		}
	}
}

func (m *Matchmaker) Enqueue(ctx context.Context, s *types.Session) error {
	return m.queue.Enqueue(ctx, s.UserID.String(), time.Now())
}

func (m *Matchmaker) Remove(ctx context.Context, userID string) error {
	return m.queue.Remove(ctx, userID)
}

func (m *Matchmaker) Position(ctx context.Context, userID string) (int, error) {
	return m.queue.Position(ctx, userID)
}

func (m *Matchmaker) SetSessionManager(sm SessionProvider) {
	m.sessionMgr = sm
}
