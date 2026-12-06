//go:build !windows

package setup

import "os/exec"

// hide does nothing on Linux and macOS.
func hide(*exec.Cmd) {}
