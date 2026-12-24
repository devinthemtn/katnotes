package notes

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSaveKeepsPermissionsAndSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions and symlinks")
	}
	s := New(t.TempDir())
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(t.TempDir(), "real.md")
	files := map[string]os.FileMode{s.Path(KindPage, "plain"): 0o644, s.Path(KindPage, "private"): 0o600, real: 0o640}
	for p, mode := range files {
		if err := os.WriteFile(p, []byte("---\ntitle: T\n---\nold\n"), mode); err != nil {
			t.Fatal(err)
		}
		os.Chmod(p, mode) // whatever the umask
	}
	if err := os.Symlink(real, s.Path(KindPage, "linked")); err != nil {
		t.Fatal(err)
	}
	perm := func(p string, want os.FileMode) {
		t.Helper()
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != want {
			t.Errorf("%s: mode %o, want %o", filepath.Base(p), fi.Mode().Perm(), want)
		}
	}
	link := func(id, body string) {
		t.Helper()
		fi, err := os.Lstat(s.Path(KindPage, id))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s is no longer a symlink", id)
		}
		if data, _ := os.ReadFile(real); !strings.Contains(string(data), body) {
			t.Errorf("the linked file wasn't written: %q", data)
		}
	}
	for _, id := range []string{"plain", "private", "linked"} {
		n, err := s.Get(KindPage, id)
		if err != nil {
			t.Fatal(err)
		}
		n.Body = "new\n"
		if err := s.Save(n); err != nil {
			t.Fatal(err)
		}
	}
	perm(s.Path(KindPage, "plain"), 0o644)
	perm(s.Path(KindPage, "private"), 0o600)
	perm(real, 0o640)
	link("linked", "new\n")

	// Renaming keeps them too.
	for _, r := range [][2]string{{"plain", "Plain two"}, {"linked", "Linked two"}} {
		if _, _, err := s.Rename(KindPage, r[0], r[1]); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(s.Path(KindPage, r[0])); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", r[0], err)
		}
	}
	perm(s.Path(KindPage, "plain-two"), 0o644)
	link("linked-two", "title: Linked two")
}
