package autosync

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devinthemtn/katnotes/internal/gitsync"
)

var t0 = time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, "pages", name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAutoWhenDue(t *testing.T) {
	dir, n := t.TempDir(), 0
	var next error
	a := &Auto{sync: func(_ string, _ time.Time, ex func(func())) (Summary, error) {
		n++
		ex(func() {})
		return Summary{Summary: gitsync.Summary{Upstream: "origin/main"}}, next
	}}
	tick := func(after time.Duration, enabled bool, want int, why string) Result {
		t.Helper()
		r := a.Tick(dir, enabled, t0.Add(after), nil)
		if n != want {
			t.Fatalf("%s: %d syncs, want %d", why, n, want)
		}
		return r
	}
	tick(0, false, 0, "off")
	tick(0, true, 1, "at start")
	tick(10*time.Second, true, 1, "idle")
	write(t, dir, "a.md", "one")
	tick(20*time.Second, true, 1, "just edited")
	write(t, dir, "a.md", "one two")
	tick(40*time.Second, true, 1, "edited again")
	tick(60*time.Second, true, 1, "not settled yet")
	tick(70*time.Second, true, 2, "settled")
	tick(200*time.Second, true, 2, "nothing new")
	next = errors.New("offline")
	if r := tick(370*time.Second, true, 3, "after five minutes"); !r.IsErr || !strings.Contains(r.Status, "offline") {
		t.Errorf("error not reported: %+v", r)
	}
	tick(380*time.Second, true, 3, "failed: wait for the interval")
	if r := tick(670*time.Second, true, 4, "retry"); r.Status != "" {
		t.Errorf("the same error was shown twice: %+v", r)
	}
	next = gitsync.ErrBusy
	tick(970*time.Second, true, 5, "busy")
	tick(980*time.Second, true, 6, "busy: try again at once")
	tick(990*time.Second, false, 6, "off")
	tick(1000*time.Second, true, 7, "on again")
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func setupGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	for k, v := range map[string]string{
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com",
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
	} {
		t.Setenv(k, v)
	}
}

func TestAutoPausesOnConflict(t *testing.T) {
	setupGit(t)
	base := t.TempDir()
	remote, phone, pc := filepath.Join(base, "r.git"), filepath.Join(base, "phone"), filepath.Join(base, "pc")
	git(t, base, "init", "-q", "--bare", "-b", "main", remote)
	git(t, base, "clone", "-q", remote, phone)
	git(t, phone, "checkout", "-q", "-b", "main")
	write(t, phone, "x.md", "start\n")
	push := func() {
		git(t, phone, "add", ".")
		git(t, phone, "commit", "-q", "-m", "katnotes-mobile sync")
		git(t, phone, "push", "-q", "-u", "origin", "main")
	}
	push()
	git(t, base, "clone", "-q", remote, pc)

	a := &Auto{}
	at := func(d time.Duration) Result { return a.Tick(pc, true, t0.Add(d), nil) }
	write(t, phone, "new.md", "hi\n")
	push()
	if r := at(0); !r.Changed || r.IsErr || !strings.Contains(r.Status, "pulled") {
		t.Fatalf("pull: %+v", r)
	}

	write(t, phone, "x.md", "phone\n")
	push()
	write(t, pc, "x.md", "pc\n")
	if r := at(10 * time.Minute); !r.IsErr || !strings.Contains(r.Status, "paused") || !strings.Contains(r.Status, "x.md") {
		t.Fatalf("conflict: %+v", r)
	}
	write(t, pc, "y.md", "more\n")
	if r := at(20 * time.Minute); r != (Result{}) {
		t.Fatalf("ran while paused: %+v", r)
	}
	if out, _ := exec.Command("git", "-C", pc, "status", "--porcelain").Output(); !strings.Contains(string(out), "y.md") {
		t.Fatal("committed while paused")
	}

	// The user combines them; it carries on by itself.
	exec.Command("git", "-C", pc, "pull", "-q", "--rebase").Run()
	write(t, pc, "x.md", "phone and pc\n")
	git(t, pc, "add", "pages/x.md")
	git(t, pc, "-c", "core.editor=true", "rebase", "--continue")
	if r := at(21 * time.Minute); r.IsErr {
		t.Fatalf("after fixing it: %+v", r)
	}
	git(t, phone, "pull", "-q", "--ff-only")
	if b, _ := os.ReadFile(filepath.Join(phone, "pages", "x.md")); string(b) != "phone and pc\n" {
		t.Errorf("phone has %q", b)
	}
}

func TestSyncInDriveFolder(t *testing.T) {
	setupGit(t)
	dir := filepath.Join(t.TempDir(), "OneDrive", "KatNotes")
	write(t, dir, "x.md", "x\n")
	s, err := Sync(dir, t0, nil)
	if err != nil || s.Cloud != "OneDrive" || !strings.Contains(s.String(), "nothing to do") {
		t.Fatalf("no git: %q, %v", s, err)
	}
	if r := (&Auto{}).Tick(dir, true, t0, nil); r != (Result{}) {
		t.Errorf("automatic, no git: %+v", r)
	}
	git(t, dir, "init", "-q")
	if r := (&Auto{}).Tick(dir, true, t0, nil); !r.IsErr || !strings.Contains(r.Status, "damage") {
		t.Errorf("automatic, with git: %+v", r)
	}
	s, err = Sync(dir, t0, nil)
	if err != nil || s.Committed != 1 || !strings.Contains(s.String(), "warning") {
		t.Errorf("with git: %q, %v", s, err)
	}
	plain := t.TempDir()
	if _, err := Sync(plain, t0, nil); !errors.Is(err, gitsync.ErrNotRepo) {
		t.Errorf("plain folder: %v", err)
	}
}

// A fetch can finish after an editor has opened a note. The sync must leave
// the files alone then, or the editor saves its old copy over the new one.
func TestHeldSyncTouchesNothing(t *testing.T) {
	setupGit(t)
	base := t.TempDir()
	remote, phone, pc := filepath.Join(base, "r.git"), filepath.Join(base, "phone"), filepath.Join(base, "pc")
	git(t, base, "init", "-q", "--bare", "-b", "main", remote)
	git(t, base, "clone", "-q", remote, phone)
	git(t, phone, "checkout", "-q", "-b", "main")
	write(t, phone, "x.md", "start\n")
	git(t, phone, "add", ".")
	git(t, phone, "commit", "-q", "-m", "start")
	git(t, phone, "push", "-q", "-u", "origin", "main")
	git(t, base, "clone", "-q", remote, pc)
	write(t, phone, "x.md", "phone\n")
	git(t, phone, "commit", "-q", "-am", "katnotes-mobile sync")
	git(t, phone, "push", "-q")

	a := &Auto{}
	read := func() string {
		b, _ := os.ReadFile(filepath.Join(pc, "pages", "x.md"))
		return string(b)
	}
	a.Hold()
	if r := a.Tick(pc, true, t0, nil); r != (Result{}) || read() != "start\n" {
		t.Fatalf("held: %+v, note %q", r, read())
	}
	if _, err := Sync(pc, t0, a.Guard); !errors.Is(err, gitsync.ErrHeld) {
		t.Fatalf(":sync while held = %v", err)
	}
	a.Release()
	if r := a.Tick(pc, true, t0.Add(Poll), nil); !r.Changed || read() != "phone\n" {
		t.Fatalf("released: %+v, note %q", r, read())
	}
	a.Close()
	a.Close() // must not hang
}
