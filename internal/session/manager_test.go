package session

import (
	"testing"
)

func TestNewSession(t *testing.T) {
	mgr := NewManager()

	s1 := mgr.NewSession()
	s2 := mgr.NewSession()

	if s1.UserID == s2.UserID {
		t.Error("expected unique UserIDs for different sessions")
	}

	if s1.Stats.Wins != 0 || s1.Stats.Losses != 0 || s1.Stats.Draws != 0 {
		t.Error("expected stats initialized to zero")
	}
}

func TestManagerLookup(t *testing.T) {
	mgr := NewManager()
	s := mgr.NewSession()

	found := mgr.Lookup(s.UserID)
	if found == nil {
		t.Fatal("expected to find session")
	}
	if found.UserID != s.UserID {
		t.Error("found wrong session")
	}
}

func TestManagerRemove(t *testing.T) {
	mgr := NewManager()
	s := mgr.NewSession()

	mgr.Remove(s.UserID)

	found := mgr.Lookup(s.UserID)
	if found != nil {
		t.Error("expected session to be removed")
	}
}

func TestManagerMarkReconnecting(t *testing.T) {
	mgr := NewManager()
	s := mgr.NewSession()

	mgr.MarkReconnecting(s.UserID)

	found := mgr.Lookup(s.UserID)
	if found == nil {
		t.Fatal("expected session to still exist")
	}
	if !found.Reconnecting {
		t.Error("expected session to be marked reconnecting")
	}
}
