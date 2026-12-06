package main

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a program that VimFrame runs from opening a console window
// (VimFrame itself has none).
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
