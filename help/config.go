// config.go: the settings of the help page, a small file "help.json" in the
// configuration folder of vimframe. What is missing or does not fit is taken
// from the defaults.

package help

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// settings is the content of help.json.
type settings struct {
	Background string `json:"background"` // one of backgrounds
	Language   string `json:"language"`   // one of languageChoices
	// HelpLanguage is the language of the help texts: "auto" (the option
	// 'helplang' of Vim), "en" or the code of a translation such as "de".
	HelpLanguage string `json:"helpLanguage"`
	// FontSize is the size in pixels, or 0: automatic, the size follows the
	// width of the window (web/page.js).
	FontSize   int     `json:"fontSize"`
	LineHeight float64 `json:"lineHeight"`
}

// The choices for the background, in the order of the settings page.
var backgrounds = []string{"auto", "light", "dark"}

// The choices for the language of the pages: "auto" follows the browser.
var languageChoices = []string{"auto", "de", "en"}

// Limits for font size (pixels) and line height. With the automatic size the
// text is at least minSize and at most autoMaxSize pixels high (web/page.js,
// which has the same numbers).
const (
	minSize, maxSize       = 10, 28
	autoMaxSize            = 20
	minLeading, maxLeading = 1.0, 2.0
)

// validHelpLanguage accepts "auto" and codes of two small letters.
func validHelpLanguage(code string) bool {
	if code == "auto" {
		return true
	}
	return len(code) == 2 && code[0] >= 'a' && code[0] <= 'z' && code[1] >= 'a' && code[1] <= 'z'
}

// defaults returns the settings that apply if nothing is chosen.
func defaults() settings {
	return settings{Background: "auto", Language: "auto", HelpLanguage: "auto", FontSize: 0, LineHeight: 1.45}
}

// checked replaces every value that does not fit with the default. After that,
// everything can go into a page or a stylesheet without further care. Values of
// older versions that are not known any more are dropped too.
func (s settings) checked() settings {
	d := defaults()
	if !slices.Contains(backgrounds, s.Background) {
		s.Background = d.Background
	}
	if !slices.Contains(languageChoices, s.Language) {
		s.Language = d.Language
	}
	if !validHelpLanguage(s.HelpLanguage) {
		s.HelpLanguage = d.HelpLanguage
	}
	if s.FontSize != 0 && (s.FontSize < minSize || s.FontSize > maxSize) {
		s.FontSize = d.FontSize
	}
	if math.IsNaN(s.LineHeight) || s.LineHeight < minLeading || s.LineHeight > maxLeading {
		s.LineHeight = d.LineHeight
	}
	return s
}

// sizeMode tells how the size is chosen: "auto" or "fixed".
func (s settings) sizeMode() string {
	if s.FontSize == 0 {
		return "auto"
	}
	return "fixed"
}

// version changes with every change of a setting. By it, open pages notice that
// they are out of date (web/page.js).
func (s settings) version() string {
	data, _ := json.Marshal(s)
	h := fnv.New64a()
	h.Write(data)
	return fmt.Sprintf("%x", h.Sum64())
}

// store reads and writes help.json.
type store struct {
	path string // empty if there is no configuration folder
	mu   sync.Mutex
}

// load reads the file every time, so that a file changed by hand applies too.
// A missing file is not an error.
func (s *store) load() (settings, error) {
	v := defaults()
	if s.path == "" {
		return v, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	// Some editors on Windows put a byte order mark at the start.
	data = []byte(strings.TrimPrefix(string(data), "\ufeff"))
	if err := json.Unmarshal(data, &v); err != nil {
		return defaults(), fmt.Errorf("%s: %w", s.path, err)
	}
	return v.checked(), nil
}

// save writes to a second file first and then renames it, so a half written file
// never remains.
func (s *store) save(v settings) error {
	if s.path == "" {
		return errors.New("no configuration folder")
	}
	data, err := json.MarshalIndent(v.checked(), "", "  ")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "help-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // without effect after the rename
	_, err = f.Write(append(data, '\n'))
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path)
}
