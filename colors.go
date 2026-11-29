// Farbschema: Vim wendet es an, vimframe merkt sich die Wahl aus dem Menü.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// Colors ist, was Vim über Farbschemas meldet.
type Colors struct {
	Light            []string `json:"light"`            // Schemas, die hell aussehen
	Dark             []string `json:"dark"`             // Schemas, die dunkel aussehen
	Choice           string   `json:"choice"`           // aus dem Menü, "": wie in der vimrc
	ChoiceBackground string   `json:"choiceBackground"` // 'background' dazu
	Save             bool     `json:"save"`             // neue Wahl, zu merken
}

// settings steht in der Einstellungsdatei.
type settings struct {
	ColorScheme string `json:"colorScheme,omitempty"`
	Background  string `json:"background,omitempty"`
	Language    string `json:"language,omitempty"`
}

// settingsFile ist unter Windows %AppData%\vimframe\settings.json.
func settingsFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "vimframe", "settings.json"), nil
}

// loadSettings: Fehlt die Datei oder ist sie unlesbar, gilt nichts als gewählt.
func loadSettings(path string) settings {
	var s settings
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return settings{}
	}
	return s
}

var settingsMu sync.Mutex

// updateSettings ändert einen Teil, der Rest bleibt wie gespeichert.
func updateSettings(path string, change func(*settings)) error {
	settingsMu.Lock()
	defer settingsMu.Unlock()

	s := loadSettings(path)
	change(&s)
	return saveSettings(path, s)
}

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

// env gibt Vim die gemerkte Wahl mit.
func (s settings) env() []string {
	return []string{
		"VIMFRAME_COLORS=" + s.ColorScheme,
		"VIMFRAME_BACKGROUND=" + s.Background,
	}
}

// SetColors wählt in Vim ein Farbschema, "" heisst: wie in der vimrc.
// theme ("light" oder "dark") sagt, welche Variante gewünscht ist.
func (s *TerminalService) SetColors(name, theme string) error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.colors(name, theme)
}
