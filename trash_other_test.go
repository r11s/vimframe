//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSandboxed: a Snap is recognized by SNAP together with the place of the
// program, not by SNAP alone (a terminal inside a Snap passes it on).
func TestSandboxed(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	if _, err := os.Stat("/.flatpak-info"); err == nil {
		t.Skip("this test runs in a Flatpak")
	}
	t.Setenv("SNAP", "")
	if sandboxed() {
		t.Error("no SNAP: not a sandbox")
	}
	t.Setenv("SNAP", "/snap/other/12")
	if sandboxed() {
		t.Error("SNAP of another program: not a sandbox")
	}
	t.Setenv("SNAP", filepath.Dir(exe))
	if !sandboxed() {
		t.Error("the program lies in SNAP: a sandbox")
	}
}
