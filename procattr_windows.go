package main

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a program that vimframe runs from opening a console window
// (vimframe itself has none).
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
