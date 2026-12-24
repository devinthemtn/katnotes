package main

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// closeGrace is how long the page gets to answer a close request. After
// that a second try closes the window, so a page that hangs can't hold it.
const closeGrace = 5 * time.Second

// closeGuard holds the window open until the page has saved the open note.
// Closing asks the page (ask), which saves and then calls CloseNow, or calls
// KeepOpen when it has a question for the user first.
type closeGuard struct {
	mu      sync.Mutex
	ready   bool      // the page is loaded and answers requests
	allowed bool      // the page said to go ahead
	asked   time.Time // when the unanswered request was made; zero for none
	now     func() time.Time

	ask   func() // tells the page the window wants to close
	close func() // closes the window
}

// mayClose reports whether the window can close now. If not, the page has
// been asked.
func (g *closeGuard) mayClose() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.ready || g.allowed || g.ask == nil {
		return true
	}
	now := time.Now()
	if g.now != nil {
		now = g.now()
	}
	if !g.asked.IsZero() {
		return now.Sub(g.asked) >= closeGrace
	}
	g.asked = now
	go g.ask() // not on the caller's thread: it may be the main one
	return false
}

// GuardClose is called by the page once it listens for katnotes:close.
func (s *NotesService) GuardClose() {
	s.guard.mu.Lock()
	defer s.guard.mu.Unlock()
	s.guard.ready, s.guard.asked = true, time.Time{}
}

// KeepOpen answers a close request with "not yet": the user is being asked
// about changes that couldn't be saved.
func (s *NotesService) KeepOpen() {
	s.guard.mu.Lock()
	defer s.guard.mu.Unlock()
	s.guard.asked = time.Time{}
}

// CloseNow closes the window: the note is saved, or the user chose to lose
// the changes.
func (s *NotesService) CloseNow() {
	s.guard.mu.Lock()
	s.guard.allowed = true
	closeWindow := s.guard.close
	s.guard.mu.Unlock()
	if closeWindow != nil {
		closeWindow()
	}
}

// quit ends the app, giving the page the chance to save first.
func (s *NotesService) quit() {
	if !s.guard.mayClose() {
		return // the page calls CloseNow
	}
	if app := application.Get(); app != nil {
		app.Quit()
	}
}
