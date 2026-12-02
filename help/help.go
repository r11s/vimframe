// Package help shows Vim's own help in the browser. It reads the help files of
// the installed Vim and serves them as web pages on this computer only.
//
// help.go: the server as vimframe uses it. It starts when the help is first
// wanted and ends together with vimframe.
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

// Server is the web server of the help.
type Server struct {
	folder func() (string, error) // returns the folder with the help files of Vim
	config string                 // path of help.json, empty: settings are not saved

	mu      sync.Mutex
	address string // empty as long as the server is not running
	http    *http.Server
}

// New prepares a server. Nothing runs and nothing is read yet. folder is asked
// for the help files of Vim when the help is first wanted; config is the file
// for the settings of the help page.
func New(folder func() (string, error), config string) *Server {
	return &Server{folder: folder, config: config}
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
	dir, err := s.folder()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, "tags")); err != nil {
		return "", fmt.Errorf("no help in %s", dir)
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
		Handler:           newServer(newDocs(dir), &store{path: s.config}, port),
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
