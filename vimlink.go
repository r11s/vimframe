// vimlink.go: the second connection to Vim, for commands and messages.
//
// Vim can connect to another program by itself and exchange messages with it in
// JSON format (a "channel", see ":help channel.txt" in Vim). VimFrame listens on
// 127.0.0.1, the script vim/vimframe.vim connects there.
//
//	command:  VimFrame -> Vim   ["call", "VimframeOpen", ["C:\\a.txt"]]
//	message:  Vim -> VimFrame   [1, {"event": "file", "name": "C:\\a.txt"}]
//
// So that no other program can pretend to be Vim, the first message must contain
// a secret random word (the token).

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

// The two Vim scripts are built into the program (go:embed). At run time they
// are written to temporary files, so Vim can load them.
//
//go:embed vim/vimframe.vim
var vimScript []byte

//go:embed vim/themes.vim
var themesScript []byte

// Buffer is a file that is open in Vim.
//
// The `json:"…"` notes say under which name a field appears in the messages.
// The same applies to the following types.
type Buffer struct {
	Nr       int    `json:"nr"`
	Name     string `json:"name"` // full path, "" without a name
	Modified bool   `json:"modified"`
	Markdown bool   `json:"markdown"` // the reading view exists for these
	HTML     bool   `json:"html"`     // and for these
	Image    bool   `json:"image"`    // an image file, shown from the file
	SVG      bool   `json:"svg"`      // a drawing, shown from Vim's text
	Binary   bool   `json:"binary"`   // not text, shown as hex from the file
}

// Popup is the message "popup": the right mouse button wants a menu (the
// window shows it). Vim has already moved the cursor to the click.
type Popup struct {
	Selecting bool `json:"selecting"` // Vim has a selection
}

// Buffers are all open files, the tabs are made from them.
type Buffers struct {
	List    []Buffer `json:"list"`
	Current int      `json:"current"` // number in the active window
}

// Status describes Vim's active window, for the status bar and the frame.
type Status struct {
	Line     int    `json:"line"` // 0: show nothing
	Column   int    `json:"column"`
	Encoding string `json:"encoding"`
	BOM      bool   `json:"bom"`
	Format   string `json:"format"` // 'fileformat': unix, dos or mac
	Filetype string `json:"filetype"`
	// Background of the color scheme as "#rrggbb", "" without an own color.
	Background string `json:"background"`
	Scheme     string `json:"scheme"` // active color scheme, "" without
	Theme      string `json:"theme"`  // "light" or "dark", for the frame
	// Colors of the scheme for the frame, "#rrggbb"; empty without them.
	Frame FrameColors `json:"frame"`
	// For the check marks in the menu: how Vim shows the active file.
	Number         bool `json:"number"`
	RelativeNumber bool `json:"relativeNumber"`
	CursorLine     bool `json:"cursorLine"`
	Wrap           bool `json:"wrap"`
	// Not "list": that name is taken by the message "buffers" (see Message).
	Invisible    bool   `json:"invisible"`
	ExpandTab    bool   `json:"expandTab"`
	HlSearch     bool   `json:"hlSearch"`
	IgnoreCase   bool   `json:"ignoreCase"`
	SmartCase    bool   `json:"smartCase"`
	Indent       int    `json:"indent"`       // 'shiftwidth' of the file
	Spell        string `json:"spell"`        // 'spelllang' if 'spell' is on, else ""
	Clipboard    bool   `json:"clipboard"`    // 'clipboard' has "unnamed"
	HasClipboard bool   `json:"hasClipboard"` // Vim can use the system clipboard
	// mode() of Vim, for the shape of the cursor.
	Mode string `json:"mode"`
	// Colors of the cursor and of the character under it as "#rrggbb", "" for
	// the defaults of the terminal.
	CursorColor string `json:"cursorColor"`
	CursorText  string `json:"cursorText"`
}

// FrameColors are the colors the frame around Vim is drawn from (frame.js).
type FrameColors struct {
	Back   string `json:"back"`   // background of Normal
	Text   string `json:"text"`   // text of Normal
	Accent string `json:"accent"` // "" if the scheme has none that can be seen
}

// SaveRequest is Vim's request for the "Save As" dialog. The console version
// of Vim has none of its own.
type SaveRequest struct {
	Nr   int    // buffer to be saved
	Dir  string // suggested folder
	Name string // suggested name, "" without a name
}

// RuntimeInfo is what Vim reports about its help files: $VIMRUNTIME, the
// tags-xx files of the translations found in 'runtimepath', and 'helplang'.
type RuntimeInfo struct {
	Dir  string
	Tags []string
	Lang string
}

// vimHandlers are the functions called for Vim's messages. terminal.go passes
// on here what main.go has filled in.
type vimHandlers struct {
	file    func(path string) // the active file has changed
	buffers func(Buffers)     // the open files have changed
	status  func(Status)      // cursor or file type have changed
	saveAs  func(SaveRequest) // Vim needs a file name
	written func()            // saved under a new name
	colors  func(Colors)      // color schemes and the choice from the menu
	reading func(Reading)     // text for the reading view
	busy    func(Busy)        // a command that may ask starts or has ended
	popup   func(Popup)       // the right mouse button wants a menu
	folder  func(path string) // another folder, all files are closed
	// Vim is quitting and reports what is open.
	session func(openFiles)
	// Where Vim's help files are (VimframeHelpInfo).
	runtime func(RuntimeInfo)
	// Vim has written the HTML page of the active file (VimframeHtml).
	html func(file string)
}

// vimLink is the connection itself. It waits for exactly one Vim that proves
// itself with the token. Every Vim that is started gets a new one.
type vimLink struct {
	listener net.Listener
	token    string
	script   string // temporary file with the Vim script
	themes   string // the same, for sorting the color schemes
	on       vimHandlers
	done     chan struct{} // closed when Vim reports nothing more

	mu     sync.Mutex
	conn   net.Conn
	closed bool
}

// newVimLink prepares everything before Vim starts: create the token, write
// the scripts, listen on a free port. Nobody is connected yet.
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
	// Reachable only from this computer; the system chooses the port.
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
	// Waiting for Vim runs alongside.
	go l.accept()
	return l, nil
}

// writeScript writes a script to a temporary file and returns its path. close
// deletes it again.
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

// args are the arguments that make Vim load the script. The path comes through
// the environment, so spaces and special characters in it do not matter.
func (l *vimLink) args() []string {
	return []string{"-c", "execute 'source' fnameescape($VIMFRAME_SCRIPT)"}
}

// env are the environment variables with address, token and script paths. On
// the command line other programs could see them. The Vim script removes them
// as soon as it has read them.
func (l *vimLink) env() []string {
	return []string{
		"VIMFRAME_ADDR=" + l.listener.Addr().String(),
		"VIMFRAME_TOKEN=" + l.token,
		"VIMFRAME_SCRIPT=" + l.script,
		"VIMFRAME_THEMES=" + l.themes,
	}
}

// accept takes connections until the listener is closed (adopt or close).
// serve checks each one in its own goroutine.
func (l *vimLink) accept() {
	for {
		conn, err := l.listener.Accept()
		if err != nil {
			return // listener closed
		}
		go l.serve(conn)
	}
}

// serve checks a connection and then reads its messages until Vim closes it.
// All messages from Vim come together here: to see what happens on the event
// "status" or "reading", start at the switch at the end.
func (l *vimLink) serve(conn net.Conn) {
	defer conn.Close()

	// Until the token is valid: little time and little data.
	limited := &io.LimitedReader{R: conn, N: 4096}
	dec := json.NewDecoder(limited)
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	// The first message must be "hello" with the right token. How long this
	// comparison takes does not reveal how much of a wrong token is correct.
	hello, err := readEvent(dec)
	if err != nil || hello.Event != "hello" ||
		subtle.ConstantTimeCompare([]byte(hello.Token), []byte(l.token)) != 1 {
		return
	}
	// From now on it is "our" Vim. done is closed on leaving, drain waits for
	// that. The limits for strangers are lifted.
	if !l.adopt(conn) {
		return
	}
	defer close(l.done)
	limited.N = math.MaxInt64
	_ = conn.SetReadDeadline(time.Time{})

	if l.send("ex", "echomsg '"+tr("connected")+"'") != nil || l.send("redraw", "") != nil {
		return
	}
	// Only now Vim opens what was open last time (if asked for).
	if l.send("call", "VimframeRestore", []any{}) != nil {
		return
	}
	// reads numbers the texts for the reading view, so an old one cannot replace
	// a newer one.
	reads := 0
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
			// The dialog stays open: reading goes on.
			go l.on.saveAs(SaveRequest{Nr: ev.Nr, Dir: ev.Dir, Name: ev.Name})
		case "written":
			l.on.written()
		case "colors":
			l.on.colors(ev.Colors)
		case "reading":
			reads++
			ev.Reading.Seq = reads
			l.on.reading(ev.Reading)
		case "busy":
			l.on.busy(Busy{Busy: true})
		case "idle":
			l.on.busy(Busy{Failed: ev.Failed})
		case "popup":
			if l.on.popup != nil {
				l.on.popup(Popup{Selecting: ev.Selecting})
			}
		case "folder":
			l.on.folder(ev.Name)
		case "runtime":
			if l.on.runtime != nil {
				l.on.runtime(RuntimeInfo{Dir: ev.Dir, Tags: ev.Tags, Lang: ev.Lang})
			}
		case "html":
			if l.on.html != nil {
				l.on.html(ev.Name)
			}
		case "session":
			if l.on.session != nil {
				l.on.session(openFiles{Files: ev.Files, Active: ev.Active})
			}
		}
	}
}

// adopt takes the first accepted connection and accepts no others after it.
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

// vimEvent is a message from Vim. Event names the kind, and depending on the
// kind only some fields are filled. Status, Colors and Reading stand there
// without a field name: their fields belong directly to the message
// ("embedded" types).
type vimEvent struct {
	Event string `json:"event"`
	Token string `json:"token"`
	Name  string `json:"name"`
	Nr    int    `json:"nr"`  // with "saveas"
	Dir   string `json:"dir"` // with "saveas" and "runtime"
	// with "runtime"
	Tags    []string `json:"tags"`
	Lang    string   `json:"lang"`
	List    []Buffer `json:"list"`
	Current int      `json:"current"`
	// with "session"
	Files     []SessionFile `json:"files"`
	Active    string        `json:"active"`
	Failed    bool          `json:"failed"`    // with "idle"
	Selecting bool          `json:"selecting"` // with "popup"
	Status                  // with "status"
	Colors                  // with "colors"
	Reading                 // with "reading"
}

// readEvent reads a message of the form [number, {...}]. This is how Vim sends
// messages. Anything that does not fit gives an empty message and is ignored.
func readEvent(dec *json.Decoder) (vimEvent, error) {
	var msg []json.RawMessage
	var ev vimEvent
	if err := dec.Decode(&msg); err != nil {
		return ev, err
	}
	if len(msg) != 2 {
		return ev, nil // ignore unknown message
	}
	if err := json.Unmarshal(msg[1], &ev); err != nil {
		return vimEvent{}, nil
	}
	return ev, nil
}

// send sends Vim a command of the channel, for example ["ex", "..."] for a
// command line command or ["call", function, [arguments]].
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

// open makes Vim open a file.
//
// This and the following methods each call a function in vim/vimframe.vim
// (VimframeOpen, VimframeSave, …). What happens in Vim then is described there.
func (l *vimLink) open(path string) error {
	return l.send("call", "VimframeOpen", []any{path})
}

// save makes Vim save the active file.
func (l *vimLink) save() error {
	return l.send("call", "VimframeSave", []any{})
}

// newFile makes Vim create a new, empty file.
func (l *vimLink) newFile() error {
	return l.send("call", "VimframeNew", []any{})
}

// saveAs makes Vim ask for the "Save As" dialog.
func (l *vimLink) saveAs() error {
	return l.send("call", "VimframeSaveAs", []any{})
}

// write makes Vim save the buffer nr as path.
func (l *vimLink) write(nr int, path string) error {
	return l.send("call", "VimframeWrite", []any{nr, path})
}

// edit makes Vim do an entry of the menu Edit: undo, redo, cut, copy, paste,
// delete or all (select all).
func (l *vimLink) edit(what string) error {
	return l.send("call", "VimframeEdit", []any{what})
}

// vimrc makes Vim open its vimrc.
func (l *vimLink) vimrc() error {
	return l.send("call", "VimframeVimrc", []any{})
}

// colors chooses a color scheme, "" means: as in the vimrc.
func (l *vimLink) colors(name, theme string) error {
	return l.send("call", "VimframeColors", []any{name, theme})
}

// view applies the choice for line numbers and cursor line.
func (l *vimLink) view(view ViewChoice) error {
	return l.send("call", "VimframeView", []any{view})
}

// helpInfo makes Vim report where its help files are.
func (l *vimLink) helpInfo() error {
	return l.send("call", "VimframeHelpInfo", []any{})
}

// html makes Vim convert the active file to an HTML page in the folder dir. The
// answer is the message "html" with the path of the page.
func (l *vimLink) html(dir string) error {
	return l.send("call", "VimframeHtml", []any{dir})
}

// read makes Vim send the text of the file nr for the reading view.
func (l *vimLink) read(nr int) error {
	return l.send("call", "VimframeRead", []any{nr})
}

// goTo puts Vim's cursor into a line of the file nr.
func (l *vimLink) goTo(nr, line int) error {
	return l.send("call", "VimframeGoTo", []any{nr, line})
}

// show makes Vim display an open file.
func (l *vimLink) show(nr int) error {
	return l.send("call", "VimframeShow", []any{nr})
}

// closeBuffer makes Vim close an open file.
func (l *vimLink) closeBuffer(nr int) error {
	return l.send("call", "VimframeClose", []any{nr})
}

// closeOthers makes Vim close all open files but one.
func (l *vimLink) closeOthers(nr int) error {
	return l.send("call", "VimframeCloseOthers", []any{nr})
}

// changeDir sets Vim's working folder.
func (l *vimLink) changeDir(path string) error {
	return l.send("call", "VimframeCd", []any{path})
}

// switchFolder makes Vim close all files and change to the folder. It then
// reports "folder", or nothing if a question is cancelled.
func (l *vimLink) switchFolder(path string) error {
	return l.send("call", "VimframeFolder", []any{path})
}

// closeFolder is like switchFolder: Vim changes to home, and "folder" then
// comes without a name.
func (l *vimLink) closeFolder(home string) error {
	return l.send("call", "VimframeCloseFolder", []any{home})
}

// drain waits until everything the ended Vim has sent is read, but at most
// timeout. Important for the last message "session" with the open files.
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

// close ends the connection and deletes the temporary scripts. Calling it more
// than once does no harm.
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
