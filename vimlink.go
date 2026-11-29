// Zweite Leitung zu Vim: ein JSON-Channel für Befehle und Meldungen.
// Siehe ":help channel.txt" in Vim.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"os"
	"sync"
	"time"
)

//go:embed vim/vimframe.vim
var vimScript []byte

//go:embed vim/themes.vim
var themesScript []byte

// Buffer ist eine in Vim offene Datei.
type Buffer struct {
	Nr       int    `json:"nr"`
	Name     string `json:"name"` // voller Pfad, "" ohne Namen
	Modified bool   `json:"modified"`
}

// Buffers sind alle offenen Dateien, für die Tabs.
type Buffers struct {
	List    []Buffer `json:"list"`
	Current int      `json:"current"` // Nummer im aktiven Fenster
}

// Status beschreibt das aktive Fenster, für Statusleiste und Rand.
type Status struct {
	Line     int    `json:"line"` // 0: nichts anzeigen
	Column   int    `json:"column"`
	Encoding string `json:"encoding"`
	BOM      bool   `json:"bom"`
	Format   string `json:"format"` // 'fileformat': unix, dos oder mac
	Filetype string `json:"filetype"`
	Markdown bool   `json:"isMarkdown"` // dafür gibt es die Vorschau
	// Hintergrund des Farbschemas als "#rrggbb", "" ohne eigene Farbe.
	Background string `json:"background"`
	Scheme     string `json:"scheme"` // aktives Farbschema, "" ohne
	Theme      string `json:"theme"`  // "light" oder "dark", für den Rahmen
}

// SaveRequest: Vim bittet um den Dialog "Speichern unter".
type SaveRequest struct {
	Nr   int    // Buffer, der gespeichert werden soll
	Dir  string // Vorschlag für den Ordner
	Name string // Vorschlag für den Namen, "" ohne Namen
}

// vimHandlers nimmt die Meldungen von Vim entgegen.
type vimHandlers struct {
	file    func(path string) // aktive Datei hat gewechselt
	buffers func(Buffers)     // offene Dateien haben sich geändert
	status  func(Status)      // Cursor oder Dateiart haben sich geändert
	saveAs  func(SaveRequest) // Vim braucht einen Dateinamen
	written func()            // unter neuem Namen gespeichert
	colors  func(Colors)      // Farbschemas und Wahl aus dem Menü
	preview func(Preview)     // Text für die Markdown-Vorschau
	// Anderer Ordner: alle Dateien sind zu. previews zählt die bisherigen
	// Texte für die Vorschau.
	folder func(path string, previews int)
	// Vim beendet sich und meldet, was offen ist.
	session func(openFiles)
}

// vimLink wartet auf genau ein Vim, das sich mit dem Token ausweist.
type vimLink struct {
	listener net.Listener
	token    string
	script   string // temporäre Datei mit dem Vim-Skript
	themes   string // ebenso, für das Einteilen der Farbschemas
	on       vimHandlers
	done     chan struct{} // zu, wenn Vim nichts mehr meldet

	mu     sync.Mutex
	conn   net.Conn
	closed bool
}

func newVimLink(on vimHandlers) (*vimLink, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	script, err := writeScript(vimScript)
	if err != nil {
		return nil, err
	}
	themes, err := writeScript(themesScript)
	if err != nil {
		os.Remove(script)
		return nil, err
	}
	// Nur von diesem Rechner erreichbar; den Port wählt das System.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Remove(script)
		os.Remove(themes)
		return nil, err
	}
	l := &vimLink{
		listener: listener,
		token:    hex.EncodeToString(secret),
		script:   script,
		themes:   themes,
		on:       on,
		done:     make(chan struct{}),
	}
	go l.accept()
	return l, nil
}

func writeScript(content []byte) (string, error) {
	f, err := os.CreateTemp("", "vimframe-*.vim")
	if err != nil {
		return "", err
	}
	_, err = f.Write(content)
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// args lässt Vim das Skript laden. Der Pfad kommt über die Umgebung, damit
// Leerzeichen und Sonderzeichen darin nicht stören.
func (l *vimLink) args() []string {
	return []string{"-c", "execute 'source' fnameescape($VIMFRAME_SCRIPT)"}
}

// env enthält Adresse und Token. In der Befehlszeile stünden sie für andere
// Programme sichtbar.
func (l *vimLink) env() []string {
	return []string{
		"VIMFRAME_ADDR=" + l.listener.Addr().String(),
		"VIMFRAME_TOKEN=" + l.token,
		"VIMFRAME_SCRIPT=" + l.script,
		"VIMFRAME_THEMES=" + l.themes,
	}
}

func (l *vimLink) accept() {
	for {
		conn, err := l.listener.Accept()
		if err != nil {
			return // Listener geschlossen
		}
		go l.serve(conn)
	}
}

func (l *vimLink) serve(conn net.Conn) {
	defer conn.Close()

	// Bis zum gültigen Token: wenig Zeit und wenig Daten.
	limited := &io.LimitedReader{R: conn, N: 4096}
	dec := json.NewDecoder(limited)
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	hello, err := readEvent(dec)
	if err != nil || hello.Event != "hello" ||
		subtle.ConstantTimeCompare([]byte(hello.Token), []byte(l.token)) != 1 {
		return
	}
	if !l.adopt(conn) {
		return
	}
	defer close(l.done)
	limited.N = math.MaxInt64
	_ = conn.SetReadDeadline(time.Time{})

	if l.send("ex", "echomsg '"+tr("connected")+"'") != nil || l.send("redraw", "") != nil {
		return
	}
	// Erst jetzt öffnet Vim, was beim letzten Mal offen war (falls verlangt).
	if l.send("call", "VimframeRestore", []any{}) != nil {
		return
	}
	previews := 0
	for {
		ev, err := readEvent(dec)
		if err != nil {
			return
		}
		switch ev.Event {
		case "file":
			l.on.file(ev.Name)
		case "buffers":
			l.on.buffers(Buffers{List: ev.List, Current: ev.Current})
		case "status":
			l.on.status(ev.Status)
		case "saveas":
			// Der Dialog bleibt offen: das Lesen läuft weiter.
			go l.on.saveAs(SaveRequest{Nr: ev.Nr, Dir: ev.Dir, Name: ev.Name})
		case "written":
			l.on.written()
		case "colors":
			l.on.colors(ev.Colors)
		case "preview":
			previews++
			ev.Preview.Seq = previews
			l.on.preview(ev.Preview)
		case "folder":
			l.on.folder(ev.Name, previews)
		case "session":
			if l.on.session != nil {
				l.on.session(openFiles{Files: ev.Files, Active: ev.Active})
			}
		}
	}
}

// adopt übernimmt die erste angemeldete Verbindung und nimmt danach keine
// weiteren mehr an.
func (l *vimLink) adopt(conn net.Conn) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed || l.conn != nil {
		return false
	}
	l.conn = conn
	l.listener.Close()
	return true
}

type vimEvent struct {
	Event   string   `json:"event"`
	Token   string   `json:"token"`
	Name    string   `json:"name"`
	Nr      int      `json:"nr"`  // bei "saveas"
	Dir     string   `json:"dir"` // bei "saveas"
	List    []Buffer `json:"list"`
	Current int      `json:"current"`
	// bei "session"
	Files   []SessionFile `json:"files"`
	Active  string        `json:"active"`
	Status                // bei "status"
	Colors                // bei "colors"
	Preview               // bei "preview"
}

// readEvent liest eine Nachricht der Form [nummer, {...}].
func readEvent(dec *json.Decoder) (vimEvent, error) {
	var msg []json.RawMessage
	var ev vimEvent
	if err := dec.Decode(&msg); err != nil {
		return ev, err
	}
	if len(msg) != 2 {
		return ev, nil // unbekannte Nachricht ignorieren
	}
	if err := json.Unmarshal(msg[1], &ev); err != nil {
		return vimEvent{}, nil
	}
	return ev, nil
}

// send schickt einen Channel-Befehl wie ["ex", "..."] an Vim.
func (l *vimLink) send(command ...any) error {
	data, err := json.Marshal(command)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.conn == nil {
		return errors.New(tr("noConnection"))
	}
	_, err = l.conn.Write(append(data, '\n'))
	return err
}

// open lässt Vim eine Datei öffnen (Funktion in vim/vimframe.vim).
func (l *vimLink) open(path string) error {
	return l.send("call", "VimframeOpen", []any{path})
}

// save lässt Vim die aktive Datei speichern.
func (l *vimLink) save() error {
	return l.send("call", "VimframeSave", []any{})
}

// newFile lässt Vim eine neue, leere Datei anlegen.
func (l *vimLink) newFile() error {
	return l.send("call", "VimframeNew", []any{})
}

// saveAs lässt Vim um den Dialog "Speichern unter" bitten.
func (l *vimLink) saveAs() error {
	return l.send("call", "VimframeSaveAs", []any{})
}

// write lässt Vim den Buffer nr unter path speichern.
func (l *vimLink) write(nr int, path string) error {
	return l.send("call", "VimframeWrite", []any{nr, path})
}

// colors wählt ein Farbschema, "" heisst: wie in der vimrc.
func (l *vimLink) colors(name, theme string) error {
	return l.send("call", "VimframeColors", []any{name, theme})
}

// preview schaltet die Markdown-Vorschau ein oder aus.
func (l *vimLink) preview(on bool) error {
	value := 0
	if on {
		value = 1
	}
	return l.send("call", "VimframePreview", []any{value})
}

// resendPreview lässt Vim den Text der Vorschau noch einmal schicken.
func (l *vimLink) resendPreview() error {
	return l.send("call", "VimframePreviewResend", []any{})
}

// show lässt Vim eine offene Datei anzeigen.
func (l *vimLink) show(nr int) error {
	return l.send("call", "VimframeShow", []any{nr})
}

// closeBuffer lässt Vim eine offene Datei schliessen.
func (l *vimLink) closeBuffer(nr int) error {
	return l.send("call", "VimframeClose", []any{nr})
}

// changeDir setzt den Arbeitsordner von Vim.
func (l *vimLink) changeDir(path string) error {
	return l.send("call", "VimframeCd", []any{path})
}

// switchFolder lässt Vim alle Dateien schliessen und in den Ordner wechseln.
// Danach meldet es "folder", bei Abbruch einer Rückfrage nichts.
func (l *vimLink) switchFolder(path string) error {
	return l.send("call", "VimframeFolder", []any{path})
}

// drain wartet, bis alles gelesen ist, was das beendete Vim geschickt hat.
func (l *vimLink) drain(timeout time.Duration) {
	l.mu.Lock()
	connected := l.conn != nil
	l.mu.Unlock()
	if !connected {
		return
	}
	select {
	case <-l.done:
	case <-time.After(timeout):
	}
}

// close darf mehrfach aufgerufen werden.
func (l *vimLink) close() {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return
	}
	l.closed = true
	l.listener.Close()
	if l.conn != nil {
		l.conn.Close()
		l.conn = nil
	}
	os.Remove(l.script)
	os.Remove(l.themes)
}
