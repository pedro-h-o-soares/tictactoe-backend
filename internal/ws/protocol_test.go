package ws

import (
	"encoding/json"
	"testing"
)

func TestClientMessageRoundTrip(t *testing.T) {
	accept := true

	tests := []struct {
		name string
		msg  interface{}
	}{
		{"set_username", ClientMessage{Type: "set_username", Username: "alice"}},
		{"find_match", ClientMessage{Type: "find_match"}},
		{"move", ClientMessage{Type: "move", Row: 1, Col: 2}},
		{"rematch_response_accept", ClientMessage{Type: "rematch_response", Accept: &accept}},
		{"spectate", ClientMessage{Type: "spectate", UserID: "550e8400-e29b-41d4-a716-446655440000"}},
		{"reconnect", ClientMessage{Type: "reconnect", UserID: "550e8400-e29b-41d4-a716-446655440000"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.msg)
			if err != nil {
				t.Fatalf("marshal error: %v", err)
			}

			var decoded ClientMessage
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("unmarshal error: %v", err)
			}

			orig, _ := json.Marshal(tt.msg)
			dec, _ := json.Marshal(decoded)
			if string(orig) != string(dec) {
				t.Errorf("round-trip mismatch:\n  orig: %s\n  dec:  %s", orig, dec)
			}
		})
	}
}

func TestServerMessageRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		msg  interface{}
	}{
		{"session_init", SessionInitMessage{Type: "session_init", UserID: "abc123"}},
		{"username_ok", UsernameOKMessage{Type: "username_ok"}},
		{"error", ErrorMessage{Type: "error", Code: "INVALID_USERNAME", Message: "bad username"}},
		{"queue_position", QueuePositionMessage{Type: "queue_position", Position: 3}},
		{"queue_timeout", QueueTimeoutMessage{Type: "queue_timeout"}},
		{"match_start", MatchStartMessage{Type: "match_start", MatchID: "m1", YourMark: "X", OpponentUsername: "bob", MoveTimeoutSecs: 15}},
		{"board_update", BoardUpdateMessage{Type: "board_update", Board: [][]string{{"X", "", ""}, {"", "O", ""}, {"", "", ""}}, Turn: "O"}},
		{"countdown", CountdownMessage{Type: "countdown", RemainingSecs: 12}},
		{"match_end", MatchEndMessage{Type: "match_end", Result: "win", WinnerMark: "X", WinningCells: [][2]int{{0, 0}, {1, 1}, {2, 2}}, Stats: StatsInfo{Wins: 1, Losses: 0, Draws: 0}}},
		{"post_match", PostMatchMessage{Type: "post_match", RematchDeadlineSecs: 30}},
		{"opponent_disconnected", OpponentDisconnectedMessage{Type: "opponent_disconnected", ReconnectWindowSecs: 30}},
		{"opponent_reconnected", OpponentReconnectedMessage{Type: "opponent_reconnected"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.msg)
			if err != nil {
				t.Fatalf("marshal error: %v", err)
			}

			var decodedMap map[string]interface{}
			if err := json.Unmarshal(data, &decodedMap); err != nil {
				t.Fatalf("unmarshal error: %v", err)
			}

			if decodedMap["type"] != extractType(tt.msg) {
				t.Errorf("type field mismatch")
			}
		})
	}
}

func extractType(msg interface{}) string {
	m := msg.(interface{ GetType() string })
	return m.GetType()
}

func (s SessionInitMessage) GetType() string             { return s.Type }
func (s UsernameOKMessage) GetType() string               { return s.Type }
func (s ErrorMessage) GetType() string                     { return s.Type }
func (s QueuePositionMessage) GetType() string             { return s.Type }
func (s QueueTimeoutMessage) GetType() string              { return s.Type }
func (s MatchStartMessage) GetType() string                { return s.Type }
func (s BoardUpdateMessage) GetType() string               { return s.Type }
func (s CountdownMessage) GetType() string                 { return s.Type }
func (s MatchEndMessage) GetType() string                  { return s.Type }
func (s PostMatchMessage) GetType() string                 { return s.Type }
func (s OpponentDisconnectedMessage) GetType() string      { return s.Type }
func (s OpponentReconnectedMessage) GetType() string       { return s.Type }
