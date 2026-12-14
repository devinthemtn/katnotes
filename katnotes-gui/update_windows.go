package main

import (
	"fmt"
	"os/exec"
	"syscall"
)

// startInstaller runs the NSIS installer, pointed at the folder this exe
// is in. NSIS wants /D= last and unquoted, which exec.Command's quoting
// would break, so the command line is written out here.
func startInstaller(setup, dir string) error {
	cmd := exec.Command(setup)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: fmt.Sprintf(`"%s" /D=%s`, setup, dir)}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func relaunch(string) error { return nil }
