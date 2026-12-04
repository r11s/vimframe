package main

import "os/exec"

// revealInManager opens the Finder with the entry selected.
func revealInManager(path string, isDir bool) error {
	return exec.Command("open", "-R", path).Run()
}
