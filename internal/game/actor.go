package game

import (
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/pedro/tictactoe/internal/session"
	"github.com/pedro/tictactoe/internal/types"
	"github.com/pedro/tictactoe/internal/ws"
)

var moveTimeoutSecs = 15
var reconnectWindowSecs = 10
var rematchDeadlineSecs = 30

type BoardUpdate struct {
	Type     string          `json:"type"`
	Board    [][]string      `json:"board"`
	Turn     string          `json:"turn"`
	LastMove *ws.LastMoveInfo `json:"last_move,omitempty"`
}

func BoardToGrid(b types.Board) [][]string {
	grid := make([][]string, 3)
	for r := 0; r < 3; r++ {
		grid[r] = make([]string, 3)
		for c := 0; c < 3; c++ {
			grid[r][c] = string(b[r][c])
		}
	}
	return grid
}

func NewMatch(playerX, playerO *types.Session) *MatchState {
	id := uuid.New().String()

	if rand.Intn(2) == 0 {
		playerX, playerO = playerO, playerX
	}

	state := &MatchState{
		MatchID:          id,
		Board:            types.Board{},
		PlayerX:          playerX,
		PlayerO:          playerO,
		CurrentTurn:      types.MarkX,
		Status:           types.StatusActive,
		MoveTimeoutSec:   moveTimeoutSecs,
		EventCh:          make(chan types.MatchEvent, 32),
		Spectators:       make([]*types.SpectatorConn, 0),
		RematchResponses: make(map[*types.Session]bool),
	}

	playerX.MatchID = id
	playerO.MatchID = id

	sendMatchStart(playerX, state, types.MarkX)
	sendMatchStart(playerO, state, types.MarkO)

	go state.runMatchActor()

	state.startTimeout()

	return state
}

func sendMatchStart(s *types.Session, state *MatchState, mark types.Mark) {
	opponent := state.PlayerO
	if mark == types.MarkO {
		opponent = state.PlayerX
	}
	ws.SendJSON(s.Outbound, ws.MatchStartMessage{
		Type:             "match_start",
		MatchID:          state.MatchID,
		YourMark:         string(mark),
		OpponentUsername: opponent.Username,
		MoveTimeoutSecs:  state.MoveTimeoutSec,
	})
}

func (state *MatchState) startTimeout() {
	if state.TimeoutTimer != nil {
		state.TimeoutTimer.Stop()
	}
	if state.CountdownTicker != nil {
		state.CountdownTicker.Stop()
	}

	state.SavedRemaining = state.MoveTimeoutSec
	state.TimeoutTimer = time.AfterFunc(time.Duration(state.MoveTimeoutSec)*time.Second, func() {
		state.EventCh <- types.MatchEvent{Kind: types.EventTimeout}
	})

	ticker := time.NewTicker(1 * time.Second)
	state.CountdownTicker = ticker
	go func() {
		remaining := state.MoveTimeoutSec
		for range ticker.C {
			remaining--
			if remaining < 0 {
				return
			}
			state.broadcastCountdown(remaining)
		}
	}()
}

func (state *MatchState) stopTimeout() {
	if state.TimeoutTimer != nil {
		state.TimeoutTimer.Stop()
	}
	if state.CountdownTicker != nil {
		state.CountdownTicker.Stop()
	}
}

func (state *MatchState) broadcastCountdown(remaining int) {
	msg := ws.CountdownMessage{
		Type:          "countdown",
		RemainingSecs: remaining,
	}
	data, _ := json.Marshal(msg)
	state.broadcastToPlayers(data)
	state.broadcastToSpectators(data)
}

func (state *MatchState) broadcastToPlayers(data []byte) {
	sendMsg(state.PlayerX.Outbound, data)
	sendMsg(state.PlayerO.Outbound, data)
}

func (state *MatchState) broadcastToSpectators(data []byte) {
	for _, sp := range state.Spectators {
		sendMsg(sp.Outbound, data)
	}
}

func (state *MatchState) runMatchActor() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("MATCH PANIC [%s]: %v", state.MatchID, r)
			SendEvent(state.EventCh, types.MatchEvent{Kind: types.EventTimeout})
			state.endMatch("draw", types.MarkEmpty, nil)
		}
	}()

	for event := range state.EventCh {
		switch event.Kind {
		case types.EventMove:
			state.handleMove(event)
		case types.EventTimeout:
			state.handleTimeout()
		case types.EventDisconnect:
			state.handleDisconnect(event)
		case types.EventReconnect:
			state.handleReconnect(event)
		case types.EventReconnectExpiry:
			state.handleReconnectExpiry(event)
		case types.EventRematchResponse:
			state.handleRematchResponse(event)
		case types.EventRematchExpiry:
			state.handleRematchExpiry()
		case types.EventSpectatorJoin:
			state.handleSpectatorJoin(event)
		case types.EventSpectatorLeave:
			state.handleSpectatorLeave(event)
		}
	}
}

func (state *MatchState) handleMove(event types.MatchEvent) {
	if state.Status != types.StatusActive {
		ws.SendJSON(event.Session.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "INVALID_MOVE",
			Message: "game is already over",
		})
		return
	}

	err := ValidateMove(state, event.Session, event.Row, event.Col)
	if err != nil {
		code := "INVALID_MOVE"
		ws.SendJSON(event.Session.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    code,
			Message: err.Error(),
		})
		return
	}

	var mark types.Mark
	if event.Session == state.PlayerX {
		mark = types.MarkX
	} else {
		mark = types.MarkO
	}

	newBoard, err := ApplyMove(state.Board, event.Row, event.Col, mark)
	if err != nil {
		ws.SendJSON(event.Session.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "INVALID_MOVE",
			Message: err.Error(),
		})
		return
	}
	state.Board = newBoard

	lastMove := &ws.LastMoveInfo{
		Row:  event.Row,
		Col:  event.Col,
		Mark: string(mark),
		Auto: false,
	}

	if state.CurrentTurn == types.MarkX {
		state.CurrentTurn = types.MarkO
	} else {
		state.CurrentTurn = types.MarkX
	}

	update := ws.BoardUpdateMessage{
		Type:     "board_update",
		Board:    BoardToGrid(state.Board),
		Turn:     string(state.CurrentTurn),
		LastMove: lastMove,
	}
	data, _ := json.Marshal(update)
	state.broadcastToPlayers(data)
	state.broadcastToSpectators(data)

	if winner, cells, won := CheckWin(state.Board); won {
		result := "win"
		if winner == types.MarkX {
			session.IncrementWin(state.PlayerX)
			session.IncrementLoss(state.PlayerO)
		} else {
			session.IncrementWin(state.PlayerO)
			session.IncrementLoss(state.PlayerX)
		}
		state.endMatch(result, winner, cells)
		return
	}

	if CheckDraw(state.Board) {
		session.IncrementDraw(state.PlayerX)
		session.IncrementDraw(state.PlayerO)
		state.endMatch("draw", types.MarkEmpty, nil)
		return
	}

	state.stopTimeout()
	state.startTimeout()
}

func (state *MatchState) handleTimeout() {
	if state.Status != types.StatusActive {
		return
	}

	cells := EmptyCells(state.Board)
	if len(cells) == 0 {
		return
	}

	chosen := cells[rand.Intn(len(cells))]
	row, col := chosen[0], chosen[1]

	var mark types.Mark
	if state.CurrentTurn == types.MarkX {
		mark = types.MarkX
	} else {
		mark = types.MarkO
	}

	state.Board[row][col] = mark

	lastMove := &ws.LastMoveInfo{
		Row:  row,
		Col:  col,
		Mark: string(mark),
		Auto: true,
	}

	if state.CurrentTurn == types.MarkX {
		state.CurrentTurn = types.MarkO
	} else {
		state.CurrentTurn = types.MarkX
	}

	update := ws.BoardUpdateMessage{
		Type:     "board_update",
		Board:    BoardToGrid(state.Board),
		Turn:     string(state.CurrentTurn),
		LastMove: lastMove,
	}
	data, _ := json.Marshal(update)
	state.broadcastToPlayers(data)
	state.broadcastToSpectators(data)

	if winner, cells, won := CheckWin(state.Board); won {
		result := "win"
		if winner == types.MarkX {
			session.IncrementWin(state.PlayerX)
			session.IncrementLoss(state.PlayerO)
		} else {
			session.IncrementWin(state.PlayerO)
			session.IncrementLoss(state.PlayerX)
		}
		state.endMatch(result, winner, cells)
		return
	}

	if CheckDraw(state.Board) {
		session.IncrementDraw(state.PlayerX)
		session.IncrementDraw(state.PlayerO)
		state.endMatch("draw", types.MarkEmpty, nil)
		return
	}

	state.stopTimeout()
	state.startTimeout()
}

func (state *MatchState) handleDisconnect(event types.MatchEvent) {
	if state.Status == types.StatusCompleted {
		return
	}
	if state.Status == types.StatusPostMatch {
		if state.ReconnectTimer != nil {
			state.ReconnectTimer.Stop()
		}
		return
	}
	if state.Status != types.StatusActive {
		return
	}

	otherPlayer := state.PlayerO
	disconnectedPlayer := state.PlayerX
	if event.Session == state.PlayerO {
		otherPlayer = state.PlayerX
		disconnectedPlayer = state.PlayerO
	}

	if event.Session != state.PlayerX && event.Session != state.PlayerO {
		return
	}

	state.stopTimeout()

	ws.SendJSON(otherPlayer.Outbound, ws.OpponentDisconnectedMessage{
		Type:                "opponent_disconnected",
		ReconnectWindowSecs: reconnectWindowSecs,
	})

	state.Status = types.StatusPaused

	state.ReconnectTimer = time.AfterFunc(time.Duration(reconnectWindowSecs)*time.Second, func() {
		SendEvent(state.EventCh, types.MatchEvent{
			Kind:    types.EventReconnectExpiry,
			Session: disconnectedPlayer,
		})
	})
}

func (state *MatchState) handleReconnect(event types.MatchEvent) {
	if state.Status != types.StatusPaused && state.Status != types.StatusActive {
		return
	}

	if state.ReconnectTimer != nil {
		state.ReconnectTimer.Stop()
		state.ReconnectTimer = nil
	}

	otherPlayer := state.PlayerO
	mark := types.MarkX
	if event.Session == state.PlayerO {
		otherPlayer = state.PlayerX
		mark = types.MarkO
	}

	ws.SendJSON(event.Session.Outbound, ws.MatchStartMessage{
		Type:             "match_start",
		MatchID:          state.MatchID,
		YourMark:         string(mark),
		OpponentUsername: otherPlayer.Username,
		MoveTimeoutSecs:  moveTimeoutSecs,
	})

	update := ws.BoardUpdateMessage{
		Type:  "board_update",
		Board: BoardToGrid(state.Board),
		Turn:  string(state.CurrentTurn),
	}
	data, _ := json.Marshal(update)
	sendMsg(event.Session.Outbound, data)

	ws.SendJSON(otherPlayer.Outbound, ws.OpponentReconnectedMessage{
		Type: "opponent_reconnected",
	})

	state.Status = types.StatusActive
	state.startTimeout()
}

func (state *MatchState) handleReconnectExpiry(event types.MatchEvent) {
	if state.Status != types.StatusPaused {
		return
	}

	otherPlayer := state.PlayerO
	disconnectedPlayer := state.PlayerX
	if event.Session == state.PlayerO {
		otherPlayer = state.PlayerX
		disconnectedPlayer = state.PlayerO
	}

	winnerMark := types.MarkO
	if otherPlayer == state.PlayerX {
		winnerMark = types.MarkX
	}
	session.IncrementWin(otherPlayer)
	session.IncrementLoss(disconnectedPlayer)

	state.endMatch("forfeit_win", winnerMark, nil)

	disconnectedPlayer.MatchID = ""
}

func (state *MatchState) handleRematchResponse(event types.MatchEvent) {
	if state.Status != types.StatusPostMatch {
		return
	}

	state.RematchResponses[event.Session] = event.Accept

	if !event.Accept {
		otherPlayer := state.PlayerO
		if event.Session == state.PlayerO {
			otherPlayer = state.PlayerX
		}

		ws.SendJSON(otherPlayer.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "REMATCH_REJECTED",
			Message: "opponent declined rematch",
		})

		cleanup := ws.MatchCleanupMessage{Type: "match_cleanup"}
		ws.SendJSON(event.Session.Outbound, cleanup)
		ws.SendJSON(otherPlayer.Outbound, cleanup)

		if state.RematchTimer != nil {
			state.RematchTimer.Stop()
			state.RematchTimer = nil
		}

		state.cleanupMatch()
		return
	}

	bothAccepted := true
	for _, p := range []*types.Session{state.PlayerX, state.PlayerO} {
		accepted, ok := state.RematchResponses[p]
		if !ok || !accepted {
			bothAccepted = false
			break
		}
	}

	if bothAccepted {
		if state.RematchTimer != nil {
			state.RematchTimer.Stop()
			state.RematchTimer = nil
		}
		state.startRematch()
	}
}

func (state *MatchState) handleRematchExpiry() {
	if state.Status != types.StatusPostMatch {
		return
	}

	for _, p := range []*types.Session{state.PlayerX, state.PlayerO} {
		accepted, ok := state.RematchResponses[p]
		if !ok || !accepted {
			otherPlayer := state.PlayerO
			if p == state.PlayerO {
				otherPlayer = state.PlayerX
			}
			ws.SendJSON(otherPlayer.Outbound, ws.ErrorMessage{
				Type:    "error",
				Code:    "REMATCH_TIMEOUT",
				Message: "rematch time expired, opponent did not respond",
			})
		}
	}

	cleanup := ws.MatchCleanupMessage{Type: "match_cleanup"}
	ws.SendJSON(state.PlayerX.Outbound, cleanup)
	ws.SendJSON(state.PlayerO.Outbound, cleanup)

	state.cleanupMatch()
}

func (state *MatchState) startRematch() {
	if rand.Intn(2) == 0 {
		state.PlayerX, state.PlayerO = state.PlayerO, state.PlayerX
	}

	state.Board = types.Board{}
	state.CurrentTurn = types.MarkX
	state.Status = types.StatusActive
	state.WinningCells = nil
	state.RematchResponses = make(map[*types.Session]bool)
	state.Spectators = make([]*types.SpectatorConn, 0)

	sendMatchStart(state.PlayerX, state, types.MarkX)
	sendMatchStart(state.PlayerO, state, types.MarkO)

	state.startTimeout()
}

func (state *MatchState) endMatch(result string, winnerMark types.Mark, winningCells [][2]int) {
	state.Status = types.StatusCompleted
	state.stopTimeout()

	if state.ReconnectTimer != nil {
		state.ReconnectTimer.Stop()
		state.ReconnectTimer = nil
	}

	reason := ""
	if result == "forfeit_win" || result == "forfeit_loss" {
		reason = "opponent_disconnected"
	}

	endMsg := ws.MatchEndMessage{
		Type:         "match_end",
		Result:       result,
		WinnerMark:   string(winnerMark),
		WinningCells: winningCells,
		Stats: ws.StatsInfo{
			Wins:   state.PlayerX.Stats.Wins,
			Losses: state.PlayerX.Stats.Losses,
			Draws:  state.PlayerX.Stats.Draws,
		},
		Reason: reason,
	}
	ws.SendJSON(state.PlayerX.Outbound, endMsg)

	endMsg.Stats = ws.StatsInfo{
		Wins:   state.PlayerO.Stats.Wins,
		Losses: state.PlayerO.Stats.Losses,
		Draws:  state.PlayerO.Stats.Draws,
	}
	ws.SendJSON(state.PlayerO.Outbound, endMsg)

	for _, sp := range state.Spectators {
		ws.SendJSON(sp.Outbound, endMsg)
		close(sp.Outbound)
	}
	state.Spectators = nil

	state.startPostMatch()
}

func (state *MatchState) startPostMatch() {
	state.Status = types.StatusPostMatch

	pmMsg := ws.PostMatchMessage{
		Type:                "post_match",
		RematchDeadlineSecs: rematchDeadlineSecs,
	}
	data, _ := json.Marshal(pmMsg)
	sendMsg(state.PlayerX.Outbound, data)
	sendMsg(state.PlayerO.Outbound, data)

	state.RematchTimer = time.AfterFunc(time.Duration(rematchDeadlineSecs)*time.Second, func() {
		SendEvent(state.EventCh, types.MatchEvent{Kind: types.EventRematchExpiry})
	})
}

func (state *MatchState) handleSpectatorJoin(event types.MatchEvent) {
	sp := event.Session
	conn := &types.SpectatorConn{
		UserID:   sp.UserID,
		Outbound: sp.Outbound,
		Done:     sp.Done,
	}
	state.Spectators = append(state.Spectators, conn)

	update := ws.BoardUpdateMessage{
		Type:  "board_update",
		Board: BoardToGrid(state.Board),
		Turn:  string(state.CurrentTurn),
	}
	data, _ := json.Marshal(update)
	sendMsg(sp.Outbound, data)
}

func (state *MatchState) handleSpectatorLeave(event types.MatchEvent) {
	for i, sp := range state.Spectators {
		if sp.UserID == event.Session.UserID {
			state.Spectators = append(state.Spectators[:i], state.Spectators[i+1:]...)
			return
		}
	}
}

func (state *MatchState) cleanupMatch() {
	state.stopTimeout()
	if state.ReconnectTimer != nil {
		state.ReconnectTimer.Stop()
		state.ReconnectTimer = nil
	}
	if state.RematchTimer != nil {
		state.RematchTimer.Stop()
		state.RematchTimer = nil
	}
	state.PlayerX.MatchID = ""
	state.PlayerO.MatchID = ""
	close(state.EventCh)
}

func sendMsg(out chan<- []byte, data []byte) {
	defer func() { recover() }()
	select {
	case out <- data:
	default:
	}
}

func SendEvent(ch chan<- types.MatchEvent, event types.MatchEvent) {
	defer func() { recover() }()
	ch <- event
}

func SetMoveTimeoutSecs(secs int) {
	moveTimeoutSecs = secs
}
