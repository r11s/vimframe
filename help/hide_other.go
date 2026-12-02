//go:build !windows

// hide_other.go: nothing to do outside of Windows.

package help

import "os/exec"

func hideWindow(*exec.Cmd) {}
