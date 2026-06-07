package session

import "github.com/pedro/tictactoe/internal/types"

func IncrementWin(s *types.Session) {
	s.Stats.Wins++
	DefaultUserStore.Save(s.UserID, s.Username, s.MatchID, s.Stats)
}

func IncrementLoss(s *types.Session) {
	s.Stats.Losses++
	DefaultUserStore.Save(s.UserID, s.Username, s.MatchID, s.Stats)
}

func IncrementDraw(s *types.Session) {
	s.Stats.Draws++
	DefaultUserStore.Save(s.UserID, s.Username, s.MatchID, s.Stats)
}
