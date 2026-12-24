//go:build !windows

package editor

import "errors"

// HasTextApp reports whether OpenAsText works on this system.
const HasTextApp = false

// OpenAsText is Windows-only; see textapp_windows.go.
func OpenAsText(string) error { return errors.New("no default text app on this system") }
