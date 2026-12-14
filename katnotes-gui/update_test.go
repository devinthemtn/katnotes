package main

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestNewerThan(t *testing.T) {
	for _, c := range []struct {
		latest, current string
		want            bool
	}{
		{"v1.14.0", "v1.13.0", true},
		{"v1.13.1", "v1.13.0", true},
		{"v2.0.0", "v1.99.9", true},
		{"v1.13.0", "v1.13.0", false},
		{"v1.13.0", "v1.13.0-4-gabc123-dirty", false},
		{"v1.14.0", "v1.13.0-4-gabc123-dirty", true},
		{"v1.12.0", "v1.13.0", false},
		{"v1.14.0", "dev", false},
		{"v1.14.0", "65b538e", false},
	} {
		if got := newerThan(c.latest, c.current); got != c.want {
			t.Errorf("newerThan(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func writeTarball(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	f.Close()
}

func TestInstallTarball(t *testing.T) {
	src := filepath.Join(t.TempDir(), "rel.tar.gz")
	writeTarball(t, src, map[string]string{"katnotes": "new cli", "katnotes-gui": "new gui", "README": "x"})

	// katnotes beside the GUI is replaced too.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "katnotes-gui"), []byte("old gui"), 0o755)
	os.WriteFile(filepath.Join(dir, "katnotes"), []byte("old cli"), 0o755)
	if err := installTarball(src, dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"katnotes-gui": "new gui", "katnotes": "new cli"} {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		if string(b) != want {
			t.Errorf("%s = %q, want %q", name, b, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "README")); err == nil {
		t.Error("README was installed")
	}

	// No katnotes there: it isn't added.
	dir = t.TempDir()
	os.WriteFile(filepath.Join(dir, "katnotes-gui"), []byte("old gui"), 0o755)
	if err := installTarball(src, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "katnotes")); err == nil {
		t.Error("katnotes was added")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Errorf("left %d files, want 1", len(ents))
	}

	// A tarball without the GUI changes nothing.
	bad := filepath.Join(t.TempDir(), "bad.tar.gz")
	writeTarball(t, bad, map[string]string{"katnotes": "new cli"})
	dir = t.TempDir()
	os.WriteFile(filepath.Join(dir, "katnotes"), []byte("old cli"), 0o755)
	if err := installTarball(bad, dir); err == nil {
		t.Error("no error for a tarball without katnotes-gui")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "katnotes")); string(b) != "old cli" {
		t.Errorf("katnotes = %q after a failed update", b)
	}
}
