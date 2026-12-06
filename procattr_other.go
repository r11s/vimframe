//go:build !windows

package main

import "os/exec"

// hideWindow does nothing here; only Windows opens a console window.
func hideWindow(cmd *exec.Cmd) {}
