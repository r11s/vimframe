// colors.go: color schemes and the settings file.
//
// Vim applies a color scheme, VimFrame remembers the choice from the menu and
// gives it to Vim at the next start. The same file also holds the language and
// the choice for line numbers and cursor (view.go).

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// Colors is what Vim reports about color schemes.
type Colors struct {
	Light            []string `json:"light"`            // schemes that look light
	Dark             []string `json:"dark"`             // schemes that look dark
	Choice           string   `json:"choice"`           // from the menu, "": as in the vimrc
	ChoiceBackground string   `json:"choiceBackground"` // 'background' that goes with it
	Save             bool     `json:"save"`             // new choice, to be saved
}

// settings is what the settings file contains.
type settings struct {
	ColorScheme string     `json:"colorScheme,omitempty"`
	Background  string     `json:"background,omitempty"`
	Language    string     `json:"language,omitempty"`
	VimPath     string     `json:"vimPath,omitempty"`  // chosen on the settings page
	Editor      string     `json:"editor,omitempty"`   // "nvim": Neovim runs; empty: Vim
	NvimPath    string     `json:"nvimPath,omitempty"` // path to Neovim, chosen on the settings page
	View        ViewChoice `json:"view,omitzero"`
}

// settingsFile returns the path of the settings file, on Windows
// %AppData%\vimframe\settings.json.
func settingsFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "vimframe", "settings.json"), nil
}

// loadSettings reads the settings. If the file is missing or unreadable, nothing
// counts as chosen.
func loadSettings(path string) settings {
	var s settings
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return settings{}
	}
	return s
}

// settingsMu makes sure only one change of the settings file happens at a time.
var settingsMu sync.Mutex

// updateSettings changes one part, the rest stays as saved.
func updateSettings(path string, change func(*settings)) error {
	settingsMu.Lock()
	defer settingsMu.Unlock()

	s := loadSettings(path)
	change(&s)
	return saveSettings(path, s)
}

// saveSettings writes the settings file and creates its folder if needed.
func saveSettings(path string, s settings) error {
	if path == "" {
		return errors.New(tr("noSettingsDir"))
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// env passes the saved choices on to Vim.
func (s settings) env() []string {
	return []string{
		"VIMFRAME_COLORS=" + s.ColorScheme,
		"VIMFRAME_BACKGROUND=" + s.Background,
		s.View.env(),
	}
}

// SetColors chooses a color scheme in Vim, "" means: as in the vimrc.
// theme ("light" or "dark") says which variant is wanted.
//
// Called by the menu (app.js). Vim reports the result as "colors".
func (s *TerminalService) SetColors(name, theme string) error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.colors(name, theme)
}
