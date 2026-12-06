// vimpath.go: the path to Vim, chosen on the settings page.
//
// Order of the search (findvim.go): environment variable VIMFRAME_VIM, the saved
// path, then the automatic search. A path is only saved after "--version" has
// shown that it is a Vim. A new path applies at the next start of VimFrame.

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// VimInfo is what the settings page shows about the Vim.
type VimInfo struct {
	Editor  string `json:"editor"`  // "vim" or "nvim": the editor the settings ask for
	Path    string `json:"path"`    // the Vim that starts now, "" if none is found
	Saved   string `json:"saved"`   // the saved path, "" for the automatic search
	Env     bool   `json:"env"`     // VIMFRAME_VIM is set and wins over the saved path
	Version string `json:"version"` // first line of "--version" of Path, "" if unknown
}

// parseVersion takes the output of "--version". It gives the first line and
// the kind of program: "vim" or "nvim". Anything else is not a Vim.
func parseVersion(output string) (line, kind string, err error) {
	for _, l := range strings.Split(output, "\n") {
		line = strings.TrimSpace(l)
		if line != "" {
			break
		}
	}
	switch {
	case strings.HasPrefix(line, "VIM - Vi IMproved"):
		return line, "vim", nil
	case strings.HasPrefix(line, "NVIM"):
		return line, "nvim", nil
	}
	return line, "", errors.New(tr("vimPathNotVim"))
}

// versionOf runs "path --version". Vim answers at once; the time limit is only
// for a program that does not.
func versionOf(path string) (line, kind string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return "", "", errors.New(tr("vimPathFails"))
	}
	return parseVersion(string(out))
}

// VimInfo tells which Vim starts and what is saved.
//
// Called by the settings page (app.js).
func (s *TerminalService) VimInfo() VimInfo {
	st := loadSettings(s.settings)
	saved := st.VimPath
	if editorName(st) == "nvim" {
		saved = st.NvimPath
	}
	info := VimInfo{Editor: editorName(st), Saved: saved, Env: os.Getenv("VIMFRAME_VIM") != ""}
	path, err := findEditor(st)
	if err != nil {
		return info
	}
	info.Path = path
	info.Version, _, _ = versionOf(path)
	return info
}

// SetVimPath checks and saves the path to Vim. "" takes the choice back. A
// name without a folder, such as "vim", is looked up in PATH. If the program is
// not a Vim, nothing is saved and the error says why. The result is that of
// VimInfo.
func (s *TerminalService) SetVimPath(path string) (VimInfo, error) {
	path = strings.Trim(strings.TrimSpace(path), `"`)
	if path != "" {
		if filepath.Base(path) == path {
			found, err := exec.LookPath(path)
			if err != nil {
				return VimInfo{}, errors.New(tr("vimPathMissing"))
			}
			path = found
		}
		path, _ = filepath.Abs(path)
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			return VimInfo{}, errors.New(tr("vimPathMissing"))
		}
		_, kind, err := versionOf(path)
		if err != nil {
			return VimInfo{}, err
		}
		// The path belongs to the editor that is chosen: Vim or Neovim.
		switch want := editorName(loadSettings(s.settings)); {
		case want == "nvim" && kind != "nvim":
			return VimInfo{}, errors.New(tr("vimPathNotNvim"))
		case want == "vim" && kind == "nvim":
			return VimInfo{}, errors.New(tr("vimPathIsNvim"))
		}
	}
	err := updateSettings(s.settings, func(saved *settings) {
		if editorName(*saved) == "nvim" {
			saved.NvimPath = path
		} else {
			saved.VimPath = path
		}
	})
	if err != nil {
		return VimInfo{}, err
	}
	return s.VimInfo(), nil
}

// SetEditor chooses the editor that VimFrame starts: "vim" or "nvim". It
// applies at the next start of VimFrame. The result is that of VimInfo, for the
// editor that is now chosen.
//
// Called by the settings page (app.js).
func (s *TerminalService) SetEditor(editor string) (VimInfo, error) {
	if editor != "vim" && editor != "nvim" {
		return VimInfo{}, errors.New(tr("editorUnknown"))
	}
	value := ""
	if editor == "nvim" {
		value = "nvim"
	}
	if err := updateSettings(s.settings, func(saved *settings) { saved.Editor = value }); err != nil {
		return VimInfo{}, err
	}
	return s.VimInfo(), nil
}

// ChooseVim shows the file dialog for the program of Vim. The result is "" when
// cancelled. It starts in the folder of the Vim that is used now.
//
// Called by the settings page (app.js).
func (f *FileService) ChooseVim() (string, error) {
	dir := ""
	if path, err := findEditor(loadSettings(f.term.settings)); err == nil {
		dir = filepath.Dir(path)
	}
	return f.chooseFile(dir)
}
