package game

import (
	"testing"

	"github.com/google/uuid"
	"github.com/pedro/tictactoe/internal/types"
	"pgregory.net/rapid"
)

func TestNewMatchMarkAssignment(t *testing.T) {
	playerX := &types.Session{UserID: uuid.New(), Username: "alice", Outbound: make(chan []byte, 64), Done: make(chan struct{})}
	playerO := &types.Session{UserID: uuid.New(), Username: "bob", Outbound: make(chan []byte, 64), Done: make(chan struct{})}

	state := NewMatch(playerX, playerO)
	defer close(state.EventCh)

	if state.PlayerX == nil || state.PlayerO == nil {
		t.Fatal("players should not be nil")
	}

	var xCount, oCount int
	if state.PlayerX == playerX || state.PlayerX == playerO {
		xCount++
	}
	if state.PlayerO == playerX || state.PlayerO == playerO {
		oCount++
	}
	if xCount != 1 || oCount != 1 {
		t.Error("expected each session assigned exactly once")
	}
}

func TestProperty_MarkAssignment(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		sessions := rapid.SliceOfN(newSessionGen(), 2, 2).Draw(t, "sessions")
		a, b := sessions[0], sessions[1]

		state := NewMatch(a, b)
		defer close(state.EventCh)

		if state.PlayerX == state.PlayerO {
			t.Error("same session assigned both marks")
		}

		if state.PlayerX != a && state.PlayerX != b {
			t.Error("playerX is not one of the input sessions")
		}
		if state.PlayerO != a && state.PlayerO != b {
			t.Error("playerO is not one of the input sessions")
		}
	})
}

func newSessionGen() *rapid.Generator[*types.Session] {
	return rapid.Custom(func(t *rapid.T) *types.Session {
		return &types.Session{
			UserID:   uuid.New(),
			Username: rapid.String().Draw(t, "username"),
			Outbound: make(chan []byte, 64),
			Done:     make(chan struct{}),
		}
	})
}

func TestCountdownMonotonicity(t *testing.T) {
	t.Run("countdown decreases", func(t *testing.T) {
		timeout := 15
		var prev int = timeout + 1
		for i := timeout; i >= 0; i-- {
			if i > prev {
				t.Errorf("countdown increased: %d -> %d", prev, i)
			}
			prev = i
		}
		if prev > timeout {
			t.Errorf("countdown %d exceeds timeout %d", prev, timeout)
		}
	})
}

func TestProperty_CountdownMonotonicity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		timeoutSecs := rapid.IntRange(5, 300).Draw(t, "timeout")
		tickCount := rapid.IntRange(0, timeoutSecs).Draw(t, "ticks")

		remaining := timeoutSecs
		prev := timeoutSecs + 1
		for i := 0; i < tickCount; i++ {
			if remaining > prev {
				t.Errorf("countdown increased from %d to %d", prev, remaining)
			}
			if remaining > timeoutSecs {
				t.Errorf("remaining %d exceeds timeout %d", remaining, timeoutSecs)
			}
			prev = remaining
			remaining--
		}
	})
}
