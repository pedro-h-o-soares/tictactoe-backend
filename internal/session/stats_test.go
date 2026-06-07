package session

import (
	"testing"

	"github.com/pedro/tictactoe/internal/types"
	"pgregory.net/rapid"
)

func TestProperty_SessionStatsAccumulation(t *testing.T) {
	type outcome int
	const (
		win outcome = iota
		loss
		draw
		forfeit
	)

	rapid.Check(t, func(t *rapid.T) {
		s := &types.Session{Stats: types.SessionStats{}}

		outcomes := rapid.SliceOf(
			rapid.SampledFrom([]outcome{win, loss, draw, forfeit}),
		).Draw(t, "outcomes")

		wins, losses, draws := 0, 0, 0
		for _, o := range outcomes {
			switch o {
			case win:
				IncrementWin(s)
				wins++
			case loss:
				IncrementLoss(s)
				losses++
			case draw:
				IncrementDraw(s)
				draws++
			case forfeit:
				IncrementLoss(s)
				losses++
			}
		}

		if s.Stats.Wins != wins {
			t.Errorf("wins: got %d, want %d", s.Stats.Wins, wins)
		}
		if s.Stats.Losses != losses {
			t.Errorf("losses: got %d, want %d", s.Stats.Losses, losses)
		}
		if s.Stats.Draws != draws {
			t.Errorf("draws: got %d, want %d", s.Stats.Draws, draws)
		}
	})
}
