// webservice.go: the local web server for the files of one folder (menu File >
// Web Server). The server itself is in the folder web/. Here it is connected to
// vimframe: the web folder is remembered in the settings, the menu starts and
// stops the server, and a file is shown in the browser at its address.

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"vimframe/web"
)

// WebService starts and stops the web server. Its public methods can be called
// from JavaScript (backend.js).
type WebService struct {
	server   *web.Server
	settings string // path of settings.json, "" if none
	// chooseDir shows the folder dialog, starting in dir. Nil in tests.
	chooseDir func(dir string) (string, error)
	// askHtml makes Vim write the HTML page of the active file into dir; the
	// answer comes to htmlReady. showError shows an error that has no waiting
	// call from JavaScript. Nil in tests.
	askHtml   func(dir string) error
	showError func(error)

	// openFolder gives the folder opened in vimframe, "" if none. Nil in tests.
	openFolder func() string

	mu      sync.Mutex
	chosen  string // the folder while nothing can be saved
	follow  bool   // the opened folder was asked for, a saved choice no longer counts
	exports string // folder of the HTML pages of code files, "" until needed
}

// WebState is what the menu needs to know.
type WebState struct {
	Running bool   `json:"running"`
	Address string `json:"address"` // of the web folder, when running
	Folder  string `json:"folder"`
	// Fixed: the folder was chosen. Otherwise it is the opened folder, or htdocs
	// when no folder is open.
	Fixed bool `json:"fixed"`
}

// newWebService takes the path of settings.json and the folder with
// markdown-it.min.js, for the page that shows Markdown.
func newWebService(settings string, vendor fs.FS) *WebService {
	s := &WebService{settings: settings}
	s.server = web.New(s.folder, vendor)
	return s
}

// defaultFolder is htdocs in the home folder.
func defaultFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "htdocs")
}

// chosenFolder is the folder the user has chosen, "" if none.
func (s *WebService) chosenFolder() string {
	s.mu.Lock()
	chosen, follow := s.chosen, s.follow
	s.mu.Unlock()
	if chosen != "" {
		return chosen
	}
	if !follow && s.settings != "" {
		return loadSettings(s.settings).WebFolder
	}
	return ""
}

// folder returns the web folder: the chosen one, else the opened folder, else
// htdocs in the home folder. It is asked at every request, so the server follows
// a change of the opened folder at once.
func (s *WebService) folder() string {
	if f := s.chosenFolder(); f != "" {
		return f
	}
	if s.openFolder != nil {
		if f := s.openFolder(); f != "" {
			return f
		}
	}
	return defaultFolder()
}

// State tells whether the server runs and which folder it shows.
func (s *WebService) State() WebState {
	state := WebState{Folder: s.folder(), Fixed: s.chosenFolder() != ""}
	if port := s.server.Port(); port != 0 {
		state.Running = true
		state.Address = fmt.Sprintf("http://localhost:%d/", port)
	}
	return state
}

// prepare makes sure the web folder exists. Only htdocs is created; a folder the
// user has chosen and that is gone is an error.
func (s *WebService) prepare() error {
	folder := s.folder()
	if folder == "" {
		return errors.New(tr("noSettingsDir"))
	}
	if isDir(folder) {
		return nil
	}
	if folder != defaultFolder() {
		return fmt.Errorf("%s: %s", tr("folderGone"), folder)
	}
	return os.MkdirAll(folder, 0o755)
}

// Toggle starts the server, or stops it if it runs.
func (s *WebService) Toggle() (WebState, error) {
	if s.server.Port() != 0 {
		s.server.Stop()
		return s.State(), nil
	}
	if err := s.start(); err != nil {
		return s.State(), err
	}
	return s.State(), nil
}

func (s *WebService) start() error {
	if err := s.prepare(); err != nil {
		return err
	}
	_, err := s.server.Start()
	return err
}

// ChooseFolder lets the user choose the web folder and remembers it. The result
// is the state; the folder is unchanged when the dialog is cancelled.
func (s *WebService) ChooseFolder() (WebState, error) {
	dir := s.folder()
	if !isDir(dir) {
		dir = ""
	}
	path, err := s.chooseDir(dir)
	if err != nil || path == "" {
		return s.State(), err
	}
	// Remembered if it can be; a running server shows the new folder at once.
	s.mu.Lock()
	s.chosen, s.follow = path, false
	s.mu.Unlock()
	if s.settings != "" {
		if err := updateSettings(s.settings, func(c *settings) { c.WebFolder = path }); err != nil {
			return s.State(), err
		}
	}
	return s.State(), nil
}

// UseOpenFolder forgets the chosen folder: the web server shows the opened
// folder again (htdocs when none is open).
func (s *WebService) UseOpenFolder() (WebState, error) {
	s.mu.Lock()
	s.chosen, s.follow = "", true
	s.mu.Unlock()
	if s.settings != "" {
		if err := updateSettings(s.settings, func(c *settings) { c.WebFolder = "" }); err != nil {
			return s.State(), err
		}
	}
	return s.State(), nil
}

// OpenInBrowser shows a file (full path) in the browser of the system, at its
// address on the web server. The server starts if it does not run.
func (s *WebService) OpenInBrowser(file string) error {
	if file == "" || !filepath.IsAbs(file) {
		return errors.New(tr("untitled"))
	}
	if err := s.start(); err != nil {
		return err
	}
	address, err := s.server.Address(file)
	switch {
	case errors.Is(err, web.ErrOutside):
		return fmt.Errorf("%s: %s", tr("webOutside"), s.folder())
	case errors.Is(err, web.ErrSiteName):
		return errors.New(tr("webSiteName"))
	case err != nil:
		return err
	}
	if err := openBrowser(address); err != nil {
		return fmt.Errorf("%s %s: %w", tr("browserFailed"), address, err)
	}
	return nil
}

// exportDir is the folder where Vim writes the HTML pages of code files. It is a
// temporary folder of its own: the project and the web folder stay clean.
func (s *WebService) exportDir() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.exports != "" && isDir(s.exports) {
		return s.exports, nil
	}
	dir, err := os.MkdirTemp("", "vimframe-html-")
	if err != nil {
		return "", err
	}
	s.exports = dir
	s.server.SetExports(dir)
	return dir, nil
}

// ShowAsHtml turns the active file of Vim into an HTML page, with the colors
// Vim shows, and opens it in the browser (print or save as PDF there). Vim does
// the conversion; the page comes back to htmlReady.
func (s *WebService) ShowAsHtml() error {
	if s.askHtml == nil {
		return errors.New(tr("noConnection"))
	}
	dir, err := s.exportDir()
	if err != nil {
		return err
	}
	// The web folder is not needed for these pages, so it is not checked.
	if _, err := s.server.Start(); err != nil {
		return err
	}
	return s.askHtml(dir)
}

// htmlReady opens the page that Vim has written. It runs when Vim answers, so
// an error cannot go back to the caller: it is shown.
func (s *WebService) htmlReady(file string) {
	err := s.openExport(file)
	if err != nil && s.showError != nil {
		s.showError(err)
	}
}

func (s *WebService) openExport(file string) error {
	address, err := s.server.ExportAddress(file)
	if err != nil {
		return err
	}
	if err := openBrowser(address); err != nil {
		return fmt.Errorf("%s %s: %w", tr("browserFailed"), address, err)
	}
	return nil
}

// close ends the server, if it runs, and removes the HTML pages.
func (s *WebService) close() {
	s.server.Stop()
	s.mu.Lock()
	dir := s.exports
	s.exports = ""
	s.mu.Unlock()
	if dir != "" {
		os.RemoveAll(dir)
	}
}
