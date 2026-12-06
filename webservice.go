// webservice.go: the local web server for the files of one folder (menu File >
// Open in Browser). The server itself is in the folder web/. Here it is
// connected to VimFrame: the web folder is the folder opened in VimFrame, the
// first "Open in Browser" starts the server, and a file is shown in the browser
// at its address. The server ends with VimFrame.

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

// WebService starts the web server and shows files in the browser. Its public
// methods can be called from JavaScript (backend.js).
type WebService struct {
	server *web.Server
	// openFolder gives the folder opened in VimFrame, "" if none. Nil in tests.
	openFolder func() string
	// askHtml makes Vim write the HTML page of the active file into dir; the
	// answer comes to htmlReady. showError shows an error that has no waiting
	// call from JavaScript. Nil in tests.
	askHtml   func(dir string) error
	showError func(error)
	// browser opens an address in the browser of the system.
	browser func(address string) error

	mu      sync.Mutex
	exports string // folder of the HTML pages of code files, "" until needed
}

// WebOpened is the answer of OpenInBrowser.
type WebOpened struct {
	Started bool   `json:"started"` // this call has started the server
	Root    string `json:"root"`    // address of the web folder
	Folder  string `json:"folder"`
}

// newWebService takes the folder with markdown-it.min.js, for the page that
// shows Markdown.
func newWebService(vendor fs.FS) *WebService {
	s := &WebService{browser: openBrowser}
	s.server = web.New(s.folder, vendor)
	s.server.SetManuals(manualTexts())
	return s
}

// folder returns the web folder: the folder opened in VimFrame, "" if none. It
// is asked at every request, so the server follows a change of the opened folder
// at once.
func (s *WebService) folder() string {
	if s.openFolder != nil {
		return s.openFolder()
	}
	return ""
}

// prepare makes sure there is a web folder: a folder is open and still there.
func (s *WebService) prepare() error {
	folder := s.folder()
	if folder == "" {
		return errors.New(tr("noFolder"))
	}
	if !isDir(folder) {
		return fmt.Errorf("%s: %s", tr("folderGone"), folder)
	}
	return nil
}

func (s *WebService) start() error {
	if err := s.prepare(); err != nil {
		return err
	}
	_, err := s.server.Start()
	return err
}

// OpenInBrowser shows a file (full path) in the browser of the system, at its
// address on the web server. The server starts if it does not run; the answer
// tells that, so that the menu can show the address.
func (s *WebService) OpenInBrowser(file string) (WebOpened, error) {
	var opened WebOpened
	if file == "" || !filepath.IsAbs(file) {
		return opened, errors.New(tr("untitled"))
	}
	opened.Started = s.server.Port() == 0
	if err := s.start(); err != nil {
		return opened, err
	}
	opened.Root = fmt.Sprintf("http://localhost:%d/", s.server.Port())
	opened.Folder = s.folder()
	address, err := s.server.Address(file)
	switch {
	case errors.Is(err, web.ErrOutside):
		return opened, fmt.Errorf("%s: %s", tr("webOutside"), s.folder())
	case errors.Is(err, web.ErrSiteName):
		return opened, errors.New(tr("webSiteName"))
	case err != nil:
		return opened, err
	}
	if err := s.browser(address); err != nil {
		return opened, fmt.Errorf("%s %s: %w", tr("browserFailed"), address, err)
	}
	return opened, nil
}

// OpenManual shows the manual in the browser of the system, in the language of
// the window ("de", else English). Like the HTML pages of code files it needs no
// web folder: the server starts if it does not run, and the page comes from the
// program.
func (s *WebService) OpenManual(lang string) error {
	if _, err := s.server.Start(); err != nil {
		return err
	}
	address, err := s.server.ManualAddress(manualLanguage(lang))
	if err != nil {
		return err
	}
	if err := s.browser(address); err != nil {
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
	if err := s.browser(address); err != nil {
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
