// Package gitsync commits, pulls and pushes the notes folder when it is (or
// is inside) a git repository. Everything is limited to that folder, so a
// notes folder inside a bigger repo only commits its own files.
package gitsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Timeout bounds each git command (network ones included).
var Timeout = 60 * time.Second

// errTimeout marks a git command that ran out of time.
var errTimeout = errors.New("timed out")

// ErrNotRepo means the folder isn't in a git work tree.
var ErrNotRepo = errors.New("notes folder is not a git repository: run git init there to use sync")

// ErrUnfinished means git is in the middle of a rebase or merge, or files
// still have conflicts. Committing then would save conflict markers as notes.
var ErrUnfinished = errors.New("git has an unfinished rebase or merge here: fix any conflicts, then finish it (git status in the notes folder shows how) before syncing")

// ConflictError means the pull was undone because the same lines changed on
// both sides. The notes are as they were before it, with the local changes
// committed.
type ConflictError struct {
	Upstream string
	Files    []string // relative to the repository root
}

func (e *ConflictError) Error() string {
	what := "changes here"
	if len(e.Files) > 0 {
		what = strings.Join(e.Files, ", ")
	}
	return fmt.Sprintf("sync: %s conflicts with %s, so nothing was pulled or pushed. Your changes are committed and your notes are untouched. To combine them, run git pull --rebase in the notes folder and fix the conflicts", what, e.Upstream)
}

// Repo is a notes folder inside a git work tree.
type Repo struct {
	Dir    string
	prefix string // Dir relative to the repo root, with a trailing slash ("" at the root)
}

// Open checks that dir is in a git work tree.
func Open(dir string) (*Repo, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, errors.New("git is not installed")
	}
	r := &Repo{Dir: dir}
	out, err := r.git("rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(out) != "true" {
		return nil, ErrNotRepo
	}
	if r.prefix, err = r.git("rev-parse", "--show-prefix"); err != nil {
		return nil, err
	}
	r.prefix = strings.TrimSpace(r.prefix)
	return r, nil
}

func (r *Repo) git(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", r.Dir, "-c", "core.quotepath=off"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=", "SSH_ASKPASS=", "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", fmt.Errorf("git %s: %w after %s", args[0], errTimeout, Timeout)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return stdout.String(), fmt.Errorf("git %s: %s", args[0], msg)
	}
	return stdout.String(), nil
}

// Change is one changed file, relative to Dir.
type Change struct {
	Code string `json:"code"` // porcelain XY status, e.g. " M", "??", "D "
	Path string `json:"path"`
}

// Status lists uncommitted changes under Dir.
func (r *Repo) Status() ([]Change, error) {
	// -z: NUL-separated and never quoted, so any file name reads back as is.
	out, err := r.git("status", "--porcelain=v1", "-z", "--untracked-files=all", "--", ".")
	if err != nil {
		return nil, err
	}
	var cs []Change
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		l := fields[i]
		if len(l) < 4 {
			continue
		}
		code := l[:2]
		if code[0] == 'R' || code[0] == 'C' {
			i++ // a rename or copy is followed by its old path; keep the new one
		}
		cs = append(cs, Change{Code: code, Path: strings.TrimPrefix(l[3:], r.prefix)})
	}
	return cs, nil
}

// Summary says what Sync did.
type Summary struct {
	Committed int    `json:"committed"` // files in the new commit (0: nothing to commit)
	Upstream  string `json:"upstream"`  // e.g. "origin/main"; "" when the branch has none
	Pulled    bool   `json:"pulled"`    // the pull brought in commits
	Pushed    bool   `json:"pushed"`
}

func (s Summary) String() string {
	var parts []string
	if s.Committed > 0 {
		parts = append(parts, fmt.Sprintf("committed %d file(s)", s.Committed))
	} else {
		parts = append(parts, "nothing to commit")
	}
	if s.Upstream == "" {
		parts = append(parts, "no upstream branch, so nothing pulled or pushed (git push -u <remote> <branch> once)")
	} else {
		if s.Pulled {
			parts = append(parts, "pulled changes from "+s.Upstream)
		} else {
			parts = append(parts, "up to date with "+s.Upstream)
		}
		if s.Pushed {
			parts = append(parts, "pushed")
		}
	}
	return "sync: " + strings.Join(parts, " · ")
}

// Sync commits every change under Dir (message "katnotes sync <time>"),
// then, when the branch has an upstream, pulls with rebase and pushes. A pull
// that stops on a conflict is undone (ConflictError), and nothing is done
// while an earlier rebase or merge is unfinished (ErrUnfinished).
func (r *Repo) Sync(now time.Time) (Summary, error) { return r.SyncWith(now, nil) }

// SyncWith is Sync for apps that write notes meanwhile. exclusive runs the
// step that commits and rewrites files, so the app can hold its own lock for
// just that; the slow network steps before and after it run outside. If it
// returns without running the step, the sync stops with ErrHeld. nil runs the
// step as is.
func (r *Repo) SyncWith(now time.Time, exclusive func(step func())) (Summary, error) {
	var s Summary
	unlock, err := r.lock()
	if err != nil {
		return s, err
	}
	defer unlock()
	if err := r.unfinished(); err != nil {
		return s, err
	}
	// A failed fetch (offline, no access…) still leaves the changes committed.
	up, fetchErr := r.upstream()
	if fetchErr == nil && up != "" {
		_, fetchErr = r.git("fetch", "-q")
	}
	if exclusive == nil {
		exclusive = func(step func()) { step() }
	}
	err = ErrHeld
	exclusive(func() { err = r.commitAndRebase(&s, now, up, fetchErr == nil) })
	if errors.Is(err, ErrHeld) {
		return s, err
	}
	if err = errors.Join(err, fetchErr); err != nil || up == "" {
		return s, err // no upstream: a local-only repo is fine
	}
	ahead, err := r.count("@{u}..HEAD")
	if err == nil && ahead > 0 {
		if _, err := r.git("push", "-q"); err != nil {
			return s, err
		}
		s.Pushed = true
	}
	return s, nil
}

// commitAndRebase is the local part of a sync: it commits the changes and,
// with rebase set, puts them on top of what was fetched from up.
func (r *Repo) commitAndRebase(s *Summary, now time.Time, up string, rebase bool) error {
	if err := r.unfinished(); err != nil {
		return err
	}
	cs, err := r.Status()
	if err != nil {
		return err
	}
	if slices.ContainsFunc(cs, Change.unmerged) {
		return ErrUnfinished
	}
	if len(cs) > 0 {
		if _, err := r.git("add", "-A", "--", "."); err != nil {
			return err
		}
		msg := "katnotes sync " + now.Format("2006-01-02 15:04")
		if _, err := r.git("commit", "-q", "-m", msg, "--", "."); err != nil {
			return err
		}
		s.Committed = len(cs)
	}
	s.Upstream = up
	if up == "" || !rebase {
		return nil
	}
	if _, err := r.git("rev-parse", "-q", "--verify", "HEAD"); err != nil {
		// No commits here yet: take the upstream's.
		if _, err := r.git("merge", "-q", "--ff-only", "@{u}"); err != nil {
			return err
		}
		s.Pulled = true
		return nil
	}
	behind, err := r.count("HEAD..@{u}")
	if err != nil || behind == 0 {
		return err
	}
	// As git pull --rebase does it, without fetching again.
	if _, err := r.git("rebase", "-q", "--autostash", "--fork-point", up); err != nil {
		return r.undoPull(up, err)
	}
	s.Pulled = true
	// git succeeds even when the stashed changes don't fit any more.
	if files := r.conflicts(); len(files) > 0 {
		return fmt.Errorf("%w (in %s; git stash also has your version)", ErrUnfinished, strings.Join(files, ", "))
	}
	return nil
}

// count counts the commits in a range.
func (r *Repo) count(revs string) (int, error) {
	out, err := r.git("rev-list", "--count", revs)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(out))
}

// Settled reports whether nothing is left to combine: no unfinished rebase
// or merge, and everything fetched from the upstream is in the branch.
func (r *Repo) Settled() bool {
	if r.unfinished() != nil || len(r.conflicts()) > 0 {
		return false
	}
	up, err := r.upstream()
	if err != nil || up == "" {
		return err == nil
	}
	behind, err := r.count("HEAD..@{u}")
	return err == nil && behind == 0
}

// GitDir is the full path of the repository's git directory.
func (r *Repo) GitDir() (string, error) {
	out, err := r.git("rev-parse", "--absolute-git-dir")
	return strings.TrimRight(out, "\r\n"), err
}

// ErrHeld means the app kept the sync from touching the notes.
var ErrHeld = errors.New("a note is being edited in another program: sync again once it's closed")

// ErrBusy means another KatNotes app is syncing the same folder.
var ErrBusy = errors.New("another KatNotes sync is running: try again in a moment")

// lock keeps the apps from syncing the same repository at once, by locking a
// file in the git directory. The system drops the lock if the app dies.
func (r *Repo) lock() (unlock func(), err error) {
	p, err := r.gitPath("katnotes-sync.lock")
	if err != nil {
		return nil, err
	}
	return lockFile(p)
}

// unmerged reports whether the file has a conflict that isn't resolved.
func (c Change) unmerged() bool {
	return strings.Contains(c.Code, "U") || c.Code == "AA" || c.Code == "DD"
}

// unfinished returns ErrUnfinished while git is in the middle of something.
func (r *Repo) unfinished() error {
	busy, err := r.inProgress("rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD")
	if err == nil && busy {
		return ErrUnfinished
	}
	return err
}

// gitPath is the path of a file in the git directory.
func (r *Repo) gitPath(name string) (string, error) {
	p, err := r.git("rev-parse", "--git-path", name)
	if err != nil {
		return "", err
	}
	p = strings.TrimRight(p, "\r\n")
	if !filepath.IsAbs(p) {
		p = filepath.Join(r.Dir, p)
	}
	return p, nil
}

// conflicts lists the files with unresolved conflicts, relative to the
// repository root.
func (r *Repo) conflicts() []string {
	out, _ := r.git("diff", "--name-only", "--diff-filter=U", "-z")
	return strings.FieldsFunc(out, func(c rune) bool { return c == 0 })
}

// inProgress reports whether any of names exists in the git directory; git
// keeps these files while a rebase, merge and so on is unfinished.
func (r *Repo) inProgress(names ...string) (bool, error) {
	for _, name := range names {
		p, err := r.gitPath(name)
		if err != nil {
			return false, err
		}
		if _, err := os.Stat(p); err == nil {
			return true, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}

// undoPull puts the notes back after a failed pull. Sync starts with no
// rebase in progress, so one that is there now is the pull's own.
func (r *Repo) undoPull(upstream string, pullErr error) error {
	busy, err := r.inProgress("rebase-merge", "rebase-apply")
	if err != nil {
		return errors.Join(pullErr, err)
	}
	if !busy {
		return pullErr // offline, no access…: nothing was changed
	}
	files := r.conflicts()
	if _, err := r.git("rebase", "--abort"); err != nil {
		return fmt.Errorf("%w; undoing the pull failed too: %w", pullErr, err)
	}
	if len(files) == 0 {
		return pullErr // stopped for another reason, such as a timeout
	}
	return &ConflictError{Upstream: upstream, Files: files}
}

// upstream is the current branch's upstream, e.g. "origin/main", or "" when
// it has none, HEAD is detached, or the upstream branch doesn't exist yet
// (a clone of an empty remote). Only a timeout is an error.
func (r *Repo) upstream() (string, error) {
	up, err := r.git("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if errors.Is(err, errTimeout) {
		return "", err
	}
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(up), nil
}
