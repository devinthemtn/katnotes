package cloudfolder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectPaths(t *testing.T) {
	env := map[string]string{"OneDriveCommercial": `D:\Work Files`}
	for path, want := range map[string]string{
		"/home/me/KatNotes":                                  "",
		"/home/me/onedrive-notes":                            "",
		"/home/me/My Drives/x":                               "",
		"/home/me/OneDrive/KatNotes":                         OneDrive,
		"/mnt/c/Users/me/OneDrive/KatNotes":                  OneDrive,
		`C:\Users\me\OneDrive - Contoso\KatNotes`:            OneDrive,
		`d:\work files\KatNotes`:                             OneDrive,
		`D:\Work Files 2\KatNotes`:                           "",
		"/Users/me/Library/CloudStorage/OneDrive-Personal/n": OneDrive,
		"/Users/me/Library/CloudStorage/GoogleDrive-a@b.c/n": GoogleDrive,
		`G:\My Drive\KatNotes`:                               GoogleDrive,
		"/Users/me/Google Drive/KatNotes":                    GoogleDrive,
	} {
		if got := detect(path, func(k string) string { return env[k] }); got != want {
			t.Errorf("detect(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestDetectFollowsLinks(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "OneDrive", "notes")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if got := Detect(link); got != OneDrive {
		t.Errorf("Detect(link) = %q", got)
	}
}
