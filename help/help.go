// Package help shows Vim's own help in the browser. It reads the help files of
// the installed Vim and serves them as web pages on this computer only.
//
// help.go: the server as VimFrame uses it. It starts when the help is first
// wanted and ends together with VimFrame.
package help

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// preferredPort is a fixed port, so that bookmarks of help pages stay valid. If
// another program has it, any free port is used.
const preferredPort = 8467

// Info says where the help files of the running Vim are.
type Info struct {
	// Dir is the folder "doc" of Vim itself, with the file "tags" and the English
	// help files.
	Dir string
	// Translations maps a language (such as "de") to the folders that hold
	// "tags-de" and the translated help files, for example in a package.
	Translations map[string][]string
	// HelpLang is the option 'helplang' of Vim, such as "de,it".
	HelpLang string
}

// Server is the web server of the help.
type Server struct {
	info   func() (Info, error) // where the help files are, as Vim reports it
	config string               // path of help.json, empty: settings are not saved

	mu      sync.Mutex
	address string // empty as long as the server is not running
	http    *http.Server
}

// New prepares a server. Nothing runs and nothing is read yet. info is asked for
// the help files of Vim when the help is first wanted, and again for every page,
// so that a new answer applies at once; config is the file for the settings of
// the help page.
func New(info func() (Info, error), config string) *Server {
	return &Server{info: info, config: config}
}

// Address returns the address of the help start page, like
// "http://127.0.0.1:8467/". At the first call it asks for the place of the help
// files and starts the server. If that fails, the next call tries again.
func (s *Server) Address() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.address != "" {
		return s.address, nil
	}
	info, err := s.info()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(info.Dir, "tags")); err != nil {
		return "", fmt.Errorf("no help in %s", info.Dir)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(preferredPort))
	if err != nil {
		listener, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", err
		}
	}
	port := listener.Addr().(*net.TCPAddr).Port
	s.http = &http.Server{
		Handler:           newServer(s.info, &store{path: s.config}, port),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}
	go func(server *http.Server) {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			// The listener broke: the next call starts a new server.
			s.mu.Lock()
			if s.http == server {
				s.http, s.address = nil, ""
			}
			s.mu.Unlock()
		}
	}(s.http)
	s.address = "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/"
	return s.address, nil
}

// Close ends the server, if it runs.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.http != nil {
		_ = s.http.Close()
		s.http, s.address = nil, ""
	}
}
