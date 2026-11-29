// Verbindung zwischen Oberfläche und Vim-Prozess.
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

// Klein genug, damit Wails die Ereignisse direkt und in Reihenfolge zustellt.
const chunkSize = 4096

// Wird vor der vimrc ausgeführt, die vimrc behält also das letzte Wort.
// Die Maus ist nicht bei jedem Vim von sich aus an, z. B. nicht bei Ubuntu.
// Ohne 24-Bit-Farben läuft Vim unter Windows mit 16 Farben und füllt den
// Hintergrund mancher Farbschemas nicht vollständig.
const vimSetup = "silent! set mouse=a | silent! set termguicolors"

// terminalEnv ist die Umgebung für Vim. Sein Terminal ist immer xterm.js,
// egal von wo vimframe gestartet wurde. Windows braucht TERM nicht.
func terminalEnv() []string {
	env := os.Environ()
	if runtime.GOOS != "windows" {
		// Bei doppelten Namen zählt der letzte.
		env = append(env, "TERM=xterm-256color")
	}
	return env
}

// TerminalService: Öffentliche Methoden sind aus JavaScript aufrufbar.
type TerminalService struct {
	app       *application.App
	args      []string
	onStarted func(vim string)
	onFile    func(path string)               // aktive Datei in Vim hat gewechselt
	onBuffers func(Buffers)                   // offene Dateien in Vim haben sich geändert
	onStatus  func(Status)                    // Cursor oder Dateiart in Vim haben sich geändert
	onSaveAs  func(SaveRequest)               // Vim braucht einen Dateinamen
	onWritten func()                          // Vim hat unter neuem Namen gespeichert
	onColors  func(Colors)                    // Farbschemas oder die Wahl haben sich geändert
	onPreview func(Preview)                   // Text für die Markdown-Vorschau
	onFolder  func(path string, previews int) // Vim ist im neuen Ordner
	onSession func(openFiles)                 // Vim beendet sich: was offen ist
	onExit    func()                          // Vim ist beendet
	// restoreEnv sagt Vim, was es wieder öffnen soll (session.go).
	restoreEnv func() []string
	// Die Sprache wurde gesetzt (language.go).
	onLanguage func(lang string)
	settings   string // Einstellungsdatei

	mu      sync.Mutex
	pty     pty.Pty
	cmd     *pty.Cmd
	link    *vimLink // nil, wenn die Verbindung nicht eingerichtet werden konnte
	running bool
	closing bool // Schliessen angefragt, Vim wartet evtl. auf eine Antwort
}

// Start startet Vim in einem Pseudo-Terminal (unter Windows: ConPTY).
func (s *TerminalService) Start(cols, rows int) error {
	path, err := s.start(cols, rows)
	if err != nil {
		return err
	}
	// Ausserhalb der Sperre: SetTitle läuft über den Fenster-Thread.
	s.onStarted(path)
	return nil
}

func (s *TerminalService) start(cols, rows int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return "", errors.New(tr("vimRunning"))
	}
	path, err := findVim()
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
	args := []string{"--cmd", vimSetup}
	// Ohne Verbindung läuft Vim trotzdem, nur ohne die Zusatzfunktionen.
	link, linkErr := newVimLink(vimHandlers{
		file:    s.onFile,
		buffers: s.onBuffers,
		status:  s.onStatus,
		saveAs:  s.onSaveAs,
		written: s.onWritten,
		colors:  s.onColors,
		preview: s.onPreview,
		folder:  s.onFolder,
		session: s.onSession,
	})
	if linkErr == nil {
		args = append(args, link.args()...)
	}
	cmd := p.Command(path, append(args, s.args...)...)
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

	go s.read(p)
	go s.wait(p, cmd)
	return path, nil
}

// connection liefert die Befehlsleitung zum laufenden Vim.
func (s *TerminalService) connection() (*vimLink, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.link == nil {
		return nil, errors.New(tr("noConnection"))
	}
	return s.link, nil
}

// Write reicht Tastatureingaben an Vim weiter.
func (s *TerminalService) Write(data string) error {
	s.mu.Lock()
	p, running := s.pty, s.running
	// Automatische Meldungen des Terminals (z. B. Fokuswechsel) beginnen
	// mit ESC [ und zählen nicht als Antwort auf eine Rückfrage von Vim.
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

// Resize meldet Vim die neue Grösse.
func (s *TerminalService) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || !validSize(cols, rows) {
		return nil
	}
	return s.pty.Resize(cols, rows)
}

func validSize(cols, rows int) bool {
	return cols > 0 && rows > 0 && cols < 1000 && rows < 1000
}

// read schickt die Ausgabe von Vim an die Oberfläche.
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

func (s *TerminalService) send(b []byte) {
	s.app.Event.Emit("vim:data", base64.StdEncoding.EncodeToString(b))
}

// wait reagiert auf das Ende von Vim.
func (s *TerminalService) wait(p pty.Pty, cmd *pty.Cmd) {
	err := cmd.Wait()

	s.mu.Lock()
	s.running = false
	link := s.link
	s.mu.Unlock()

	if link != nil {
		// Die letzte Meldung von Vim ist vielleicht noch unterwegs.
		link.drain(time.Second)
		link.close()
	}
	if s.onExit != nil {
		s.onExit()
	}

	// Restliche Ausgabe abholen, dann das Terminal schliessen.
	time.Sleep(100 * time.Millisecond)
	p.Close()

	if err != nil {
		// Fenster offen lassen, damit man die Meldung sieht.
		s.send([]byte("\r\n[" + tr("vimFailed") + ": " + err.Error() + "]\r\n"))
		return
	}
	s.app.Quit()
}

// requestClose liefert true, wenn das Fenster sofort schliessen darf.
// Läuft Vim noch, bekommt es ":confirm qall"; endet Vim, endet die App.
func (s *TerminalService) requestClose() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return true
	}
	// Nicht doppelt senden, solange Vim auf eine Antwort wartet.
	if !s.closing {
		s.closing = true
		p := s.pty
		// Ctrl-\ Ctrl-N führt aus jedem Modus in den Normalmodus.
		go p.Write([]byte("\x1c\x0e:confirm qall\r"))
	}
	return false
}

// Quit beendet die App wie das Schliessen des Fensters: Vim fragt zuerst.
func (s *TerminalService) Quit() {
	if s.requestClose() {
		s.app.Quit()
	}
}

// shutdown verhindert, dass vim.exe verwaist zurückbleibt.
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
