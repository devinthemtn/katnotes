// Package autosync syncs the notes folder: once on request (Sync), or by
// itself while an app is open (Auto).
package autosync

import (
	"errors"
	"time"

	"github.com/devinthemtn/katnotes/internal/cloudfolder"
	"github.com/devinthemtn/katnotes/internal/gitsync"
)

// Summary says what Sync did.
type Summary struct {
	gitsync.Summary
	// Cloud is the drive service whose app syncs the folder, if any.
	Cloud string `json:"cloud,omitempty"`
	// Warning is about the setup; the sync itself worked.
	Warning string `json:"warning,omitempty"`
}

func (s Summary) String() string {
	if s.Cloud != "" && s.Warning == "" {
		return "sync: the " + s.Cloud + " app syncs this folder, so there's nothing to do here"
	}
	out := s.Summary.String()
	if s.Warning != "" {
		out += " · " + s.Warning
	}
	return out
}

// Sync syncs dir with git. In a OneDrive or Google Drive folder without git
// it does nothing, as the drive's app does the work. exclusive is as in
// gitsync.Repo.SyncWith.
func Sync(dir string, now time.Time, exclusive func(step func())) (Summary, error) {
	var s Summary
	repo, err := gitsync.Open(dir)
	if err != nil {
		// Without git installed the drive's app still syncs the folder.
		if s.Cloud = cloudfolder.Detect(dir); s.Cloud != "" {
			return s, nil
		}
		return s, err
	}
	if s.Cloud = gitInCloud(repo); s.Cloud != "" {
		s.Warning = cloudGitWarning(s.Cloud)
	}
	s.Summary, err = repo.SyncWith(now, exclusive)
	return s, err
}

// gitInCloud returns the drive service that syncs the repository's git
// directory, or "".
func gitInCloud(repo *gitsync.Repo) string {
	dir, err := repo.GitDir()
	if err != nil {
		return ""
	}
	return cloudfolder.Detect(dir)
}

func cloudGitWarning(service string) string {
	return "warning: the .git folder is inside " + service + ", which can damage it. Use either git or " + service + " for these notes, not both"
}

// needsUser reports whether err stays until someone combines the changes.
func needsUser(err error) bool {
	var ce *gitsync.ConflictError
	return errors.As(err, &ce) || errors.Is(err, gitsync.ErrUnfinished)
}
