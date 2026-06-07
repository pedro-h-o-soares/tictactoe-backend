package types

import (
	"github.com/google/uuid"
)

type Mark string

const (
	MarkX     Mark = "X"
	MarkO     Mark = "O"
	MarkEmpty Mark = ""
)

type Board [3][3]Mark

type MatchStatus string

const (
	StatusActive      MatchStatus = "active"
	StatusPaused      MatchStatus = "paused"
	StatusCompleted   MatchStatus = "completed"
	StatusPostMatch   MatchStatus = "post_match"
)

type EventKind string

const (
	EventMove            EventKind = "move"
	EventTimeout         EventKind = "timeout"
	EventDisconnect      EventKind = "disconnect"
	EventReconnect       EventKind = "reconnect"
	EventReconnectExpiry EventKind = "reconnect_expiry"
	EventRematchResponse EventKind = "rematch_response"
	EventRematchExpiry   EventKind = "rematch_expiry"
	EventSpectatorJoin   EventKind = "spectator_join"
	EventSpectatorLeave  EventKind = "spectator_leave"
)

type SessionStats struct {
	Wins   int `json:"wins"`
	Losses int `json:"losses"`
	Draws  int `json:"draws"`
}

type Session struct {
	UserID       uuid.UUID
	Username     string
	Stats        SessionStats
	MatchID      string
	Reconnecting bool
	Outbound     chan []byte
	Done         chan struct{}
}

type SpectatorConn struct {
	UserID   uuid.UUID
	Outbound chan []byte
	Done     chan struct{}
}

type MatchEvent struct {
	Kind    EventKind
	Session *Session
	Row     int
	Col     int
	Accept  bool
}
