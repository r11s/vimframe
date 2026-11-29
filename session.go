// Der letzte Stand: Was beim Schliessen offen war, kommt beim nächsten Start
// wieder.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// SessionFile ist eine offene Datei mit der Cursorposition.
type SessionFile struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"` // wie col() in Vim, also in Bytes
}

// openFiles meldet Vim beim Beenden und bekommt es beim nächsten Start.
type openFiles struct {
	Files  []SessionFile `json:"files"`
	Active string        `json:"active"`
}

// windowState ist Platz und Grösse des Fensters, wenn es nicht maximiert ist.
type windowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// PreviewLayout sagt, ob die Markdown-Vorschau offen ist, wo und wie gross.
type PreviewLayout struct {
	Open   bool   `json:"open"`
	Place  string `json:"place"`  // "right", "below" oder "window"
	Width  int    `json:"width"`  // rechts, 0: die Hälfte
	Height int    `json:"height"` // unten, 0: die Hälfte
}

// valid ersetzt, was die Oberfläche nicht versteht.
func (p PreviewLayout) valid() PreviewLayout {
	if p.Place != "below" && p.Place != "window" {
		p.Place = "right"
	}
	p.Width, p.Height = max(p.Width, 0), max(p.Height, 0)
	return p
}

// session steht in session.json neben den Einstellungen.
type session struct {
	Folder string `json:"folder,omitempty"`
	openFiles
	Window        *windowState  `json:"window,omitempty"`
	HideExplorer  bool          `json:"hideExplorer,omitempty"`
	HideStatusBar bool          `json:"hideStatusBar,omitempty"`
	Preview       PreviewLayout `json:"preview"`
	PreviewWindow *windowState  `json:"previewWindow,omitempty"`
}

// Layout braucht die Oberfläche beim Start.
type Layout struct {
	Folder    *Folder       `json:"folder"` // null: keiner
	Explorer  bool          `json:"explorer"`
	StatusBar bool          `json:"statusBar"`
	Preview   PreviewLayout `json:"preview"`
}

// So viele Dateien werden höchstens wieder geöffnet.
const maxRestored = 100

// sessionPath liegt neben der Einstellungsdatei, "" ohne diese.
func sessionPath(settings string) string {
	if settings == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(settings), "session.json")
}

// loadSession: Fehlt die Datei oder ist sie unlesbar, ist nichts gemerkt.
func loadSession(path string) session {
	var s session
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return session{}
	}
	return s
}

func saveSession(path string, s session) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// SessionService: Öffentliche Methoden sind aus JavaScript aufrufbar.
type SessionService struct {
	files    *FileService
	path     string  // "": nichts merken
	withArgs bool    // mit Dateien gestartet: Ordner und Tabs bleiben aussen vor
	last     session // Stand beim Start

	window     func() (windowState, bool) // wie das Fenster gerade ist
	showWindow func(*windowState)         // das gemerkte herstellen, nil: keines
	// Das eigene Vorschaufenster, false ohne Neues.
	previewWindow func() (windowState, bool)

	mu                          sync.Mutex
	hideExplorer, hideStatusBar bool
	preview                     PreviewLayout
	open                        *openFiles // von Vim beim Beenden
}

func newSessionService(files *FileService, path string, withArgs bool) *SessionService {
	last := loadSession(path)
	return &SessionService{
		files: files, path: path, withArgs: withArgs, last: last,
		hideExplorer: last.HideExplorer, hideStatusBar: last.HideStatusBar,
		preview: last.Preview.valid(),
	}
}

// Restore stellt Fenster und Ordner wieder her. Die Oberfläche ruft es vor
// dem Start von Vim auf.
func (s *SessionService) Restore() Layout {
	if s.showWindow != nil {
		s.showWindow(s.last.Window)
	}
	layout := Layout{Explorer: !s.last.HideExplorer, StatusBar: !s.last.HideStatusBar,
		Preview: s.last.Preview.valid()}
	if folder := s.folderToRestore(); folder != "" {
		s.files.restoreFolder(folder)
		layout.Folder = &Folder{Name: filepath.Base(folder), Path: folder}
	}
	return layout
}

// SetLayout meldet, was die Oberfläche gerade zeigt.
func (s *SessionService) SetLayout(explorer, statusBar bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hideExplorer, s.hideStatusBar = !explorer, !statusBar
}

// SetPreviewLayout meldet, wie die Vorschau gerade eingestellt ist.
func (s *SessionService) SetPreviewLayout(preview PreviewLayout) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.preview = preview.valid()
}

func (s *SessionService) folderToRestore() string {
	if s.withArgs || s.last.Folder == "" || !isDir(s.last.Folder) {
		return ""
	}
	return s.last.Folder
}

// vimEnv sagt dem Vim-Skript, was es wieder öffnen soll.
func (s *SessionService) vimEnv() []string {
	if s.withArgs {
		return nil
	}
	restore := struct {
		Folder string `json:"folder"`
		openFiles
	}{s.folderToRestore(), s.last.openFiles}
	if restore.Folder == "" && len(restore.Files) == 0 {
		return nil
	}
	if restore.Files == nil {
		restore.Files = []SessionFile{} // für Vim eine Liste, nicht null
	}
	restore.Files = restore.Files[:min(len(restore.Files), maxRestored)]
	data, err := json.Marshal(restore)
	if err != nil {
		return nil
	}
	return []string{"VIMFRAME_RESTORE=" + string(data)}
}

// setOpen: Vim beendet sich und meldet, was offen ist.
func (s *SessionService) setOpen(open openFiles) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open = &open
}

// save schreibt den Stand, wenn Vim beendet ist. Bei mehreren Fenstern von
// vimframe gilt das zuletzt geschlossene.
func (s *SessionService) save() error {
	if s.path == "" {
		return nil
	}
	// Neu lesen: Was dieses Fenster nicht ändert, bleibt.
	now := loadSession(s.path)
	if s.window != nil {
		if state, ok := s.window(); ok {
			now.Window = &state
		}
	}
	if s.previewWindow != nil {
		if state, ok := s.previewWindow(); ok {
			now.PreviewWindow = &state
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now.HideExplorer, now.HideStatusBar = s.hideExplorer, s.hideStatusBar
	now.Preview = s.preview
	// Ein Start mit Dateien ändert Ordner und Tabs nur, wenn man darin einen
	// Ordner geöffnet hat. Ohne Meldung von Vim bleibt der alte Stand.
	if s.open != nil && (!s.withArgs || s.files.openedFolder()) {
		now.openFiles = *s.open
		now.Folder = s.files.folder()
	}
	return saveSession(s.path, now)
}
