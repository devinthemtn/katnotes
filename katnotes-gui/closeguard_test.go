package main

import (
	"testing"
	"time"
)

func TestCloseGuard(t *testing.T) {
	now := time.Now()
	asked, closed := make(chan bool, 9), 0
	s := &NotesService{}
	s.guard.now = func() time.Time { return now }
	s.guard.ask = func() { asked <- true }
	s.guard.close = func() { closed++ }
	wasAsked := func() bool {
		select {
		case <-asked:
			return true
		case <-time.After(50 * time.Millisecond):
			return false
		}
	}

	if !s.guard.mayClose() {
		t.Fatal("a page that never loaded holds the window open")
	}
	s.GuardClose()
	if s.guard.mayClose() || !wasAsked() {
		t.Fatal("the page wasn't asked first")
	}
	// Impatient clicks while it saves don't close, or ask again.
	if s.guard.mayClose() || wasAsked() {
		t.Fatal("closed, or asked twice, while the page was saving")
	}
	// The user is asked, takes their time, and carries on editing.
	s.KeepOpen()
	now = now.Add(time.Hour)
	if s.guard.mayClose() || !wasAsked() {
		t.Fatal("after KeepOpen the next close must ask again")
	}
	// A page that hangs can't hold the window.
	now = now.Add(closeGrace)
	if !s.guard.mayClose() {
		t.Fatal("a page that doesn't answer holds the window open")
	}

	s.KeepOpen()
	s.CloseNow()
	if closed != 1 || !s.guard.mayClose() {
		t.Fatalf("CloseNow: closed %d times, mayClose %v", closed, s.guard.mayClose())
	}
}
