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
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// settings is the content of help.json.
type settings struct {
	Background string  `json:"background"` // one of backgrounds
	BackColor  string  `json:"backColor"`  // "#rrggbb", used with "custom"
	TextColor  string  `json:"textColor"`
	Font       string  `json:"font"` // name of the font, empty: standard
	FontSize   int     `json:"fontSize"`
	LineHeight float64 `json:"lineHeight"`
}

// The choices for the background, in the order of the settings page.
var backgrounds = []string{"auto", "light", "dark", "sepia", "custom"}

// Limits for font size (pixels) and line height.
const (
	minSize, maxSize       = 10, 28
	minLeading, maxLeading = 1.0, 2.0
)

// defaults returns the settings that apply if nothing is chosen.
func defaults() settings {
	return settings{Background: "auto", BackColor: "#ffffff", TextColor: "#222222", FontSize: 15, LineHeight: 1.45}
}

// checked replaces every value that does not fit with the default. After that,
// everything can go into a page or a stylesheet without further care.
func (s settings) checked() settings {
	d := defaults()
	if !slices.Contains(backgrounds, s.Background) {
		s.Background = d.Background
	}
	s.BackColor = color(s.BackColor, d.BackColor)
	s.TextColor = color(s.TextColor, d.TextColor)
	if len(s.Font) > 200 || strings.ContainsFunc(s.Font, unicode.IsControl) {
		s.Font = ""
	}
	if s.FontSize < minSize || s.FontSize > maxSize {
		s.FontSize = d.FontSize
	}
	if math.IsNaN(s.LineHeight) || s.LineHeight < minLeading || s.LineHeight > maxLeading {
		s.LineHeight = d.LineHeight
	}
	return s
}

// color returns value if it has the form "#rrggbb", otherwise fallback.
func color(value, fallback string) string {
	if len(value) == 7 && value[0] == '#' {
		if _, err := strconv.ParseUint(value[1:], 16, 32); err == nil {
			return strings.ToLower(value)
		}
	}
	return fallback
}

// luminance is the brightness of a checked color, from 0 to 1 (WCAG).
func luminance(value string) float64 {
	n, _ := strconv.ParseUint(value[1:], 16, 32)
	part := func(shift int) float64 {
		c := float64(n>>shift&0xff) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*part(16) + 0.7152*part(8) + 0.0722*part(0)
}

// tone says for own colors whether the links must suit a light or a dark
// background.
func (s settings) tone() string {
	// From here on black stands out better than white.
	if luminance(s.BackColor) > 0.18 {
		return "light"
	}
	return "dark"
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
