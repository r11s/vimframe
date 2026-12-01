// findvim.go: finding the installed Vim.

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// findVim looks for the installed Vim. Order:
//  1. environment variable VIMFRAME_VIM
//  2. installation under "Program Files\Vim" (highest version), on Windows
//  3. PATH, this is the usual case on Linux and macOS
//
// On Windows PATH comes last, because in Git Bash it contains the Vim of Git.
func findVim() (string, error) {
	if p := os.Getenv("VIMFRAME_VIM"); p != "" {
		return filepath.Abs(p)
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		root := os.Getenv(env)
		if root == "" {
			continue
		}
		// Glob returns sorted names: vim91 before vim92.
		found, _ := filepath.Glob(filepath.Join(root, "Vim", "vim*", "vim.exe"))
		if len(found) > 0 {
			return found[len(found)-1], nil
		}
	}
	if p, err := exec.LookPath("vim"); err == nil {
		return filepath.Abs(p)
	}
	return "", errors.New(tr("vimNotFound"))
}
