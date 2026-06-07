package session

import (
	"sync"

	"github.com/google/uuid"
	"github.com/pedro/tictactoe/internal/types"
)

type Manager struct {
	mu       sync.RWMutex
	sessions map[uuid.UUID]*types.Session
}

func NewManager() *Manager {
	return &Manager{
		sessions: make(map[uuid.UUID]*types.Session),
	}
}

func (m *Manager) NewSession() *types.Session {
	s := &types.Session{
		UserID:   uuid.New(),
		Stats:    types.SessionStats{},
		Outbound: make(chan []byte, 64),
		Done:     make(chan struct{}),
	}
	m.mu.Lock()
	m.sessions[s.UserID] = s
	m.mu.Unlock()
	return s
}

func (m *Manager) Register(s *types.Session) {
	m.mu.Lock()
	m.sessions[s.UserID] = s
	m.mu.Unlock()
}

func (m *Manager) Lookup(id uuid.UUID) *types.Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sessions[id]
}

func (m *Manager) LookupByString(id string) *types.Session {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil
	}
	return m.Lookup(uid)
}

func (m *Manager) Remove(id uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok {
		DefaultUserStore.Save(s.UserID, s.Username, s.MatchID, s.Stats)
		close(s.Done)
		delete(m.sessions, id)
	}
}

func (m *Manager) MarkReconnecting(id uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok {
		s.Reconnecting = true
	}
}
