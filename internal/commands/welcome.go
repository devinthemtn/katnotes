package commands

import (
	"errors"
	"os"

	"github.com/devinthemtn/katnotes/internal/config"
	"github.com/devinthemtn/katnotes/internal/notes"
)

// welcomeMarker, in the config directory, records that the first launch has
// been dealt with, so demo notes the user deletes stay deleted.
const welcomeMarker = ".welcomed"

// FirstLaunch adds the demo notes on a new install: the first time the TUI
// or GUI starts, if there are no notes yet. It returns the "kind/id" of the
// note to open, or "" when it added nothing.
func FirstLaunch(st *notes.Store) (string, error) {
	p, err := config.File(welcomeMarker)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	have, err := st.List("", notes.ListOpts{})
	if err != nil {
		return "", err
	}
	// The marker goes first: if it can't be saved, adding the notes would
	// repeat on every launch.
	if err := config.WriteFile(p, nil); err != nil {
		return "", err
	}
	if len(have) > 0 {
		return "", nil
	}
	if _, err := st.WriteWelcome(); err != nil {
		return "", err
	}
	return notes.Key(notes.KindPage, notes.WelcomeID), nil
}

func runWelcome(env *Env, _ []string) (Result, error) {
	wrote, err := env.Store.WriteWelcome()
	if err != nil {
		return Result{}, err
	}
	n, err := env.Store.Get(notes.KindPage, notes.WelcomeID)
	if err != nil {
		return Result{}, err
	}
	r := Result{Note: n, Changed: wrote > 0, Status: "opened " + n.Key()}
	if wrote > 0 {
		r.Status = "added the demo notes"
	}
	return r, nil
}
