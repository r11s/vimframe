//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// sandboxed reports whether vimframe runs as a Snap or a Flatpak. There the
// trash of the system is out of reach: a Snap moves the entry into a folder of
// its own that the user does not see (as VS Code does as a Snap).
func sandboxed() bool {
	// SNAP alone is not enough: a terminal inside a Snap passes it on to every
	// program. The program itself must lie in the Snap.
	if snap := os.Getenv("SNAP"); snap != "" {
		if exe, err := os.Executable(); err == nil && strings.HasPrefix(exe, snap+"/") {
			return true
		}
	}
	_, err := os.Stat("/.flatpak-info")
	return err == nil
}

// trashTool returns the command that moves an entry to the trash, with its
// arguments before the path, or nil.
func trashTool() []string {
	if _, err := exec.LookPath("gio"); err == nil {
		return []string{"gio", "trash", "--"}
	}
	if _, err := exec.LookPath("trash-put"); err == nil {
		return []string{"trash-put", "--"}
	}
	return nil
}

// trashAvailable reports whether the trash can be used.
func trashAvailable() bool {
	return !sandboxed() && trashTool() != nil
}

// moveToTrash moves the entry to the trash of the desktop (gio, or trash-put
// of trash-cli).
func moveToTrash(path string) error {
	tool := trashTool()
	if tool == nil {
		return fmt.Errorf("no trash tool (gio or trash-put)")
	}
	out, err := exec.Command(tool[0], append(tool[1:], path)...).CombinedOutput()
	if err != nil {
		if text := strings.TrimSpace(string(out)); text != "" {
			return fmt.Errorf("%s: %s", tool[0], text)
		}
		return fmt.Errorf("%s: %w", tool[0], err)
	}
	return nil
}
