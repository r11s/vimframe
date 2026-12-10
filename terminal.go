// terminal.go: starts Vim and connects it with the user interface.
//
// Vim is the ordinary console version. It believes it runs in a terminal: the
// program provides this "pseudo terminal", and in the user interface xterm.js
// draws what Vim prints.
//
//	key      -> app.js -> Write -> pseudo terminal -> Vim
//	Vim      -> pseudo terminal -> read -> event "vim:data" -> xterm.js
//
// For commands and messages ("open this file", "the cursor is here now") there
// is a second connection, see vimlink.go.

package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	pty "github.com/aymanbagabas/go-pty"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// chunkSize: at most this many bytes of Vim's output go into one event.
// Small enough for Wails to deliver the events directly and in order.
const chunkSize = 4096

// vimSetup are commands Vim runs before the vimrc (option --cmd), so the vimrc
// still has the last word.
// The mouse is not on by default in every Vim, for example on Ubuntu.
// Without 24 bit colors Vim on Windows runs with 16 colors and does not fill the
// whole background of some color schemes.
const vimSetup = "silent! set mouse=a | silent! set termguicolors"

// mouseSetup is added to vimSetup unless the menu View says "Mouse as in Neovim"
// is off. The right button opens a menu and first moves the cursor to the click
// ("popup_setpos", as in Neovim), the same on every system (Vim's own default is
// "popup" on Windows and "extend" elsewhere). Vim has no menu then; it tells the
// window to show its own (vim/vimframe.vim, app.js). vimframe.vim also switches
// this while Vim runs.
const mouseSetup = " | silent! set mousemodel=popup_setpos"

// setup returns the commands for --cmd with the choice from the menu.
func setup(view ViewChoice) string {
	if view.neovimMouse() {
		return vimSetup + mouseSetup
	}
	return vimSetup
}

// terminalEnv returns the environment variables for Vim: those of VimFrame,
// on Linux and macOS plus TERM. Vim's terminal is always xterm.js, no matter
// where VimFrame was started from. Windows does not need TERM.
func terminalEnv() []string {
	env := os.Environ()
	if runtime.GOOS != "windows" {
		// With duplicate names the last one counts.
		env = append(env, "TERM=xterm-256color")
	}
	return env
}

// TerminalService is responsible for the running Vim. There is exactly one,
// created in main.go.
//
// Wails makes every public method (name starts with a capital letter) callable
// from JavaScript, see frontend/backend.js. Some of these methods are in other
// files: SetColors (colors.go), SetView (view.go), the language
// (language.go) and Version (version.go).
//
// The fields whose name starts with "on" are functions that main.go fills in.
// So this file needs to know nothing about windows, tabs or titles: it only
// calls them, and main.go decides what happens then.
type TerminalService struct {
	app       *application.App
	args      []string
	onStarted func(vim string)
	onFile    func(path string) // the active file in Vim has changed
	onBuffers func(Buffers)     // the open files in Vim have changed
	onStatus  func(Status)      // cursor or file type in Vim have changed
	onSaveAs  func(SaveRequest) // Vim needs a file name
	onWritten func()            // Vim has saved under a new name
	onColors  func(Colors)      // color schemes or the choice have changed
	onReading func(Reading)     // text for the reading view
	onBusy    func(Busy)        // a command that may ask starts or ends
	onPopup   func(Popup)       // the right mouse button wants a menu
	onFolder  func(path string) // Vim is in the new folder
	onSession func(openFiles)   // Vim is quitting: what is open
	onRuntime func(RuntimeInfo) // where Vim's help files are
	onHtml    func(file string) // Vim has written the HTML page of a file
	onExit    func()            // Vim has quit
	// restoreEnv tells Vim what to open again (session.go).
	restoreEnv func() []string
	// The language was set (language.go).
	onLanguage func(lang string)
	settings   string // settings file

	// Everything from here on changes at run time and is used by several
	// goroutines. It is read and written only while mu is locked.
	mu      sync.Mutex
	pty     pty.Pty
	cmd     *pty.Cmd
	link    *vimLink // nil if the connection could not be set up
	running bool
	closing bool // closing was requested, Vim may be waiting for an answer
}

// Start starts Vim in a pseudo terminal (on Windows: ConPTY). cols and rows
// are width and height in characters.
//
// Called by the user interface once it is ready (app.js, at the very bottom).
func (s *TerminalService) Start(cols, rows int) error {
	path, err := s.start(cols, rows)
	if err != nil {
		return err
	}
	// Outside of the lock: SetTitle runs through the window thread.
	s.onStarted(path)
	return nil
}

// start does the actual work of Start and returns the path of the Vim it
// started:
//
//  1. Find Vim (findvim.go) and create the pseudo terminal.
//  2. Prepare the second connection (vimlink.go).
//  3. Start Vim with arguments and environment.
//  4. Start two goroutines: read reads the output, wait waits for the end.
func (s *TerminalService) start(cols, rows int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return "", errors.New(tr("vimRunning"))
	}
	// The settings are read once more below for the view.
	path, err := findEditor(loadSettings(s.settings))
	if err != nil {
		return "", err
	}
	p, err := pty.New()
	if err != nil {
		return "", fmt.Errorf("%s: %w", tr("pty"), err)
	}
	if validSize(cols, rows) {
		if err := p.Resize(cols, rows); err != nil {
			p.Close()
			return "", fmt.Errorf("%s: %w", tr("terminalSize"), err)
		}
	}
	// The arguments in this order: settings before the vimrc, loading the script
	// of VimFrame, then those of the user (file names).
	view := loadSettings(s.settings).View
	args := []string{"--cmd", setup(view)}
	// Without the connection Vim still runs, only without the extra functions.
	// Vim's messages go to the functions from main.go.
	link, linkErr := newVimLink(vimHandlers{
		file:    s.onFile,
		buffers: s.onBuffers,
		status:  s.onStatus,
		saveAs:  s.onSaveAs,
		written: s.onWritten,
		colors:  s.onColors,
		reading: s.onReading,
		busy:    s.onBusy,
		popup:   s.onPopup,
		folder:  s.onFolder,
		session: s.onSession,
		runtime: s.onRuntime,
		html:    s.onHtml,
	})
	if linkErr == nil {
		args = append(args, link.args()...)
	}
	cmd := p.Command(path, append(args, s.args...)...)
	// Through environment variables the Vim script learns where to connect to,
	// which color scheme and language apply, and what to open again.
	cmd.Env = terminalEnv()
	if linkErr == nil {
		cmd.Env = append(cmd.Env, link.env()...)
		cmd.Env = append(cmd.Env, loadSettings(s.settings).env()...)
		cmd.Env = append(cmd.Env, "VIMFRAME_LANG="+currentLanguage())
		if s.restoreEnv != nil {
			cmd.Env = append(cmd.Env, s.restoreEnv()...)
		}
	}
	if err := cmd.Start(); err != nil {
		p.Close()
		if link != nil {
			link.close()
		}
		return "", fmt.Errorf("%s: %w", tr("vimStart"), err)
	}
	s.pty, s.cmd, s.link, s.running = p, cmd, link, true

	// "go" lets the function run alongside, start returns right away.
	go s.read(p)
	go s.wait(p, cmd)
	return path, nil
}

// connection returns the command connection to the running Vim, or an error if
// Vim is not running or the connection is missing. Whoever wants Vim to do
// something (open a file, save, color scheme) gets it here.
func (s *TerminalService) connection() (*vimLink, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.link == nil {
		return nil, errors.New(tr("noConnection"))
	}
	return s.link, nil
}

// askHelpInfo makes Vim report where its help files are again. The answer comes
// as a message ("runtime", onRuntime).
func (s *TerminalService) askHelpInfo() error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.helpInfo()
}

// askHtml makes Vim write the HTML page of the active file into dir. The answer
// comes as a message ("html", onHtml).
func (s *TerminalService) askHtml(dir string) error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.html(dir)
}

// Write passes keyboard input on to Vim. data comes from xterm.js and already
// contains the character sequences a terminal sends for keys.
func (s *TerminalService) Write(data string) error {
	s.mu.Lock()
	p, running := s.pty, s.running
	// Automatic messages of the terminal (for example a focus change) start with
	// ESC [ and do not count as an answer to a question from Vim.
	if !strings.HasPrefix(data, "\x1b[") {
		s.closing = false
	}
	s.mu.Unlock()

	if !running {
		return nil
	}
	_, err := p.Write([]byte(data))
	return err
}

// Resize tells Vim the new size when the window or the layout inside it
// changes.
func (s *TerminalService) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || !validSize(cols, rows) {
		return nil
	}
	return s.pty.Resize(cols, rows)
}

// validSize rejects sizes that make no sense.
func validSize(cols, rows int) bool {
	return cols > 0 && rows > 0 && cols < 1000 && rows < 1000
}

// read sends Vim's output to the user interface. The loop runs in its own
// goroutine until the terminal is closed.
func (s *TerminalService) read(p pty.Pty) {
	buf := make([]byte, chunkSize)
	for {
		n, err := p.Read(buf)
		if n > 0 {
			s.send(buf[:n])
		}
		if err != nil {
			return
		}
	}
}

// send sends a piece of the output as event "vim:data". Base64, because the
// bytes must arrive unchanged and a piece can end in the middle of a character.
func (s *TerminalService) send(b []byte) {
	s.app.Event.Emit("vim:data", base64.StdEncoding.EncodeToString(b))
}

// wait waits for Vim to end and cleans up. If Vim ends normally, VimFrame ends
// too. In this order:
//
//  1. Wait for Vim's last messages, close the connection.
//  2. onExit: main.go saves the last state (session.go).
//  3. Close the pseudo terminal.
//  4. Quit the app, unless Vim ended with an error.
func (s *TerminalService) wait(p pty.Pty, cmd *pty.Cmd) {
	err := cmd.Wait()

	s.mu.Lock()
	s.running = false
	link := s.link
	s.mu.Unlock()

	if link != nil {
		// Vim's last message may still be on its way.
		link.drain(time.Second)
		link.close()
	}
	if s.onExit != nil {
		s.onExit()
	}

	// Collect the remaining output, then close the terminal.
	time.Sleep(100 * time.Millisecond)
	p.Close()

	if err != nil {
		// Keep the window open, so the message can be read.
		s.send([]byte("\r\n[" + tr("vimFailed") + ": " + err.Error() + "]\r\n"))
		return
	}
	s.app.Quit()
}

// requestClose is asked before the window closes and returns true if it may
// close right away. If Vim is still running, it gets ":confirm qall": Vim then
// asks about unsaved changes itself. When Vim ends, wait quits the app; if you
// cancel in Vim, everything stays open.
func (s *TerminalService) requestClose() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return true
	}
	// Do not send twice while Vim is waiting for an answer.
	if !s.closing {
		s.closing = true
		p := s.pty
		// Ctrl-\ Ctrl-N goes to Normal mode from every mode.
		// Writing runs alongside, so the lock does not wait for Vim.
		go p.Write([]byte("\x1c\x0e:confirm qall\r"))
	}
	return false
}

// Quit is "Quit" in the menu: like closing the window, Vim asks first.
func (s *TerminalService) Quit() {
	if s.requestClose() {
		s.app.Quit()
	}
}

// shutdown is called by Wails at the very end (OnShutdown in main.go). If Vim
// is still running then, it is killed, so no vim.exe is left behind.
func (s *TerminalService) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	if s.link != nil {
		s.link.close()
	}
}
