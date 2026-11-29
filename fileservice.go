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
	// Vim hat alle Dateien geschlossen und ist im neuen Ordner.
	showFolder func(FolderChange)

	// Dialoge für Dateien, "" bei Abbruch.
	chooseFile func(dir string) (string, error)
	chooseSave func(dir, name string) (string, error)
	showError  func(error) // Fehler ohne wartenden Aufruf aus JavaScript

	saving sync.Mutex // nur ein Dialog "Speichern unter" zugleich

	mu     sync.Mutex
	root   string // geöffneter Ordner
	opened bool   // in diesem Fenster wurde ein Ordner gewählt
	active string // voller Pfad der aktiven Datei in Vim
	// Ordner, die Vim noch nicht bestätigt hat.
	asked map[string]bool
}

// Folder beschreibt den geöffneten Ordner.
type Folder struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Warning string `json:"warning"`
}

// FolderChange meldet den Wechsel zu einem anderen Ordner.
type FolderChange struct {
	Folder Folder `json:"folder"`
	// Texte für die Vorschau bis zu dieser Nummer sind aus dem alten Ordner.
	PreviewSeq int `json:"previewSeq"`
}

// ChooseFolder zeigt den Ordner-Dialog. Das Ergebnis ist null bei Abbruch
// und beim Wechsel von einem Ordner zu einem anderen: dann schliesst Vim
// zuerst alle Dateien, und erst danach gilt der neue (folderSwitched).
func (f *FileService) ChooseFolder() (*Folder, error) {
	path, err := f.chooseDir()
	if err != nil || path == "" {
		return nil, err
	}
	link, linkErr := f.term.connection()
	if old := f.folder(); linkErr == nil && old != "" && !sameDir(old, path) {
		f.mu.Lock()
		if f.asked == nil {
			f.asked = map[string]bool{}
		}
		f.asked[path] = true
		f.mu.Unlock()
		if linkErr = link.switchFolder(path); linkErr == nil {
			return nil, nil
		}
	}
	f.mu.Lock()
	f.root, f.opened = path, true
	f.mu.Unlock()

	folder := &Folder{Name: filepath.Base(path), Path: path}
	// Vim arbeitet danach im selben Ordner.
	if linkErr == nil {
		linkErr = link.changeDir(path)
	}
	if linkErr != nil {
		folder.Warning = tr("folderNotTaken") + ": " + linkErr.Error()
	}
	f.report()
	return folder, nil
}

// folderSwitched: Vim ist im neuen Ordner. Nur was vimframe verlangt hat.
func (f *FileService) folderSwitched(path string, previews int) {
	f.mu.Lock()
	if !f.asked[path] {
		f.mu.Unlock()
		return
	}
	f.asked = nil
	f.root, f.opened = path, true
	f.mu.Unlock()

	f.showFolder(FolderChange{
		Folder:     Folder{Name: filepath.Base(path), Path: path},
		PreviewSeq: previews,
	})
	f.report()
}

// sameDir: Beide Pfade meinen denselben Ordner.
func sameDir(a, b string) bool {
	first, err1 := os.Stat(a)
	second, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(first, second)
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
		return errors.New(tr("notRegular"))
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

// restoreFolder setzt den Ordner vom letzten Mal. Vim wechselt beim Start
// selbst dorthin.
func (f *FileService) restoreFolder(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.root = path
}

func (f *FileService) openedFolder() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.opened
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
