// session.go: the last state. What was open when closing comes back at the next
// start.
//
// At the start: Restore (window, folder, what is visible) and vimEnv (files for
// Vim). At the end: Vim reports its open files (setOpen), then save writes
// session.json.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// SessionFile is an open file with the cursor position.
type SessionFile struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"` // like col() in Vim, so in bytes
}

// openFiles is what Vim reports when quitting and gets back at the next start.
type openFiles struct {
	Files  []SessionFile `json:"files"`
	Active string        `json:"active"`
}

// windowState is position and size of the window when it is not maximised.
type windowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// PreviewLayout says whether the Markdown preview is open, where and how big.
type PreviewLayout struct {
	Open   bool   `json:"open"`
	Place  string `json:"place"`  // "right", "below" or "window"
	Width  int    `json:"width"`  // on the right, 0: half
	Height int    `json:"height"` // below, 0: half
}

// valid replaces what the user interface does not understand.
func (p PreviewLayout) valid() PreviewLayout {
	if p.Place != "below" && p.Place != "window" {
		p.Place = "right"
	}
	p.Width, p.Height = max(p.Width, 0), max(p.Height, 0)
	return p
}

// session is the content of session.json, next to the settings.
type session struct {
	Folder string `json:"folder,omitempty"`
	openFiles
	Window        *windowState  `json:"window,omitempty"`
	HideExplorer  bool          `json:"hideExplorer,omitempty"`
	HideStatusBar bool          `json:"hideStatusBar,omitempty"`
	Preview       PreviewLayout `json:"preview"`
	PreviewWindow *windowState  `json:"previewWindow,omitempty"`
}

// Layout is what the user interface needs at the start.
type Layout struct {
	Folder    *Folder       `json:"folder"` // null: none
	Explorer  bool          `json:"explorer"`
	StatusBar bool          `json:"statusBar"`
	Preview   PreviewLayout `json:"preview"`
}

// At most this many files are opened again.
const maxRestored = 100

// sessionPath is next to the settings file, "" without that.
func sessionPath(settings string) string {
	if settings == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(settings), "session.json")
}

// loadSession reads the last state. If the file is missing or unreadable,
// nothing is remembered.
func loadSession(path string) session {
	var s session
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return session{}
	}
	return s
}

// saveSession writes session.json and creates its folder if needed.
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

// SessionService collects the last state and saves it. Its public methods can
// be called from JavaScript.
type SessionService struct {
	files    *FileService
	path     string  // "": remember nothing
	withArgs bool    // started with files: folder and tabs are left out
	last     session // state at the start

	window     func() (windowState, bool) // how the window is right now
	showWindow func(*windowState)         // restore the remembered one, nil: none
	// The separate preview window, false if there is nothing new.
	previewWindow func() (windowState, bool)

	mu                          sync.Mutex
	hideExplorer, hideStatusBar bool
	preview                     PreviewLayout
	open                        *openFiles // from Vim when quitting
}

// newSessionService reads the last state. Called by main.go.
func newSessionService(files *FileService, path string, withArgs bool) *SessionService {
	last := loadSession(path)
	return &SessionService{
		files: files, path: path, withArgs: withArgs, last: last,
		hideExplorer: last.HideExplorer, hideStatusBar: last.HideStatusBar,
		preview: last.Preview.valid(),
	}
}

// Restore restores window and folder. The user interface calls it before
// starting Vim.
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

// SetLayout reports what the user interface shows right now.
func (s *SessionService) SetLayout(explorer, statusBar bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hideExplorer, s.hideStatusBar = !explorer, !statusBar
}

// SetPreviewLayout reports how the preview is set right now.
func (s *SessionService) SetPreviewLayout(preview PreviewLayout) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.preview = preview.valid()
}

// folderToRestore returns the last folder, "" if it shall not or cannot be
// opened again.
func (s *SessionService) folderToRestore() string {
	if s.withArgs || s.last.Folder == "" || !isDir(s.last.Folder) {
		return ""
	}
	return s.last.Folder
}

// vimEnv tells the Vim script what to open again.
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
		restore.Files = []SessionFile{} // a list for Vim, not null
	}
	restore.Files = restore.Files[:min(len(restore.Files), maxRestored)]
	data, err := json.Marshal(restore)
	if err != nil {
		return nil
	}
	return []string{"VIMFRAME_RESTORE=" + string(data)}
}

// setOpen: Vim is quitting and reports what is open.
func (s *SessionService) setOpen(open openFiles) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open = &open
}

// save writes the state when Vim has ended. With several vimframe windows the
// one closed last counts.
func (s *SessionService) save() error {
	if s.path == "" {
		return nil
	}
	// Read again: what this window does not change stays.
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
	// A start with files changes folder and tabs only if a folder was opened in
	// it. Without a message from Vim the old state stays.
	if s.open != nil && (!s.withArgs || s.files.openedFolder()) {
		now.openFiles = *s.open
		now.Folder = s.files.folder()
	}
	return saveSession(s.path, now)
}
