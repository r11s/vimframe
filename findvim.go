// findvim.go: finding the installed Vim.

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// findVim looks for the installed Vim. Order:
//  1. environment variable VIMFRAME_VIM
//  2. installation under "Program Files\Vim" (highest version), on Windows
//  3. on macOS: the Homebrew folders, if PATH does not have them (see below)
//  4. PATH, this is the usual case on Linux and macOS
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
	if p := homebrewVim(); p != "" {
		return p, nil
	}
	if p, err := exec.LookPath("vim"); err == nil {
		return filepath.Abs(p)
	}
	return "", errors.New(tr("vimNotFound"))
}

// homebrewVim is for macOS only. A program started from the Dock or from the
// Finder gets a short PATH (/usr/bin:/bin:...) without Homebrew, so it would
// find the old Vim of the system, or none. It looks into the Homebrew folders
// that PATH does not have. When PATH has them, the result is the usual: ""
// and the lookup in PATH decides.
func homebrewVim() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	path := ":" + os.Getenv("PATH") + ":"
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		if strings.Contains(path, ":"+dir+":") {
			continue
		}
		p := filepath.Join(dir, "vim")
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}
