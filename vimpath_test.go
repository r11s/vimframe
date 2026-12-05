package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseVersion(t *testing.T) {
	cases := []struct {
		in, line, kind string
		ok             bool
	}{
		{"VIM - Vi IMproved 9.1 (2024 Jan 02, compiled Oct 3 2026)\nMacOS version\n", "VIM - Vi IMproved 9.1 (2024 Jan 02, compiled Oct 3 2026)", "vim", true},
		{"\n\nVIM - Vi IMproved 9.2\n", "VIM - Vi IMproved 9.2", "vim", true},
		{"NVIM v0.11.0\nBuild type: Release\n", "NVIM v0.11.0", "nvim", true},
		{"git version 2.50.0\n", "git version 2.50.0", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		line, kind, err := parseVersion(c.in)
		if line != c.line || kind != c.kind || (err == nil) != c.ok {
			t.Errorf("parseVersion(%q) = %q, %q, %v", c.in, line, kind, err)
		}
	}
}

func TestFindVimSaved(t *testing.T) {
	dir := t.TempDir()
	saved := filepath.Join(dir, "vim")
	if err := os.WriteFile(saved, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIMFRAME_VIM", "")
	if got, err := findVim(saved); err != nil || got != saved {
		t.Errorf("saved path: got %q, %v", got, err)
	}
	// The environment variable has the last word.
	t.Setenv("VIMFRAME_VIM", filepath.Join(dir, "other"))
	if got, _ := findVim(saved); got != filepath.Join(dir, "other") {
		t.Errorf("VIMFRAME_VIM: got %q", got)
	}
}

func TestFindEditor(t *testing.T) {
	dir := t.TempDir()
	nvim := filepath.Join(dir, "nvim")
	if err := os.WriteFile(nvim, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIMFRAME_VIM", "")
	// With "nvim" chosen the path of Neovim counts, not that of Vim.
	got, err := findEditor(settings{Editor: "nvim", NvimPath: nvim, VimPath: filepath.Join(dir, "vim")})
	if err != nil || got != nvim {
		t.Errorf("Neovim: got %q, %v", got, err)
	}
	if editorName(settings{}) != "vim" || editorName(settings{Editor: "nvim"}) != "nvim" {
		t.Error("editorName")
	}
}
