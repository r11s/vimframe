package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// trashAvailable: the Finder is always there.
func trashAvailable() bool { return true }

// moveToTrash lets the Finder do it, so "Put Back" works. The first time macOS
// asks whether VimFrame may control the Finder.
func moveToTrash(path string) error {
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(path)
	script := `tell application "Finder" to delete POSIX file "` + quoted + `"`
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("Finder: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
