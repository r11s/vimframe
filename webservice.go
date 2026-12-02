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

	mu     sync.Mutex
	chosen string // the folder while nothing can be saved
}

// WebState is what the menu needs to know.
type WebState struct {
	Running bool   `json:"running"`
	Address string `json:"address"` // of the web folder, when running
	Folder  string `json:"folder"`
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

// folder returns the web folder: the chosen one, else htdocs in the home folder.
func (s *WebService) folder() string {
	s.mu.Lock()
	chosen := s.chosen
	s.mu.Unlock()
	if chosen != "" {
		return chosen
	}
	if s.settings != "" {
		if f := loadSettings(s.settings).WebFolder; f != "" {
			return f
		}
	}
	return defaultFolder()
}

// State tells whether the server runs and which folder it shows.
func (s *WebService) State() WebState {
	state := WebState{Folder: s.folder()}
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
	s.chosen = path
	s.mu.Unlock()
	if s.settings != "" {
		if err := updateSettings(s.settings, func(c *settings) { c.WebFolder = path }); err != nil {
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

// close ends the server, if it runs.
func (s *WebService) close() { s.server.Stop() }
