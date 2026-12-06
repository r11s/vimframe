//go:build windows

package setup

import (
	"os/exec"
	"syscall"
)

// hide keeps a console window from flashing up when the installer starts a
// program.
func hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
