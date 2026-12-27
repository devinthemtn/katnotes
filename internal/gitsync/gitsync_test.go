package gitsync

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func setupEnv(t *testing.T) {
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

func TestNotRepo(t *testing.T) {
	setupEnv(t)
	if _, err := Open(t.TempDir()); !errors.Is(err, ErrNotRepo) {
		t.Fatalf("Open = %v", err)
	}
}

func TestSyncLocalAndRemote(t *testing.T) {
	setupEnv(t)
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	run(t, base, "init", "-q", "--bare", "-b", "main", remote)

	// The notes folder is a subfolder of the repo; files outside it are left alone.
	a := filepath.Join(base, "a")
	run(t, base, "clone", "-q", remote, a)
	run(t, a, "checkout", "-q", "-b", "main")
	notes := filepath.Join(a, "notes")
	os.MkdirAll(filepath.Join(notes, "pages"), 0o755)
	os.WriteFile(filepath.Join(notes, "pages", "x.md"), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(a, "outside.txt"), []byte("o\n"), 0o644)

	r, err := Open(notes)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := r.Status()
	if err != nil || len(cs) != 1 || cs[0].Path != "pages/x.md" || cs[0].Code != "??" {
		t.Fatalf("status = %+v, %v", cs, err)
	}
	now := time.Date(2026, 11, 17, 14, 5, 0, 0, time.Local)

	// No upstream yet: commit only.
	s, err := r.Sync(now)
	if err != nil || s.Committed != 1 || s.Upstream != "" {
		t.Fatalf("local sync = %+v, %v", s, err)
	}
	if log := run(t, a, "log", "--format=%s"); !strings.Contains(log, "katnotes sync 2026-11-17 14:05") {
		t.Fatalf("log: %s", log)
	}
	if st := run(t, a, "status", "--porcelain"); !strings.Contains(st, "outside.txt") {
		t.Fatalf("outside file was committed: %q", st)
	}
	run(t, a, "push", "-q", "-u", "origin", "main")

	// A second clone makes a change; syncing a pulls it and pushes its own.
	b := filepath.Join(base, "b")
	run(t, base, "clone", "-q", remote, b)
	os.WriteFile(filepath.Join(b, "notes", "pages", "y.md"), []byte("y\n"), 0o644)
	run(t, b, "add", ".")
	run(t, b, "commit", "-q", "-m", "from b")
	run(t, b, "push", "-q")

	os.WriteFile(filepath.Join(notes, "pages", "x.md"), []byte("x2\n"), 0o644)
	s, err = r.Sync(now)
	if err != nil || s.Committed != 1 || !s.Pulled || !s.Pushed || s.Upstream != "origin/main" {
		t.Fatalf("remote sync = %+v, %v", s, err)
	}
	if _, err := os.Stat(filepath.Join(notes, "pages", "y.md")); err != nil {
		t.Fatal("pulled file missing")
	}
	if !strings.Contains(s.String(), "pulled changes from origin/main") {
		t.Errorf("summary: %s", s)
	}

	// Nothing new: no commit, nothing pushed.
	s, err = r.Sync(now)
	if err != nil || s.Committed != 0 || s.Pushed || s.Pulled {
		t.Fatalf("idle sync = %+v, %v", s, err)
	}
}

func TestStatusOddNamesAndRenames(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	run(t, dir, "init", "-q", "-b", "main", dir)
	os.MkdirAll(filepath.Join(dir, "pages"), 0o755)
	os.WriteFile(filepath.Join(dir, "pages", "old.md"), []byte("o\n"), 0o644)
	run(t, dir, "add", ".")
	run(t, dir, "commit", "-q", "-m", "first")
	run(t, dir, "mv", "pages/old.md", "pages/new.md")
	os.WriteFile(filepath.Join(dir, "pages", `a "b" c.md`), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "pages", "café.md"), []byte("x\n"), 0o644)

	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := r.Status()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range cs {
		got[c.Path] = c.Code
	}
	want := map[string]string{"pages/new.md": "R ", `pages/a "b" c.md`: "??", "pages/café.md": "??"}
	if len(got) != len(want) {
		t.Fatalf("status = %+v", cs)
	}
	for p, code := range want {
		if got[p] != code {
			t.Errorf("%s: code %q, want %q (all: %+v)", p, got[p], code, cs)
		}
	}
	// No upstream: Sync commits and stops without an error.
	if s, err := r.Sync(time.Now()); err != nil || s.Upstream != "" || s.Committed != 3 {
		t.Errorf("sync = %+v, %v", s, err)
	}
}

// clones returns two clones of one remote, both with page x.md committed.
func clones(t *testing.T) (a, b string) {
	t.Helper()
	setupEnv(t)
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	a, b = filepath.Join(base, "a"), filepath.Join(base, "b")
	run(t, base, "init", "-q", "--bare", "-b", "main", remote)
	run(t, base, "clone", "-q", remote, a)
	run(t, a, "checkout", "-q", "-b", "main")
	writePage(t, a, "start\n")
	run(t, a, "add", ".")
	run(t, a, "commit", "-q", "-m", "start")
	run(t, a, "push", "-q", "-u", "origin", "main")
	run(t, base, "clone", "-q", remote, b)
	return a, b
}

func writePage(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "x.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readPage(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "x.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSyncConflictIsUndone(t *testing.T) {
	a, b := clones(t)
	now := time.Now()
	ra, _ := Open(a)
	rb, err := Open(b)
	if err != nil {
		t.Fatal(err)
	}
	writePage(t, a, "from a\n")
	if _, err := ra.Sync(now); err != nil {
		t.Fatal(err)
	}
	writePage(t, b, "from b\n")
	// Every try reports it, and none leaves markers or a rebase behind.
	for range 2 {
		_, err := rb.Sync(now)
		var ce *ConflictError
		if !errors.As(err, &ce) || len(ce.Files) != 1 || ce.Files[0] != "x.md" {
			t.Fatalf("Sync = %v, want a conflict in x.md", err)
		}
		if got := readPage(t, b); got != "from b\n" {
			t.Fatalf("note after the conflict: %q", got)
		}
		if br := strings.TrimSpace(run(t, b, "symbolic-ref", "--short", "HEAD")); br != "main" {
			t.Fatalf("on %q", br)
		}
		if n := strings.TrimSpace(run(t, b, "rev-list", "--count", "HEAD")); n != "2" {
			t.Fatalf("%s commits, want 2", n)
		}
	}
	if st := run(t, b, "status", "--porcelain"); st != "" {
		t.Fatalf("status: %q", st)
	}
}

func TestSyncRefusesUnfinishedRebase(t *testing.T) {
	a, b := clones(t)
	writePage(t, a, "from a\n")
	run(t, a, "commit", "-q", "-am", "a")
	run(t, a, "push", "-q")
	writePage(t, b, "from b\n")
	run(t, b, "commit", "-q", "-am", "b")
	if err := exec.Command("git", "-C", b, "pull", "-q", "--rebase").Run(); err == nil {
		t.Fatal("the pull should conflict")
	}
	head := run(t, b, "rev-parse", "HEAD")
	r, _ := Open(b)
	check := func() {
		t.Helper()
		if _, err := r.Sync(time.Now()); !errors.Is(err, ErrUnfinished) {
			t.Fatalf("Sync = %v, want ErrUnfinished", err)
		}
		if got := run(t, b, "rev-parse", "HEAD"); got != head {
			t.Fatal("Sync committed during a rebase")
		}
	}
	check()
	// Resolved but not continued: still the user's rebase to finish.
	writePage(t, b, "both\n")
	run(t, b, "add", ".")
	check()
	run(t, b, "-c", "core.editor=true", "rebase", "--continue")
	if s, err := r.Sync(time.Now()); err != nil || !s.Pushed {
		t.Fatalf("after finishing: %+v, %v", s, err)
	}
}

func TestSyncOfflineStillCommits(t *testing.T) {
	_, b := clones(t)
	run(t, b, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	writePage(t, b, "offline edit\n")
	r, _ := Open(b)
	s, err := r.Sync(time.Now())
	if err == nil || s.Committed != 1 || s.Pushed {
		t.Fatalf("offline sync = %+v, %v", s, err)
	}
	if st := run(t, b, "status", "--porcelain"); st != "" {
		t.Fatalf("status: %q", st)
	}
}

func TestSyncLock(t *testing.T) {
	_, b := clones(t)
	r, _ := Open(b)
	unlock, err := r.lock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Sync(time.Now()); !errors.Is(err, ErrBusy) {
		t.Fatalf("Sync while locked = %v", err)
	}
	unlock()
	// The file stays; only the lock on it counts.
	if _, err := r.Sync(time.Now()); err != nil {
		t.Fatal(err)
	}
}

// Files outside the notes folder are stashed for the rebase. When they no
// longer fit, git itself reports success.
func TestSyncReportsAutostashConflict(t *testing.T) {
	a, b := clones(t)
	for _, d := range []string{a, b} {
		os.MkdirAll(filepath.Join(d, "notes"), 0o755)
		os.WriteFile(filepath.Join(d, "notes", "n.md"), []byte("n\n"), 0o644)
	}
	writePage(t, a, "from a\n")
	run(t, a, "commit", "-q", "-am", "a")
	run(t, a, "push", "-q")
	writePage(t, b, "uncommitted\n")
	r, _ := Open(filepath.Join(b, "notes"))
	s, err := r.Sync(time.Now())
	if !errors.Is(err, ErrUnfinished) || s.Pushed {
		t.Fatalf("Sync = %+v, %v", s, err)
	}
	if r.Settled() {
		t.Error("not settled while x.md has conflicts")
	}
	if !strings.Contains(run(t, b, "stash", "list"), "autostash") {
		t.Error("the uncommitted version is not in the stash")
	}
}

// The phone commits through GitHub's API; to git that is another clone.
func TestSyncWithPhone(t *testing.T) {
	phone, pc := clones(t)
	os.WriteFile(filepath.Join(phone, "phone.md"), []byte("p\n"), 0o644)
	run(t, phone, "add", ".")
	run(t, phone, "commit", "-q", "-m", "katnotes-mobile sync 2026-12-26 10:00")
	run(t, phone, "push", "-q")
	writePage(t, pc, "from pc\n")
	r, _ := Open(pc)
	stepped := 0
	s, err := r.SyncWith(time.Now(), func(step func()) { stepped++; step() })
	if err != nil || !s.Pulled || !s.Pushed || stepped != 1 {
		t.Fatalf("Sync = %+v, %v (%d steps)", s, err, stepped)
	}
	run(t, phone, "pull", "-q", "--ff-only")
	if a, b := run(t, phone, "rev-parse", "HEAD"), run(t, pc, "rev-parse", "HEAD"); a != b {
		t.Errorf("phone at %s, pc at %s", a, b)
	}
	if got := readPage(t, phone); got != "from pc\n" {
		t.Errorf("phone has %q", got)
	}
}
