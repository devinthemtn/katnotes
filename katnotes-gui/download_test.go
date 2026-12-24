package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A slow download goes on as long as data arrives; one that stops is given up.
func TestDownloadSlowAndStalled(t *testing.T) {
	old := stallTimeout
	stallTimeout = 300 * time.Millisecond
	defer func() { stallTimeout = old }()

	quit := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for range 10 { // 600 ms in all, twice stallTimeout
			w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			time.Sleep(60 * time.Millisecond)
		}
		if r.URL.Path == "/stall" {
			select {
			case <-quit:
			case <-r.Context().Done():
			}
		}
	}))
	defer srv.Close()
	defer close(quit)

	sum := sha256.Sum256([]byte("xxxxxxxxxx"))
	want := hex.EncodeToString(sum[:])
	file := filepath.Join(t.TempDir(), "f")
	if err := download(srv.URL+"/slow", file, want); err != nil {
		t.Fatalf("slow download: %v", err)
	}
	if b, _ := os.ReadFile(file); string(b) != "xxxxxxxxxx" {
		t.Fatalf("got %q", b)
	}
	if err := download(srv.URL+"/stall", file, want); !errors.Is(err, errStalled) {
		t.Fatalf("stalled download = %v, want errStalled", err)
	}
}
