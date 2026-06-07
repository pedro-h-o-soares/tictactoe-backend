package game

import (
	"sync"
	"time"

	"github.com/pedro/tictactoe/internal/types"
)

type MatchRegistry struct {
	mu      sync.RWMutex
	matches map[string]*MatchState
}

func NewMatchRegistry() *MatchRegistry {
	return &MatchRegistry{
		matches: make(map[string]*MatchState),
	}
}

func (r *MatchRegistry) Add(state *MatchState) {
	r.mu.Lock()
	r.matches[state.MatchID] = state
	r.mu.Unlock()
}

func (r *MatchRegistry) Get(matchID string) *MatchState {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.matches[matchID]
}

func (r *MatchRegistry) Remove(matchID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if state, ok := r.matches[matchID]; ok {
		state.cleanupMatch()
		delete(r.matches, matchID)
	}
}

func (r *MatchRegistry) FindByPlayer(userID string) *MatchState {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, state := range r.matches {
		if state.PlayerX.UserID.String() == userID || state.PlayerO.UserID.String() == userID {
			return state
		}
	}
	return nil
}

func (r *MatchRegistry) CleanupCompleted() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, state := range r.matches {
		if state.Status == types.StatusCompleted {
			state.cleanupMatch()
			delete(r.matches, id)
		}
	}
}

func WaitForCleanup(state *MatchState, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		state.cleanupMatch()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
