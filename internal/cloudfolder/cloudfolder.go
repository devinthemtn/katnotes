// Package cloudfolder recognizes folders that the OneDrive or Google Drive
// app keeps in sync.
package cloudfolder

import (
	"os"
	"path/filepath"
	"strings"
)

// The services Detect knows.
const (
	OneDrive    = "OneDrive"
	GoogleDrive = "Google Drive"
)

// Detect returns the service that syncs dir, or "" when none seems to. It
// goes by the folder names the drive apps use and by the variables OneDrive
// sets on Windows, so a drive folder with a name of its own isn't found.
func Detect(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if s := detect(dir, os.Getenv); s != "" {
		return s
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil && real != dir {
		return detect(real, os.Getenv)
	}
	return ""
}

func detect(path string, getenv func(string) string) string {
	parts := split(path)
	for _, k := range []string{"OneDrive", "OneDriveConsumer", "OneDriveCommercial"} {
		if root := split(getenv(k)); len(root) > 0 && hasPrefix(parts, root) {
			return OneDrive
		}
	}
	for i, p := range parts {
		p = strings.ToLower(p)
		inCloudStorage := i > 0 && strings.EqualFold(parts[i-1], "CloudStorage") // macOS
		switch {
		case p == "onedrive", strings.HasPrefix(p, "onedrive - "), inCloudStorage && strings.HasPrefix(p, "onedrive-"):
			return OneDrive
		case p == "google drive", p == "googledrive", p == "my drive", inCloudStorage && strings.HasPrefix(p, "googledrive-"):
			return GoogleDrive
		}
	}
	return ""
}

// split returns the names in a path; either slash separates them, as WSL and
// Windows paths both turn up.
func split(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' })
}

func hasPrefix(parts, prefix []string) bool {
	if len(parts) < len(prefix) {
		return false
	}
	for i := range prefix {
		if !strings.EqualFold(parts[i], prefix[i]) {
			return false
		}
	}
	return true
}
