// fileservice.go: connects file tree, tabs, file system and Vim.
//
// FileService keeps track of the opened folder and the active file. It does not
// change files itself: opening, saving and closing is always done by Vim.

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// FileService does everything about files that the user interface asks for.
// Its public methods can be called from JavaScript (backend.js).
//
// The function fields are filled in by main.go.
type FileService struct {
	term      *TerminalService
	chooseDir func() (string, error) // "" if cancelled
	showFile  func(rel string)       // mark the active file in the tree
	// Vim has closed all files and is in the new folder.
	showFolder func(Folder)

	// File dialogs, "" if cancelled.
	chooseFile func(dir string) (string, error)
	chooseSave func(dir, name string) (string, error)
	showError  func(error) // error without a waiting call from JavaScript

	recent string // recent.json (recent.go), "": remember nothing

	saving sync.Mutex // only one "Save As" dialog at a time

	mu     sync.Mutex
	root   string // opened folder
	opened bool   // a folder was chosen in this window
	active string // full path of the active file in Vim
	// Folders that Vim has not confirmed yet.
	asked map[string]bool
	// The files Vim has open (full paths), for fileedit.go.
	openNames []string
}

// Folder describes the opened folder.
type Folder struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Warning string `json:"warning"`
}

// ChooseFolder shows the folder dialog. The result is null when cancelled, and
// when changing from one folder to another: then Vim first closes all files, and
// only after that the new folder applies (folderSwitched).
func (f *FileService) ChooseFolder() (*Folder, error) {
	path, err := f.chooseDir()
	if err != nil || path == "" {
		return nil, err
	}
	return f.openFolder(path)
}

// openFolder opens a folder the user has chosen, with the dialog or from the
// list (recent.go). The result is that of ChooseFolder.
func (f *FileService) openFolder(path string) (*Folder, error) {
	link, linkErr := f.term.connection()
	if old := f.folder(); linkErr == nil && old != "" && !sameDir(old, path) {
		f.ask(path)
		if linkErr = link.switchFolder(path); linkErr == nil {
			return nil, nil
		}
	}
	f.mu.Lock()
	f.root, f.opened = path, true
	f.mu.Unlock()
	f.remember(path)

	folder := &Folder{Name: filepath.Base(path), Path: path}
	// Vim then works in the same folder.
	if linkErr == nil {
		linkErr = link.changeDir(path)
	}
	if linkErr != nil {
		folder.Warning = tr("folderNotTaken") + ": " + linkErr.Error()
	}
	f.report()
	return folder, nil
}

// CloseFolder closes the opened folder. As when changing the folder, Vim first
// closes all files. The result is true if the folder is closed already (without
// a connection to Vim); otherwise folderSwitched follows with an empty path.
func (f *FileService) CloseFolder() (bool, error) {
	if f.folder() == "" {
		return false, nil
	}
	if link, err := f.term.connection(); err == nil {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "" // Vim stays where it is
		}
		f.ask("")
		if link.closeFolder(home) == nil {
			return false, nil
		}
	}
	f.mu.Lock()
	f.root, f.opened = "", true
	f.mu.Unlock()
	f.report()
	return true, nil
}

// ask notes a change of folder that Vim shall confirm ("": no folder).
func (f *FileService) ask(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.asked == nil {
		f.asked = map[string]bool{}
	}
	f.asked[path] = true
}

// folderSwitched is called when Vim is in the new folder, with an empty path
// when the folder is closed. It only accepts what VimFrame asked for.
func (f *FileService) folderSwitched(path string) {
	f.mu.Lock()
	if !f.asked[path] {
		f.mu.Unlock()
		return
	}
	f.asked = nil
	f.root, f.opened = path, true
	f.mu.Unlock()
	f.remember(path) // before the user interface asks for the list

	folder := Folder{}
	if path != "" {
		folder = Folder{Name: filepath.Base(path), Path: path}
	}
	f.showFolder(folder)
	f.report()
}

// sameDir reports whether both paths mean the same folder.
func sameDir(a, b string) bool {
	first, err1 := os.Stat(a)
	second, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(first, second)
}

// List returns the entries of a subfolder ("" is the folder itself).
func (f *FileService) List(rel string) ([]Entry, error) {
	return listDir(f.folder(), rel)
}

// NewFolder creates a folder with this name inside a folder of the opened
// folder (dir "" is the opened folder itself). The name must be a single name,
// not a path.
func (f *FileService) NewFolder(dir, name string) error {
	path, err := f.newPath(dir, name)
	if err != nil {
		return err
	}
	// Mkdir, not MkdirAll: an existing folder is an error, not a success.
	if err := os.Mkdir(path, 0o777); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return errors.New(tr("nameExists"))
		}
		return err
	}
	return nil
}

// NewFile creates an empty file inside a folder of the opened folder and opens
// it in Vim. The name rules are those of NewFolder.
func (f *FileService) NewFile(dir, name string) error {
	path, err := f.newPath(dir, name)
	if err != nil {
		return err
	}
	// O_EXCL: an existing file is an error, never overwritten.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return errors.New(tr("nameExists"))
		}
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return f.openPath(path)
}

// newPath checks the name of a new file or folder and returns its full path.
func (f *FileService) newPath(dir, name string) (string, error) {
	root := f.folder()
	if root == "" {
		return "", errors.New(tr("noFolder"))
	}
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return "", err
	}
	parent, err := resolve(root, dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, name), nil
}

// checkName accepts a single name for a file or folder: not empty, no "/" or
// "\", no control characters, not "." or "..", and no "." at the end (Windows
// would drop it).
func checkName(name string) error {
	if name == "" {
		return errors.New(tr("nameEmpty"))
	}
	if name == "." || name == ".." || strings.HasSuffix(name, ".") ||
		strings.ContainsAny(name, `/\`) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return errors.New(tr("nameInvalid"))
	}
	return nil
}

// Open opens a file from the folder in Vim.
func (f *FileService) Open(rel string) error {
	path, err := resolve(f.folder(), rel)
	if err != nil {
		return err
	}
	return f.openPath(path)
}

// OpenDialog lets the user choose a file and opens it in Vim.
func (f *FileService) OpenDialog() error {
	f.mu.Lock()
	dir := f.root
	if f.active != "" {
		dir = filepath.Dir(f.active)
	}
	f.mu.Unlock()

	path, err := f.chooseFile(dir)
	if err != nil || path == "" {
		return err
	}
	return f.openPath(path)
}

// openPath checks that path is an ordinary file and opens it in Vim. Used by
// Open and OpenDialog.
func (f *FileService) openPath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// No folders, devices or pipes.
	if !info.Mode().IsRegular() {
		return errors.New(tr("notRegular"))
	}
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.open(path)
}

// New creates a new, empty file in Vim.
func (f *FileService) New() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.newFile()
}

// Save saves the active file in Vim.
func (f *FileService) Save() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.save()
}

// editEntries are the entries of the menu Edit, see VimframeEdit.
var editEntries = []string{"undo", "redo", "cut", "copy", "paste", "delete", "all"}

// Edit makes Vim do an entry of the menu Edit.
func (f *FileService) Edit(what string) error {
	if !slices.Contains(editEntries, what) {
		return errors.New("unknown entry: " + what)
	}
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.edit(what)
}

// OpenVimrc opens the vimrc of Vim, or init.lua of Neovim, in a tab (a new file
// if there is none).
func (f *FileService) OpenVimrc() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.vimrc()
}

// SaveAs saves under a new name. Vim then asks for the dialog (see saveAs).
func (f *FileService) SaveAs() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.saveAs()
}

// saveAs shows the dialog and gives Vim the chosen name.
func (f *FileService) saveAs(request SaveRequest) {
	if !f.saving.TryLock() {
		return
	}
	defer f.saving.Unlock()

	path, err := f.chooseSave(request.Dir, request.Name)
	if err == nil && path != "" {
		var link *vimLink
		if link, err = f.term.connection(); err == nil {
			err = link.write(request.Nr, path)
		}
	}
	if err != nil {
		f.showError(err)
	}
}

// ShowBuffer shows an open file (click on a tab).
func (f *FileService) ShowBuffer(nr int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.show(nr)
}

// CloseBuffer closes an open file (x on a tab).
func (f *FileService) CloseBuffer(nr int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.closeBuffer(nr)
}

// CloseOtherBuffers closes all open files but one (menu of a tab). Vim asks
// about unsaved changes as usual.
func (f *FileService) CloseOtherBuffers(nr int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.closeOthers(nr)
}

// restoreFolder sets the folder from last time. Vim changes there itself when
// it starts.
func (f *FileService) restoreFolder(path string) {
	f.mu.Lock()
	f.root = path
	f.mu.Unlock()
	f.remember(path)
}

// openedFolder reports whether a folder was chosen in this window
// (session.go needs to know).
func (f *FileService) openedFolder() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.opened
}

// folder returns the opened folder, "" if none.
func (f *FileService) folder() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.root
}

// setActive is called when Vim reports another file.
func (f *FileService) setActive(path string) {
	f.mu.Lock()
	f.active = path
	f.mu.Unlock()
	f.report()
}

// report tells the user interface which file in the tree is the active one.
func (f *FileService) report() {
	f.mu.Lock()
	rel := relative(f.root, f.active)
	f.mu.Unlock()
	f.showFile(rel)
}
