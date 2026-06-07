package session

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pedro/tictactoe/internal/types"
)

type userEntry struct {
	Username  string
	MatchID   string
	Stats     types.SessionStats
	ExpiresAt time.Time
}

type UserStore struct {
	mu   sync.Mutex
	data map[uuid.UUID]userEntry
}

func NewUserStore() *UserStore {
	s := &UserStore{
		data: make(map[uuid.UUID]userEntry),
	}
	go s.cleanupLoop()
	return s
}

func (s *UserStore) Save(id uuid.UUID, username, matchID string, stats types.SessionStats) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[id] = userEntry{
		Username:  username,
		MatchID:   matchID,
		Stats:     stats,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}
}

func (s *UserStore) Load(id uuid.UUID) (string, string, types.SessionStats, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.data[id]
	if !ok {
		return "", "", types.SessionStats{}, false
	}
	if time.Now().After(entry.ExpiresAt) {
		delete(s.data, id)
		return "", "", types.SessionStats{}, false
	}
	return entry.Username, entry.MatchID, entry.Stats, true
}

func (s *UserStore) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for id, entry := range s.data {
			if now.After(entry.ExpiresAt) {
				delete(s.data, id)
			}
		}
		s.mu.Unlock()
	}
}

var DefaultUserStore = NewUserStore()
