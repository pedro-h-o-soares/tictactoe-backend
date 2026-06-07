package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/pedro/tictactoe/internal/session"
	"github.com/pedro/tictactoe/internal/types"
)

type Handler struct {
	sessionMgr   *session.Manager
	onMessage    func(s *types.Session, msg ClientMessage)
	onDisconnect func(s *types.Session)
	maxConns     int64
	activeConns  atomic.Int64
}

func NewHandler(sm *session.Manager, maxConns int64, onMessage func(s *types.Session, msg ClientMessage), onDisconnect func(s *types.Session)) *Handler {
	return &Handler{
		sessionMgr:   sm,
		onMessage:    onMessage,
		onDisconnect: onDisconnect,
		maxConns:     maxConns,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.maxConns > 0 {
		current := h.activeConns.Load()
		if current >= h.maxConns {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "server at capacity"})
			return
		}
	}

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		http.Error(w, "upgrade failed", http.StatusBadRequest)
		return
	}

	h.activeConns.Add(1)
	s := h.sessionMgr.NewSession()

	SendJSON(s.Outbound, SessionInitMessage{
		Type:   "session_init",
		UserID: s.UserID.String(),
	})

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer h.activeConns.Add(-1)
	defer close(s.Outbound)
	defer h.sessionMgr.Remove(s.UserID)

	go h.writePump(ctx, c, s)

	h.readPump(ctx, c, s)
}

func (h *Handler) readPump(ctx context.Context, c *websocket.Conn, s *types.Session) {
	defer func() {
		if h.onDisconnect != nil {
			h.onDisconnect(s)
		}
	}()

	for {
		_, msgBytes, err := c.Read(ctx)
		if err != nil {
			return
		}

		var msg ClientMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			SendJSON(s.Outbound, ErrorMessage{
				Type:    "error",
				Code:    "INVALID_MESSAGE",
				Message: "invalid JSON message",
			})
			continue
		}

		if h.onMessage != nil {
			h.onMessage(s, msg)
		}
	}
}

func (h *Handler) writePump(ctx context.Context, c *websocket.Conn, s *types.Session) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.Done:
			return
		case msg, ok := <-s.Outbound:
			if !ok {
				return
			}
			if err := c.Write(ctx, websocket.MessageText, msg); err != nil {
				defer func() { recover() }()
				close(s.Done)
				return
			}
		}
	}
}

func SendJSON(out chan<- []byte, v interface{}) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("error marshalling message: %v", err)
		return
	}
	defer func() { recover() }()
	select {
	case out <- data:
	default:
		log.Printf("outbound channel full, dropping message")
	}
}

func IsValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

func ParseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
