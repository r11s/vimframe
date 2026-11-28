// Verbindung zwischen Dateibaum, Tabs, Dateisystem und Vim.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// FileService: Öffentliche Methoden sind aus JavaScript aufrufbar.
type FileService struct {
	term      *TerminalService
	chooseDir func() (string, error) // "" bei Abbruch
	showFile  func(rel string)       // aktive Datei im Baum markieren

	// Dialoge für Dateien, "" bei Abbruch.
	chooseFile func(dir string) (string, error)
	chooseSave func(dir, name string) (string, error)
	showError  func(error) // Fehler ohne wartenden Aufruf aus JavaScript

	saving sync.Mutex // nur ein Dialog "Speichern unter" zugleich

	mu     sync.Mutex
	root   string // geöffneter Ordner
	active string // voller Pfad der aktiven Datei in Vim
}

// Folder beschreibt den geöffneten Ordner.
type Folder struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Warning string `json:"warning"`
}

// ChooseFolder zeigt den Ordner-Dialog. Bei Abbruch ist das Ergebnis null.
func (f *FileService) ChooseFolder() (*Folder, error) {
	path, err := f.chooseDir()
	if err != nil || path == "" {
		return nil, err
	}
	f.mu.Lock()
	f.root = path
	f.mu.Unlock()

	folder := &Folder{Name: filepath.Base(path), Path: path}
	// Vim arbeitet danach im selben Ordner.
	link, err := f.term.connection()
	if err == nil {
		err = link.changeDir(path)
	}
	if err != nil {
		folder.Warning = "Vim hat den Ordner nicht übernommen: " + err.Error()
	}
	f.report()
	return folder, nil
}

// List liefert die Einträge eines Unterordners ("" ist der Ordner selbst).
func (f *FileService) List(rel string) ([]Entry, error) {
	return listDir(f.folder(), rel)
}

// Open öffnet eine Datei aus dem Ordner in Vim.
func (f *FileService) Open(rel string) error {
	path, err := resolve(f.folder(), rel)
	if err != nil {
		return err
	}
	return f.openPath(path)
}

// OpenDialog lässt eine Datei wählen und öffnet sie in Vim.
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

func (f *FileService) openPath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// Keine Ordner, Geräte oder Pipes.
	if !info.Mode().IsRegular() {
		return errors.New("keine normale Datei")
	}
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.open(path)
}

// New legt in Vim eine neue, leere Datei an.
func (f *FileService) New() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.newFile()
}

// Save speichert die aktive Datei in Vim.
func (f *FileService) Save() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.save()
}

// SaveAs speichert unter neuem Namen. Vim meldet sich darauf mit der Bitte
// um den Dialog (siehe saveAs).
func (f *FileService) SaveAs() error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.saveAs()
}

// saveAs zeigt den Dialog und gibt Vim den gewählten Namen.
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

// ShowBuffer zeigt eine offene Datei (Klick auf einen Tab).
func (f *FileService) ShowBuffer(nr int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.show(nr)
}

// CloseBuffer schliesst eine offene Datei (x auf einem Tab).
func (f *FileService) CloseBuffer(nr int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.closeBuffer(nr)
}

func (f *FileService) folder() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.root
}

// setActive wird aufgerufen, wenn Vim eine andere Datei meldet.
func (f *FileService) setActive(path string) {
	f.mu.Lock()
	f.active = path
	f.mu.Unlock()
	f.report()
}

func (f *FileService) report() {
	f.mu.Lock()
	rel := relative(f.root, f.active)
	f.mu.Unlock()
	f.showFile(rel)
}
