package game

import (
	"errors"

	"github.com/pedro/tictactoe/internal/types"
)

var (
	ErrWrongTurn     = errors.New("not your turn")
	ErrGameOver      = errors.New("game is already over")
	ErrNotInMatch    = errors.New("session is not in a match")
)

func ValidateMove(state *MatchState, session *types.Session, row, col int) error {
	if state.Status == types.StatusCompleted || state.Status == types.StatusPostMatch {
		return ErrGameOver
	}

	var playerMark types.Mark
	if session == state.PlayerX {
		playerMark = types.MarkX
	} else if session == state.PlayerO {
		playerMark = types.MarkO
	} else {
		return ErrNotInMatch
	}

	if playerMark != state.CurrentTurn {
		return ErrWrongTurn
	}

	if row < 0 || row > 2 || col < 0 || col > 2 {
		return errors.New("cell out of bounds")
	}

	if state.Board[row][col] != types.MarkEmpty {
		return ErrCellOccupied
	}

	return nil
}
