package game

import (
	"testing"

	"github.com/pedro/tictactoe/internal/types"
	"github.com/google/uuid"
	"pgregory.net/rapid"
)

func TestValidateMove(t *testing.T) {
	playerX := &types.Session{UserID: uuid.New(), Username: "alice"}
	playerO := &types.Session{UserID: uuid.New(), Username: "bob"}

	state := &MatchState{
		Board:       NewBoard(),
		PlayerX:    playerX,
		PlayerO:    playerO,
		CurrentTurn: types.MarkX,
		Status:     types.StatusActive,
		EventCh:    make(chan types.MatchEvent, 32),
	}

	t.Run("valid move", func(t *testing.T) {
		err := ValidateMove(state, playerX, 0, 0)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("wrong turn", func(t *testing.T) {
		err := ValidateMove(state, playerO, 0, 0)
		if err != ErrWrongTurn {
			t.Errorf("expected ErrWrongTurn, got %v", err)
		}
	})

	t.Run("occupied cell", func(t *testing.T) {
		state.CurrentTurn = types.MarkO
		state.Board[0][0] = types.MarkX
		err := ValidateMove(state, playerO, 0, 0)
		if err != ErrCellOccupied {
			t.Errorf("expected ErrCellOccupied, got %v", err)
		}
	})

	t.Run("game over", func(t *testing.T) {
		state.Status = types.StatusCompleted
		err := ValidateMove(state, playerX, 1, 1)
		if err != ErrGameOver {
			t.Errorf("expected ErrGameOver, got %v", err)
		}
		state.Status = types.StatusActive
	})

	t.Run("not in match", func(t *testing.T) {
		stranger := &types.Session{UserID: uuid.New()}
		err := ValidateMove(state, stranger, 0, 0)
		if err != ErrNotInMatch {
			t.Errorf("expected ErrNotInMatch, got %v", err)
		}
	})
}

func TestProperty_TurnEnforcement(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		playerX := &types.Session{UserID: uuid.New()}
		playerO := &types.Session{UserID: uuid.New()}

		state := &MatchState{
			Board:       generateBoard(t),
			PlayerX:    playerX,
			PlayerO:    playerO,
			Status:     types.StatusActive,
			EventCh:    make(chan types.MatchEvent, 32),
		}

		state.CurrentTurn = types.Mark(rapid.SampledFrom([]string{"X", "O"}).Draw(t, "turn"))

		row := rapid.IntRange(0, 2).Draw(t, "row")
		col := rapid.IntRange(0, 2).Draw(t, "col")

		var wrongPlayer *types.Session
		if state.CurrentTurn == types.MarkX {
			wrongPlayer = playerO
		} else {
			wrongPlayer = playerX
		}

		state.Board[row][col] = types.MarkEmpty

		err := ValidateMove(state, wrongPlayer, row, col)
		if err != ErrWrongTurn {
			t.Errorf("expected ErrWrongTurn for wrong player, got %v", err)
		}

		if state.Board[row][col] != types.MarkEmpty {
			t.Error("board was modified when move should have been rejected")
		}
	})
}

func TestProperty_CompletedMatchRejectsMoves(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		playerX := &types.Session{UserID: uuid.New()}
		playerO := &types.Session{UserID: uuid.New()}

		state := &MatchState{
			Board:       generateBoard(t),
			PlayerX:    playerX,
			PlayerO:    playerO,
			CurrentTurn: types.MarkX,
			Status:     types.StatusCompleted,
			EventCh:    make(chan types.MatchEvent, 32),
		}

		row := rapid.IntRange(0, 2).Draw(t, "row")
		col := rapid.IntRange(0, 2).Draw(t, "col")

		player := rapid.SampledFrom([]*types.Session{playerX, playerO}).Draw(t, "player")
		err := ValidateMove(state, player, row, col)
		if err != ErrGameOver {
			t.Errorf("expected ErrGameOver for completed match, got %v", err)
		}
	})
}
