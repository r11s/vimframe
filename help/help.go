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
	"slices"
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
	info  func() (Info, error) // where the help files are, as Vim reports it
	store *store               // help.json (empty path: settings are not saved), shared with the web server

	mu      sync.Mutex
	address string // empty as long as the server is not running
	http    *http.Server
}

// New prepares a server. Nothing runs and nothing is read yet. info is asked for
// the help files of Vim when the help is first wanted, and again for every page,
// so that a new answer applies at once; config is the file for the settings of
// the help page.
func New(info func() (Info, error), config string) *Server {
	return &Server{info: info, store: &store{path: config}}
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
		Handler:           newServer(s.info, s.store, port),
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

// LanguageOption is one translation of the help that Vim has found.
type LanguageOption struct {
	Code string `json:"code"` // such as "de"
	Name string `json:"name"` // as the language calls itself, such as "Deutsch"
}

// LanguageChoice is what the settings of VimFrame show for the language of the
// help texts: the saved choice and the translations to choose from.
type LanguageChoice struct {
	// Choice is "auto" (the option 'helplang' of Vim), "en" or the code of a
	// translation.
	Choice string `json:"choice"`
	// Options are the translations that Vim has, sorted by code. Empty if there
	// is none, then the choice changes nothing. A saved choice that is not found
	// any more stays in the list until it is changed.
	Options []LanguageOption `json:"options"`
}

// Language returns the saved choice and the translations of the help. It is the
// same choice as on the settings page of the help (help.json).
func (s *Server) Language() LanguageChoice {
	v, _ := s.store.load() // an unreadable file: the defaults apply, as in the help
	choice := LanguageChoice{Choice: v.HelpLanguage, Options: []LanguageOption{}}
	info, err := s.info()
	if err != nil || len(info.Translations) == 0 {
		return choice
	}
	codes := make([]string, 0, len(info.Translations)+1)
	for code := range info.Translations {
		codes = append(codes, code)
	}
	if v.HelpLanguage != "auto" && v.HelpLanguage != "en" && !slices.Contains(codes, v.HelpLanguage) {
		codes = append(codes, v.HelpLanguage)
	}
	slices.Sort(codes)
	for _, code := range codes {
		choice.Options = append(choice.Options, LanguageOption{Code: code, Name: languageName(code)})
	}
	return choice
}

// SetLanguage saves the language of the help texts: "auto", "en" or the code of
// a translation. The other settings of the help stay as they are.
func (s *Server) SetLanguage(code string) error {
	if !validHelpLanguage(code) {
		return fmt.Errorf("help language %q: not \"auto\" or two small letters", code)
	}
	// A file that cannot be read is ignored by the help as well; saving replaces it.
	v, _ := s.store.load()
	v.HelpLanguage = code
	return s.store.save(v)
}
