package commands

import (
	"testing"

	"github.com/devinthemtn/katnotes/internal/notes"
)

func pageCount(t *testing.T, env *Env) int {
	t.Helper()
	ns, err := env.Store.List("", notes.ListOpts{})
	if err != nil {
		t.Fatal(err)
	}
	return len(ns)
}

func TestFirstLaunch(t *testing.T) {
	env := newEnv(t)
	key, err := FirstLaunch(env.Store)
	if err != nil || key != "page/"+notes.WelcomeID {
		t.Fatalf("first launch: %q, %v", key, err)
	}
	if _, err := env.Store.GetKey(key); err != nil {
		t.Fatal(err)
	}

	// Deleted demo notes stay deleted, even with nothing else there.
	ns, _ := env.Store.List("", notes.ListOpts{})
	for _, n := range ns {
		if err := env.Store.Delete(n.Kind, n.ID); err != nil {
			t.Fatal(err)
		}
	}
	if key, err := FirstLaunch(env.Store); err != nil || key != "" || pageCount(t, env) != 0 {
		t.Fatalf("second launch: %q, %v, %d notes", key, err, pageCount(t, env))
	}

	// :welcome brings them back.
	r, err := Run(env, "welcome")
	if err != nil || !r.Changed || r.Note == nil || r.Note.ID != notes.WelcomeID {
		t.Fatalf("welcome: %+v, %v", r, err)
	}
	if r, err := Run(env, "welcome"); err != nil || r.Changed || r.Note == nil {
		t.Fatalf("welcome again: %+v, %v", r, err)
	}
}

// Someone who already has notes never gets the demo, not even after
// deleting them all.
func TestFirstLaunchExistingNotes(t *testing.T) {
	env := newEnv(t)
	n := mustCreate(t, env, "Mine")
	if key, err := FirstLaunch(env.Store); err != nil || key != "" || pageCount(t, env) != 1 {
		t.Fatalf("got %q, %v, %d notes", key, err, pageCount(t, env))
	}
	if err := env.Store.Delete(n.Kind, n.ID); err != nil {
		t.Fatal(err)
	}
	if key, err := FirstLaunch(env.Store); err != nil || key != "" || pageCount(t, env) != 0 {
		t.Fatalf("after deleting: %q, %v", key, err)
	}
}
