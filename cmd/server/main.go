package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/pedro/tictactoe/internal/game"
	"github.com/pedro/tictactoe/internal/matchmaker"
	"github.com/pedro/tictactoe/internal/session"
	"github.com/pedro/tictactoe/internal/types"
	"github.com/pedro/tictactoe/internal/ws"
	goredis "github.com/redis/go-redis/v9"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	maxConnsStr := os.Getenv("MAX_CONNECTIONS")
	var maxConns int64
	if maxConnsStr != "" {
		if v, err := strconv.ParseInt(maxConnsStr, 10, 64); err == nil {
			maxConns = v
		}
	}

	moveTimeoutStr := os.Getenv("MOVE_TIMEOUT_SECS")
	if moveTimeoutStr != "" {
		if v, err := strconv.Atoi(moveTimeoutStr); err == nil && v >= 5 && v <= 300 {
			game.SetMoveTimeoutSecs(v)
		}
	}

	sessionMgr := session.NewManager()

	var queue matchmaker.QueueInterface
	rdb := goredis.NewClient(&goredis.Options{
		Addr:     getEnvOrDefault("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	pingErr := rdb.Ping(ctx).Err()
	cancel()
	if pingErr != nil {
		log.Printf("Redis not available (%v), using in-memory queue", pingErr)
		queue = matchmaker.NewMemQueue()
	} else {
		log.Printf("Redis connected, using Redis queue")
		queue = matchmaker.NewQueue(rdb)
	}

	activeMatches := game.NewMatchRegistry()

	mm := matchmaker.NewMatchmaker(queue)
	mm.SetSessionManager(sessionMgr)

	mmCtx, mmCancel := context.WithCancel(context.Background())
	go mm.Start(mmCtx, func(playerX, playerO *types.Session) {
		state := game.NewMatch(playerX, playerO)
		activeMatches.Add(state)
	})

	onMessage := func(s *types.Session, msg ws.ClientMessage) {
		switch msg.Type {
		case "set_username":
			handleSetUsername(s, msg, sessionMgr)
		case "find_match":
			handleFindMatch(s, msg, queue, mmCtx)
		case "move":
			handleMove(s, msg, activeMatches)
		case "rematch_response":
			handleRematchResponse(s, msg, activeMatches)
		case "spectate":
			handleSpectate(s, msg, activeMatches)
		case "reconnect":
			handleReconnect(s, msg, sessionMgr, activeMatches)
		}
	}

	onDisconnect := func(s *types.Session) {
		handleDisconnect(s, queue, activeMatches)
	}

	wsHandler := ws.NewHandler(sessionMgr, maxConns, onMessage, onDisconnect)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok"}`)
	})
	mux.Handle("/ws", wsHandler)

	addr := ":" + port
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		log.Printf("starting server on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	mmCancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
}

func getEnvOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func handleSetUsername(s *types.Session, msg ws.ClientMessage, mgr *session.Manager) {
	if err := session.ValidateUsername(msg.Username); err != nil {
		code := "INVALID_USERNAME"
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    code,
			Message: err.Error(),
		})
		return
	}
	s.Username = msg.Username
	ws.SendJSON(s.Outbound, ws.UsernameOKMessage{
		Type: "username_ok",
	})
}

func handleFindMatch(s *types.Session, msg ws.ClientMessage, queue matchmaker.QueueInterface, mmCtx context.Context) {
	if s.Username == "" {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "INVALID_USERNAME",
			Message: "please set a username first",
		})
		return
	}

	ctx := context.Background()
	if err := queue.Enqueue(ctx, s.UserID.String(), time.Now()); err != nil {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "QUEUE_ERROR",
			Message: "failed to join queue",
		})
		return
	}

	go monitorQueuePosition(s, queue)

	go func() {
		timer := time.NewTimer(2 * time.Minute)
		defer timer.Stop()
		select {
		case <-timer.C:
			queue.Remove(ctx, s.UserID.String())
			ws.SendJSON(s.Outbound, ws.QueueTimeoutMessage{
				Type: "queue_timeout",
			})
		case <-s.Done:
			go func() {
				time.Sleep(3 * time.Second)
				queue.Remove(ctx, s.UserID.String())
			}()
		case <-mmCtx.Done():
			return
		}
	}()
}

func monitorQueuePosition(s *types.Session, queue matchmaker.QueueInterface) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	ctx := context.Background()
	for range ticker.C {
		select {
		case <-s.Done:
			return
		default:
		}

		pos, err := queue.Position(ctx, s.UserID.String())
		if err != nil {
			return
		}
		if pos < 0 {
			return
		}
		ws.SendJSON(s.Outbound, ws.QueuePositionMessage{
			Type:     "queue_position",
			Position: pos,
		})
	}
}

func handleMove(s *types.Session, msg ws.ClientMessage, matches *game.MatchRegistry) {
	if s.MatchID == "" {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "NOT_IN_MATCH",
			Message: "you are not in an active match",
		})
		return
	}

	state := matches.Get(s.MatchID)
	if state == nil {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "MATCH_NOT_FOUND",
			Message: "match not found",
		})
		return
	}

	isSpectator := true
	if s == state.PlayerX || s == state.PlayerO {
		isSpectator = false
	}

	if isSpectator {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "SPECTATOR_MOVE",
			Message: "spectators cannot make moves",
		})
		return
	}

	game.SendEvent(state.EventCh, types.MatchEvent{
		Kind:    types.EventMove,
		Session: s,
		Row:     msg.Row,
		Col:     msg.Col,
	})
}

func handleRematchResponse(s *types.Session, msg ws.ClientMessage, matches *game.MatchRegistry) {
	if s.MatchID == "" {
		return
	}
	state := matches.Get(s.MatchID)
	if state == nil {
		return
	}
	accept := false
	if msg.Accept != nil {
		accept = *msg.Accept
	}
	game.SendEvent(state.EventCh, types.MatchEvent{
		Kind:    types.EventRematchResponse,
		Session: s,
		Accept:  accept,
	})
}

func handleSpectate(s *types.Session, msg ws.ClientMessage, matches *game.MatchRegistry) {
	if !ws.IsValidUUID(msg.UserID) {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "INVALID_UUID",
			Message: "invalid User_ID format",
		})
		return
	}

	state := matches.FindByPlayer(msg.UserID)
	if state == nil {
		ws.SendJSON(s.Outbound, ws.ErrorMessage{
			Type:    "error",
			Code:    "MATCH_NOT_FOUND",
			Message: "no active match found for this User_ID",
		})
		return
	}

	game.SendEvent(state.EventCh, types.MatchEvent{
		Kind:    types.EventSpectatorJoin,
		Session: s,
	})
}

func handleReconnect(s *types.Session, msg ws.ClientMessage, mgr *session.Manager, matches *game.MatchRegistry) {
	if msg.UserID == "" {
		return
	}

	uid, err := ws.ParseUUID(msg.UserID)
	if err != nil {
		return
	}

	oldSession := mgr.Lookup(uid)
	if oldSession == nil {
		username, matchID, stats, ok := session.DefaultUserStore.Load(uid)
		if !ok {
			state := matches.FindByPlayer(msg.UserID)
			if state == nil {
				return
			}
			if state.PlayerX.UserID.String() == msg.UserID {
				s.Username = state.PlayerX.Username
				s.Stats = state.PlayerX.Stats
			} else {
				s.Username = state.PlayerO.Username
				s.Stats = state.PlayerO.Stats
			}
			s.MatchID = state.MatchID
		} else {
			s.Username = username
			s.MatchID = matchID
			s.Stats = stats
		}
	} else {
		s.Username = oldSession.Username
		s.MatchID = oldSession.MatchID
		s.Stats = oldSession.Stats
	}

	mgr.Register(s)

	if s.MatchID == "" {
		return
	}

	state := matches.Get(s.MatchID)
	if state == nil {
		s.MatchID = ""
		return
	}

	if state.PlayerX.UserID.String() == msg.UserID {
		state.PlayerX = s
	} else if state.PlayerO.UserID.String() == msg.UserID {
		state.PlayerO = s
	}

	game.SendEvent(state.EventCh, types.MatchEvent{
		Kind:    types.EventReconnect,
		Session: s,
	})
}

func handleDisconnect(s *types.Session, queue matchmaker.QueueInterface, matches *game.MatchRegistry) {
	ctx := context.Background()
	queue.Remove(ctx, s.UserID.String())

	session.DefaultUserStore.Save(s.UserID, s.Username, s.MatchID, s.Stats)

	if s.MatchID != "" {
		state := matches.Get(s.MatchID)
		if state != nil {
			game.SendEvent(state.EventCh, types.MatchEvent{
				Kind:    types.EventDisconnect,
				Session: s,
			})
		}
	}
}
