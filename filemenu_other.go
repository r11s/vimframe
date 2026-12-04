//go:build !windows && !darwin

package main

import (
	"os/exec"
	"path/filepath"
)

// revealInManager opens the folder of the entry (or the folder itself) in the
// file manager. There is no common way to select the entry.
func revealInManager(path string, isDir bool) error {
	if !isDir {
		path = filepath.Dir(path)
	}
	cmd := exec.Command("xdg-open", path)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // do not wait, xdg-open can run as long as the file manager
	return nil
}
