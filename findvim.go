// findvim.go: finding the installed Vim.

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// findVim looks for the installed Vim. saved is the path chosen on the settings
// page, "" if there is none. Order:
//  1. environment variable VIMFRAME_VIM
//  2. the saved path, if the file is still there
//  3. installation under "Program Files\Vim" (highest version), on Windows
//  4. on macOS: the Homebrew folders (see below)
//  5. PATH, this is the usual case on Linux
//
// On Windows PATH comes last, because in Git Bash it contains the Vim of Git.
func findVim(saved string) (string, error) {
	if p := os.Getenv("VIMFRAME_VIM"); p != "" {
		return filepath.Abs(p)
	}
	if saved != "" {
		if info, err := os.Stat(saved); err == nil && !info.IsDir() {
			return saved, nil
		}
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

// findEditor finds the program the settings ask for: Neovim if they say "nvim",
// otherwise Vim.
func findEditor(s settings) (string, error) {
	if s.Editor == "nvim" {
		return findNvim(s.NvimPath)
	}
	return findVim(s.VimPath)
}

// editorName says which editor the settings ask for: "nvim" or "vim".
func editorName(s settings) string {
	if s.Editor == "nvim" {
		return "nvim"
	}
	return "vim"
}

// findNvim looks for the installed Neovim. saved is the path chosen on the
// settings page, "" if there is none. Order:
//  1. environment variable VIMFRAME_VIM (it names the program for either editor)
//  2. the saved path, if the file is still there
//  3. Windows: "Program Files\Neovim" and "%LocalAppData%\Programs\Neovim"
//  4. on macOS: the Homebrew folders
//  5. PATH
func findNvim(saved string) (string, error) {
	if p := os.Getenv("VIMFRAME_VIM"); p != "" {
		return filepath.Abs(p)
	}
	if saved != "" {
		if info, err := os.Stat(saved); err == nil && !info.IsDir() {
			return saved, nil
		}
	}
	var candidates []string
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if root := os.Getenv(env); root != "" {
			candidates = append(candidates, filepath.Join(root, "Neovim", "bin", "nvim.exe"))
		}
	}
	if root := os.Getenv("LOCALAPPDATA"); root != "" {
		candidates = append(candidates, filepath.Join(root, "Programs", "Neovim", "bin", "nvim.exe"))
	}
	if runtime.GOOS == "darwin" {
		candidates = append(candidates, "/opt/homebrew/bin/nvim", "/usr/local/bin/nvim")
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	if p, err := exec.LookPath("nvim"); err == nil {
		return filepath.Abs(p)
	}
	return "", errors.New(tr("nvimNotFound"))
}

// homebrewVim is for macOS only. The Vim of the system does not do everything
// that VimFrame needs (a saved light color scheme was lost with it), so the
// Vim of Homebrew comes first when there is one. Also, a program started from
// the Dock or from the Finder gets a short PATH (/usr/bin:/bin:...) without
// Homebrew and would find only the Vim of the system, or none.
func homebrewVim() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		p := filepath.Join(dir, "vim")
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}
