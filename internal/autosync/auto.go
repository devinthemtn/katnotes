package autosync

import (
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/devinthemtn/katnotes/internal/gitsync"
)

const (
	// Poll is how often the apps call Tick.
	Poll = 10 * time.Second
	// quiet is how long the notes must stay unchanged before they are synced.
	quiet = 30 * time.Second
	// interval is the longest time between syncs, to get remote changes.
	interval = 5 * time.Minute
)

// Result is what one Tick did.
type Result struct {
	// Changed: notes on disk were changed, so the app should reload.
	Changed bool `json:"changed"`
	// Status is a message for the user, "" when there's nothing to say.
	Status string `json:"status"`
	IsErr  bool   `json:"isErr"`
}

// Auto syncs a notes folder at start, once edits settle, and every few
// minutes. After a conflict it waits until the user has combined the
// changes. The zero value is ready to use.
type Auto struct {
	mu      sync.Mutex
	dir     string
	last    time.Time // the last sync tried; zero for none
	seen    string    // stamp of the notes at the last tick
	edited  time.Time // when seen last changed; zero once synced
	paused  bool      // stopped on something only the user can fix
	checked time.Time // when a paused sync last looked if it was fixed
	message string    // the last problem shown, so that it is shown once

	step sync.Mutex // held while git rewrites files
	held bool       // guarded by step: a program is editing the notes

	closed sync.Once

	sync func(dir string, now time.Time, exclusive func(func())) (Summary, error) // for tests
}

// Tick syncs dir if it is time to. With enabled false it only forgets what
// it knew, so that turning the option on syncs right away. It returns at
// once when an earlier Tick is still running. exclusive is as in
// gitsync.Repo.SyncWith; it should go through Guard, which nil uses.
func (a *Auto) Tick(dir string, enabled bool, now time.Time, exclusive func(step func())) Result {
	if !a.mu.TryLock() {
		return Result{}
	}
	defer a.mu.Unlock()
	if !enabled || dir != a.dir {
		a.dir, a.last, a.seen, a.edited = dir, time.Time{}, "", time.Time{}
		a.paused, a.checked, a.message = false, time.Time{}, ""
	}
	if !enabled || !a.due(now) {
		return Result{}
	}
	run := a.sync
	if run == nil {
		run = syncUnattended
	}
	if exclusive == nil {
		exclusive = a.Guard
	}
	before := a.seen
	s, err := run(dir, now, func(step func()) {
		body := func() {
			// Edits made after this step belong to the next sync.
			before = stamp(dir)
			step()
			a.seen = stamp(dir)
		}
		exclusive(body)
	})
	if errors.Is(err, gitsync.ErrBusy) || errors.Is(err, gitsync.ErrHeld) {
		return Result{} // not now; look again at the next tick
	}
	a.last, a.edited = now, time.Time{}
	r := Result{Changed: s.Pulled || a.seen != before}
	switch {
	case err != nil:
		a.paused, a.checked = needsUser(err), now
		text := "automatic sync: " + err.Error()
		if a.paused {
			text = "automatic sync is paused until this is fixed: " + err.Error()
		}
		r.Status, r.IsErr = a.once(text), true
	case s.Cloud == "" && s.Upstream == "":
		r.Status = a.once(s.String())
	default:
		a.message = ""
		if s.Pulled {
			r.Status = s.String()
		}
	}
	return r
}

// Close is for when the app quits: it waits for git to finish rewriting
// files and keeps it from starting again, so that quitting never leaves half
// a rebase. It doesn't wait for the network.
func (a *Auto) Close() { a.closed.Do(a.step.Lock) }

// Guard runs step, the part of a sync that rewrites files, unless the notes
// are held.
func (a *Auto) Guard(step func()) {
	a.step.Lock()
	defer a.step.Unlock()
	if !a.held {
		step()
	}
}

// Hold keeps syncs off the files while another program edits them: it would
// save its older copy over what a sync brought in. It waits for a step that
// is already running.
func (a *Auto) Hold() { a.setHeld(true) }

// Release ends Hold.
func (a *Auto) Release() { a.setHeld(false) }

func (a *Auto) setHeld(v bool) {
	a.step.Lock()
	defer a.step.Unlock()
	a.held = v
}

// once returns text the first time, and "" while it stays the same.
func (a *Auto) once(text string) string {
	if text == a.message {
		return ""
	}
	a.message = text
	return text
}

func (a *Auto) due(now time.Time) bool {
	if a.paused {
		if now.Sub(a.checked) < quiet {
			return false
		}
		a.checked = now
		if repo, err := gitsync.Open(a.dir); err != nil || !repo.Settled() {
			return false
		}
		a.paused, a.last = false, time.Time{}
	}
	st := stamp(a.dir)
	if a.last.IsZero() {
		a.seen = st
		return true
	}
	if st != a.seen {
		a.seen, a.edited = st, now
	}
	return now.Sub(a.last) >= interval || !a.edited.IsZero() && now.Sub(a.edited) >= quiet
}

// syncUnattended is Sync, but it leaves a repository inside a drive folder
// alone: syncing it every few minutes is asking for trouble.
func syncUnattended(dir string, now time.Time, exclusive func(func())) (Summary, error) {
	if repo, err := gitsync.Open(dir); err == nil {
		if service := gitInCloud(repo); service != "" {
			return Summary{Cloud: service}, errors.New("off for this folder. " + cloudGitWarning(service))
		}
	}
	return Sync(dir, now, exclusive)
}

// stamp changes when a note or image is added, removed or written.
func stamp(dir string) string {
	h := fnv.New64a()
	for _, sub := range []string{"pages", "journal", "assets"} {
		entries, _ := os.ReadDir(filepath.Join(dir, sub)) // a missing folder is empty
		for _, e := range entries {
			if fi, err := e.Info(); err == nil && !fi.IsDir() {
				fmt.Fprintf(h, "%s/%s\x00%d\x00%d\x00", sub, e.Name(), fi.Size(), fi.ModTime().UnixNano())
			}
		}
	}
	return fmt.Sprintf("%x", h.Sum64())
}
