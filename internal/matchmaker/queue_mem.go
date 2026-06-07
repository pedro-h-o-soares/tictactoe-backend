package matchmaker

import (
	"context"
	"sort"
	"sync"
	"time"
)

type memEntry struct {
	userID    string
	timestamp time.Time
}

type MemQueue struct {
	mu sync.Mutex
	q  []memEntry
}

func NewMemQueue() *MemQueue {
	return &MemQueue{}
}

func (m *MemQueue) Enqueue(_ context.Context, userID string, timestamp time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.q = append(m.q, memEntry{userID: userID, timestamp: timestamp})
	sort.Slice(m.q, func(i, j int) bool {
		return m.q[i].timestamp.Before(m.q[j].timestamp)
	})
	return nil
}

func (m *MemQueue) Dequeue(_ context.Context) (userID1, userID2 string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.q) < 2 {
		return "", "", nil
	}
	u1 := m.q[0].userID
	u2 := m.q[1].userID
	m.q = m.q[2:]
	return u1, u2, nil
}

func (m *MemQueue) Remove(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, e := range m.q {
		if e.userID == userID {
			m.q = append(m.q[:i], m.q[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *MemQueue) Position(_ context.Context, userID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, e := range m.q {
		if e.userID == userID {
			return i + 1, nil
		}
	}
	return -1, nil
}

func (m *MemQueue) Len(_ context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.q)), nil
}
