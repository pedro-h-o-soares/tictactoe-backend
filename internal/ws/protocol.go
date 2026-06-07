package ws

// Client -> Server messages

type SetUsernameMessage struct {
	Type     string `json:"type"`
	Username string `json:"username"`
}

type FindMatchMessage struct {
	Type string `json:"type"`
}

type MoveMessage struct {
	Type string `json:"type"`
	Row  int    `json:"row"`
	Col  int    `json:"col"`
}

type RematchResponseMessage struct {
	Type   string `json:"type"`
	Accept bool   `json:"accept"`
}

type SpectateMessage struct {
	Type   string `json:"type"`
	UserID string `json:"user_id"`
}

type ReconnectMessage struct {
	Type   string `json:"type"`
	UserID string `json:"user_id"`
}

type ClientMessage struct {
	Type     string `json:"type"`
	Username string `json:"username,omitempty"`
	Row      int    `json:"row,omitempty"`
	Col      int    `json:"col,omitempty"`
	Accept   *bool  `json:"accept,omitempty"`
	UserID   string `json:"user_id,omitempty"`
}

// Server -> Client messages

type SessionInitMessage struct {
	Type   string `json:"type"`
	UserID string `json:"user_id"`
}

type UsernameOKMessage struct {
	Type string `json:"type"`
}

type ErrorMessage struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type QueuePositionMessage struct {
	Type     string `json:"type"`
	Position int    `json:"position"`
}

type QueueTimeoutMessage struct {
	Type string `json:"type"`
}

type MatchStartMessage struct {
	Type            string `json:"type"`
	MatchID         string `json:"match_id"`
	YourMark        string `json:"your_mark"`
	OpponentUsername string `json:"opponent_username"`
	MoveTimeoutSecs int    `json:"move_timeout_secs"`
}

type LastMoveInfo struct {
	Row  int    `json:"row"`
	Col  int    `json:"col"`
	Mark string `json:"mark"`
	Auto bool   `json:"auto"`
}

type BoardUpdateMessage struct {
	Type     string        `json:"type"`
	Board    [][]string    `json:"board"`
	Turn     string        `json:"turn"`
	LastMove *LastMoveInfo `json:"last_move,omitempty"`
}

type CountdownMessage struct {
	Type          string `json:"type"`
	RemainingSecs int    `json:"remaining_secs"`
}

type MatchEndMessage struct {
	Type         string      `json:"type"`
	Result       string      `json:"result"`
	WinnerMark   string      `json:"winner_mark"`
	WinningCells [][2]int    `json:"winning_cells"`
	Stats        StatsInfo   `json:"stats"`
	Reason       string      `json:"reason,omitempty"`
}

type StatsInfo struct {
	Wins   int `json:"wins"`
	Losses int `json:"losses"`
	Draws  int `json:"draws"`
}

type PostMatchMessage struct {
	Type                string `json:"type"`
	RematchDeadlineSecs int    `json:"rematch_deadline_secs"`
}

type OpponentDisconnectedMessage struct {
	Type               string `json:"type"`
	ReconnectWindowSecs int    `json:"reconnect_window_secs"`
}

type OpponentReconnectedMessage struct {
	Type string `json:"type"`
}

type MatchCleanupMessage struct {
	Type string `json:"type"`
}
