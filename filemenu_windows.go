package main

import (
	"os/exec"
	"syscall"
)

// revealInManager opens Explorer with the entry selected.
func revealInManager(path string, isDir bool) error {
	// The command line is built by hand: Explorer wants /select,"path" as it
	// is, not quoted as one argument.
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	// Explorer gives back 1 even when it works, so only the start counts.
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
