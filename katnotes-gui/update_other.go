//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
)

func startInstaller(string, string) error { return errors.New("only on Windows") }

// relaunch starts exe once this process has exited, so the new instance
// isn't handed to this one as a second launch.
func relaunch(exe string) error {
	cmd := exec.Command("/bin/sh", "-c", `while kill -0 "$1" 2>/dev/null; do sleep 0.2; done; exec "$2"`,
		"sh", strconv.Itoa(os.Getpid()), exe)
	return start(cmd)
}
