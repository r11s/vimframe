// helpservice.go: the Vim help in the browser (menu Help > Vim Help).
//
// The help itself is in the folder help/. It is a small web server that shows
// the help files of the installed Vim. Here it is connected to VimFrame: it
// starts the first time the help is opened and ends with VimFrame.

package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sync"
	"time"

	"vimframe/help"
)

// HelpService opens the Vim help. Its public method can be called from
// JavaScript (backend.js).
type HelpService struct {
	server *help.Server
	// ask makes Vim report where its help files are (term.askHelpInfo). Nil in
	// tests.
	ask func() error

	mu      sync.Mutex
	info    help.Info
	known   bool          // Vim has reported
	updated chan struct{} // a new report has come in
}

// newHelpService takes the path of settings.json; the settings of the help page
// go into help.json next to it. An empty path: they are not saved.
func newHelpService(settings string) *HelpService {
	config := ""
	if settings != "" {
		config = filepath.Join(filepath.Dir(settings), "help.json")
	}
	s := &HelpService{updated: make(chan struct{}, 1)}
	s.server = help.New(s.helpInfo, config)
	return s
}

// languageTags matches the name of a translation's tags file, such as "tags-de".
var languageTags = regexp.MustCompile(`^tags-([a-z]{2})$`)

// setRuntime is called when Vim reports where its help files are. Only the
// folders that Vim names count, and only for files called tags-xx.
func (s *HelpService) setRuntime(r RuntimeInfo) {
	info := help.Info{Dir: filepath.Join(r.Dir, "doc"), HelpLang: r.Lang, Translations: map[string][]string{}}
	for _, path := range r.Tags {
		m := languageTags.FindStringSubmatch(filepath.Base(path))
		if m == nil {
			continue
		}
		dir := filepath.Dir(path)
		if !slices.Contains(info.Translations[m[1]], dir) {
			info.Translations[m[1]] = append(info.Translations[m[1]], dir)
		}
	}
	s.mu.Lock()
	s.info, s.known = info, r.Dir != ""
	s.mu.Unlock()
	select {
	case s.updated <- struct{}{}:
	default:
	}
}

// helpInfo returns what Vim has reported last.
func (s *HelpService) helpInfo() (help.Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.known {
		return help.Info{}, errors.New(tr("noRuntime"))
	}
	return s.info, nil
}

// refresh asks Vim again, so that a changed 'helplang' or a new package counts.
// It waits a moment for the answer; if Vim is busy, the last report stays.
func (s *HelpService) refresh() {
	if s.ask == nil {
		return
	}
	select { // forget an old report that nobody has waited for
	case <-s.updated:
	default:
	}
	if s.ask() != nil {
		return
	}
	select {
	case <-s.updated:
	case <-time.After(time.Second):
	}
}

// Open shows the help in the system's browser. The server starts at the first
// call.
func (s *HelpService) Open() error {
	s.refresh()
	address, err := s.server.Address()
	if err != nil {
		return fmt.Errorf("%s: %w", tr("helpFailed"), err)
	}
	if err := openBrowser(address); err != nil {
		return fmt.Errorf("%s %s: %w", tr("browserFailed"), address, err)
	}
	return nil
}

// HelpLanguage tells the saved language of the help texts and the translations
// that Vim has (settings page of VimFrame). It asks Vim first, so that a new
// package counts.
func (s *HelpService) HelpLanguage() help.LanguageChoice {
	s.refresh()
	return s.server.Language()
}

// SetHelpLanguage saves the language of the help texts, "auto", "en" or the code
// of a translation, and gives back what HelpLanguage gives. The help applies it
// with its next page. It is the setting that the settings page of the help
// shows too.
func (s *HelpService) SetHelpLanguage(code string) (help.LanguageChoice, error) {
	if err := s.server.SetLanguage(code); err != nil {
		return s.server.Language(), err
	}
	return s.server.Language(), nil
}

// websiteBase is the address of the website of VimFrame. It has one part for each
// language, "en/" and "de/".
const websiteBase = "https://r11s.github.io/vimframe/"

// websiteAddress is the start page of the website in the given language ("en" or
// "de"). Anything else gives English.
func websiteAddress(lang string) string {
	if lang == "de" {
		return websiteBase + "de/"
	}
	return websiteBase + "en/"
}

// OpenWebsite shows the website of VimFrame in the system's browser (menu
// Help > VimFrame Website), in the language of the window.
func (s *HelpService) OpenWebsite(lang string) error {
	address := websiteAddress(lang)
	if err := openBrowser(address); err != nil {
		return fmt.Errorf("%s %s: %w", tr("browserFailed"), address, err)
	}
	return nil
}

// close ends the help server, if it runs.
func (s *HelpService) close() { s.server.Close() }

// openBrowser starts the program of the system that opens addresses. It does not
// wait for the browser.
func openBrowser(address string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	case "darwin":
		cmd = exec.Command("open", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // do not wait, xdg-open can run as long as the browser
	return nil
}
