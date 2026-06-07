package game

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pedro/tictactoe/internal/types"
)

func TestMatchRegistry(t *testing.T) {
	reg := NewMatchRegistry()
	s1 := &types.Session{UserID: uuid.New(), Outbound: make(chan []byte, 64), Done: make(chan struct{})}
	s2 := &types.Session{UserID: uuid.New(), Outbound: make(chan []byte, 64), Done: make(chan struct{})}

	state := NewMatch(s1, s2)
	reg.Add(state)

	found := reg.Get(state.MatchID)
	if found == nil {
		t.Fatal("expected to find match")
	}

	foundByPlayer := reg.FindByPlayer(s1.UserID.String())
	if foundByPlayer == nil {
		t.Fatal("expected to find match by player")
	}

	reg.Remove(state.MatchID)
	found = reg.Get(state.MatchID)
	if found != nil {
		t.Error("expected match to be removed")
	}
}

func TestCleanupOnMatchEnd(t *testing.T) {
	s1 := &types.Session{
		UserID:   uuid.New(),
		Outbound: make(chan []byte, 64),
		Done:     make(chan struct{}),
	}
	s2 := &types.Session{
		UserID:   uuid.New(),
		Outbound: make(chan []byte, 64),
		Done:     make(chan struct{}),
	}

	state := NewMatch(s1, s2)

	done := make(chan bool)
	go func() {
		done <- WaitForCleanup(state, 3*time.Second)
	}()

	select {
	case ok := <-done:
		if !ok {
			t.Error("cleanup did not complete within timeout")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cleanup timed out")
	}
}
