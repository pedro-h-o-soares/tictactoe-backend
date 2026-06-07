package game

import (
	"time"

	"github.com/pedro/tictactoe/internal/types"
)

type MatchState struct {
	MatchID          string
	Board            types.Board
	PlayerX          *types.Session
	PlayerO          *types.Session
	CurrentTurn      types.Mark
	Status           types.MatchStatus
	WinningCells     [][2]int
	MoveTimeoutSec   int
	TimeoutTimer     *time.Timer
	CountdownTicker  *time.Ticker
	ReconnectTimer   *time.Timer
	Spectators       []*types.SpectatorConn
	EventCh          chan types.MatchEvent
	RematchResponses map[*types.Session]bool
	RematchTimer     *time.Timer
	SavedRemaining   int
}
