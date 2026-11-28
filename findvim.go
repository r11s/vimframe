package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// findVim sucht vim.exe. Reihenfolge:
//  1. Umgebungsvariable VIMFRAME_VIM
//  2. Installation unter "Program Files\Vim" (höchste Version)
//  3. PATH
//
// PATH kommt zuletzt, weil dort in Git Bash das Vim von Git liegt.
func findVim() (string, error) {
	if p := os.Getenv("VIMFRAME_VIM"); p != "" {
		return filepath.Abs(p)
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		root := os.Getenv(env)
		if root == "" {
			continue
		}
		// Glob liefert sortiert: vim91 vor vim92.
		found, _ := filepath.Glob(filepath.Join(root, "Vim", "vim*", "vim.exe"))
		if len(found) > 0 {
			return found[len(found)-1], nil
		}
	}
	if p, err := exec.LookPath("vim"); err == nil {
		return filepath.Abs(p)
	}
	return "", errors.New("vim.exe nicht gefunden, bitte VIMFRAME_VIM setzen")
}
