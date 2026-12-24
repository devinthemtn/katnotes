package main

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// releasesAPI is the GitHub endpoint for the newest published release.
const releasesAPI = "https://api.github.com/repos/devinthemtn/katnotes/releases/latest"

// UpdateInfo is what CheckUpdate found.
type UpdateInfo struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	// Newer is true when Latest is newer than Current. A dev build is never
	// told it is behind: there is nothing to compare.
	Newer bool `json:"newer"`
	// CanInstall is true when this platform can install the update itself
	// (Linux tarball, Windows installer). Otherwise ReleaseURL is the way.
	CanInstall bool   `json:"canInstall"`
	ReleaseURL string `json:"releaseUrl"`
}

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type ghRelease struct {
	Tag    string    `json:"tag_name"`
	URL    string    `json:"html_url"`
	Assets []ghAsset `json:"assets"`
}

var (
	updateMu    sync.Mutex
	cachedRel   *ghRelease
	cachedRelAt time.Time
	// No overall timeout: a slow download may take as long as it needs, as
	// long as data keeps coming (see get).
	updateClient = &http.Client{}
	checkTimeout = 30 * time.Second
	stallTimeout = time.Minute
)

// latestRelease fetches the newest release, reusing a result from the last
// ten minutes so reopening help doesn't spend GitHub's rate limit.
func latestRelease(ctx context.Context, fresh bool) (*ghRelease, error) {
	updateMu.Lock()
	defer updateMu.Unlock()
	if !fresh && cachedRel != nil && time.Since(cachedRelAt) < 10*time.Minute {
		return cachedRel, nil
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "katnotes-gui")
	resp, err := updateClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("checking for updates: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("checking for updates: GitHub answered %s", resp.Status)
	}
	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("checking for updates: %w", err)
	}
	cachedRel, cachedRelAt = &rel, time.Now()
	return &rel, nil
}

// parseVersion reads x.y.z from a tag or a git describe string
// (v1.12.0, 1.12.0, v1.12.0-3-gabc123-dirty). ok is false for "dev".
func parseVersion(v string) (n [3]int, ok bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// newerThan reports whether latest is a higher x.y.z than current.
func newerThan(latest, current string) bool {
	l, ok1 := parseVersion(latest)
	c, ok2 := parseVersion(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// assetName is the release file this platform installs from, or "".
func assetName(tag string) string {
	switch {
	case runtime.GOOS == "linux" && runtime.GOARCH == "amd64":
		return "katnotes_" + tag + "_linux_amd64.tar.gz"
	case runtime.GOOS == "windows" && runtime.GOARCH == "amd64":
		return "KatNotes-" + tag + "-windows-amd64-setup.exe"
	}
	return ""
}

func findAsset(rel *ghRelease, name string) *ghAsset {
	for i := range rel.Assets {
		if rel.Assets[i].Name == name {
			return &rel.Assets[i]
		}
	}
	return nil
}

// CheckUpdate asks GitHub for the newest release. fresh skips the
// ten-minute cache.
func (s *NotesService) CheckUpdate(fresh bool) (UpdateInfo, error) {
	rel, err := latestRelease(context.Background(), fresh)
	if err != nil {
		return UpdateInfo{Current: version}, err
	}
	name := assetName(rel.Tag)
	return UpdateInfo{
		Current:    version,
		Latest:     rel.Tag,
		Newer:      newerThan(rel.Tag, version),
		CanInstall: name != "" && findAsset(rel, name) != nil && findAsset(rel, "SHA256SUMS") != nil,
		ReleaseURL: rel.URL,
	}, nil
}

// InstallUpdate downloads the newest release, checks it against the
// release's SHA256SUMS and installs it. On Linux it replaces katnotes-gui
// (and katnotes beside it) and restarts; on Windows it starts the
// installer. Either way the app then quits.
func (s *NotesService) InstallUpdate() error {
	rel, err := latestRelease(context.Background(), false)
	if err != nil {
		return err
	}
	if !newerThan(rel.Tag, version) {
		return fmt.Errorf("katnotes-gui %s is already the newest", version)
	}
	name := assetName(rel.Tag)
	asset := findAsset(rel, name)
	sums := findAsset(rel, "SHA256SUMS")
	if name == "" || asset == nil || sums == nil {
		return fmt.Errorf("no %s/%s download in %s: get it from %s", runtime.GOOS, runtime.GOARCH, rel.Tag, rel.URL)
	}

	want, err := fetchChecksum(sums.URL, name)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "katnotes-update-")
	if err != nil {
		return err
	}
	file := filepath.Join(tmp, name)
	if err := download(asset.URL, file, want); err != nil {
		os.RemoveAll(tmp)
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}

	if runtime.GOOS == "windows" {
		// The installer replaces the running exe, so it must outlive us;
		// its Finish page offers to start KatNotes again.
		if err := startInstaller(file, filepath.Dir(exe)); err != nil {
			return fmt.Errorf("starting the installer: %w", err)
		}
	} else {
		defer os.RemoveAll(tmp)
		if err := installTarball(file, filepath.Dir(exe)); err != nil {
			return err
		}
		if err := relaunch(exe); err != nil {
			return fmt.Errorf("updated to %s, but restarting failed (start KatNotes again): %w", rel.Tag, err)
		}
	}
	go func() {
		time.Sleep(300 * time.Millisecond) // let the call return to the page
		if app := application.Get(); app != nil {
			app.Quit()
		}
	}()
	return nil
}

// fetchChecksum returns name's SHA-256 from a SHA256SUMS file.
func fetchChecksum(url, name string) (string, error) {
	resp, err := get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("SHA256SUMS has no line for %s", name)
}

var errStalled = errors.New("the connection stalled")

// stallBody is a response body that gives up when no data arrives for
// stallTimeout.
type stallBody struct {
	io.ReadCloser
	ctx    context.Context
	cancel context.CancelCauseFunc
	timer  *time.Timer
}

func (b *stallBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.timer.Reset(stallTimeout)
	}
	if err != nil && !errors.Is(err, io.EOF) && context.Cause(b.ctx) == errStalled {
		err = errStalled
	}
	return n, err
}

func (b *stallBody) Close() error {
	b.timer.Stop()
	b.cancel(nil)
	return b.ReadCloser.Close()
}

// get requests url. The caller closes the body.
func get(url string) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(context.Background())
	timer := time.AfterFunc(stallTimeout, func() { cancel(errStalled) })
	resp, err := getContext(ctx, url)
	if err != nil {
		timer.Stop()
		cancel(nil)
		return nil, err
	}
	resp.Body = &stallBody{resp.Body, ctx, cancel, timer}
	return resp, nil
}

func getContext(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "katnotes-gui")
	resp, err := updateClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("downloading the update: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("downloading %s: %s", filepath.Base(url), resp.Status)
	}
	return resp, nil
}

// download saves url to path and fails unless its SHA-256 is want.
func download(url, path, want string) error {
	resp, err := get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("downloading the update: %w", err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("the download's checksum doesn't match SHA256SUMS; nothing was changed")
	}
	return nil
}

// installTarball puts katnotes-gui from the release tarball into dir, and
// katnotes too when dir already has it. Each file is written beside its
// target and renamed over it, which is safe while the old one runs.
func installTarball(tarball, dir string) error {
	f, err := os.Open(tarball)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)

	type staged struct{ tmp, dst string }
	var done []staged
	gotGUI := false
	cleanup := func() {
		for _, s := range done {
			os.Remove(s.tmp)
		}
	}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			cleanup()
			return fmt.Errorf("reading the update: %w", err)
		}
		base := filepath.Base(h.Name)
		if h.Typeflag != tar.TypeReg || (base != "katnotes-gui" && base != "katnotes") {
			continue
		}
		dst := filepath.Join(dir, base)
		if base == "katnotes" {
			if _, err := os.Stat(dst); err != nil {
				continue // the CLI lives elsewhere (or isn't installed): leave it
			}
		}
		tmp, err := os.CreateTemp(dir, "."+base+"-update-")
		if err != nil {
			cleanup()
			return fmt.Errorf("can't write to %s (installed by a package manager? update it there): %w", dir, err)
		}
		_, err = io.Copy(tmp, tr)
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			err = os.Chmod(tmp.Name(), 0o755)
		}
		done = append(done, staged{tmp.Name(), dst})
		gotGUI = gotGUI || base == "katnotes-gui"
		if err != nil {
			cleanup()
			return fmt.Errorf("writing %s: %w", base, err)
		}
	}
	if !gotGUI {
		cleanup()
		return errors.New("the update has no katnotes-gui in it")
	}
	for _, s := range done {
		if err := os.Rename(s.tmp, s.dst); err != nil {
			cleanup()
			return fmt.Errorf("replacing %s: %w", s.dst, err)
		}
	}
	return nil
}
