// hide_windows.go: no console window for the short Vim run on Windows.

package help

import (
	"os/exec"
	"syscall"
)

// createNoWindow is the Windows flag CREATE_NO_WINDOW.
const createNoWindow = 0x08000000

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
