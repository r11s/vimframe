// helpservice.go: the Vim help in the browser (menu Help > Vim Help).
//
// The help itself is in the folder help/. It is a small web server that shows
// the help files of the installed Vim. Here it is connected to vimframe: it
// starts the first time the help is opened and ends with vimframe.

package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"

	"vimframe/help"
)

// HelpService opens the Vim help. Its public method can be called from
// JavaScript (backend.js).
type HelpService struct {
	server *help.Server

	mu      sync.Mutex
	runtime string // $VIMRUNTIME of the running Vim, empty until Vim reports it
}

// newHelpService takes the path of settings.json; the settings of the help page
// go into help.json next to it. An empty path: they are not saved.
func newHelpService(settings string) *HelpService {
	config := ""
	if settings != "" {
		config = filepath.Join(filepath.Dir(settings), "help.json")
	}
	s := &HelpService{}
	s.server = help.New(s.docFolder, config)
	return s
}

// setRuntime is called when Vim reports where its runtime files are.
func (s *HelpService) setRuntime(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runtime = dir
}

// docFolder returns the help files of the Vim that vimframe runs.
func (s *HelpService) docFolder() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.runtime == "" {
		return "", errors.New(tr("noRuntime"))
	}
	return filepath.Join(s.runtime, "doc"), nil
}

// Open shows the help in the system's browser. The server starts at the first
// call.
func (s *HelpService) Open() error {
	address, err := s.server.Address()
	if err != nil {
		return fmt.Errorf("%s: %w", tr("helpFailed"), err)
	}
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
