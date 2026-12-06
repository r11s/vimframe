// fileedit.go: rename and delete in the file tree (right-click menu).
//
// Only what Vim has not open is touched: Vim keeps the open files, so it would
// not know about a file that was moved or deleted under it. The user interface
// greys the entries, and the checks here do not rely on that.
//
// The trash differs per system: trash_windows.go, trash_darwin.go and
// trash_other.go each have trashAvailable() and moveToTrash(path).

package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Rename gives a file or folder of the opened folder a new name (a name, not
// a path). The entry stays in the same folder.
func (f *FileService) Rename(rel, name string) error {
	path, err := f.entry(rel)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return err
	}
	target := filepath.Join(filepath.Dir(path), name)
	if target == path {
		return nil
	}
	if _, err := os.Lstat(target); err == nil {
		// Only a change of upper and lower case is the same entry (Windows and
		// macOS). Two names of one file (links) are not.
		if !sameEntry(path, target) || !strings.EqualFold(filepath.Base(path), name) {
			return errors.New(tr("nameExists"))
		}
	}
	return os.Rename(path, target)
}

// DeleteMode says how Delete works here: "trash" moves to the trash of the
// system, "forever" means that there is none to use (no tool, or a Snap or
// Flatpak), so the user interface says so and asks.
func (f *FileService) DeleteMode() string {
	if trashAvailable() {
		return "trash"
	}
	return "forever"
}

// Delete removes a file or folder of the opened folder. It goes to the trash of
// the system, unless forever is set: then it is deleted for good. A trash that
// fails gives an error and leaves the entry alone, the user interface then
// asks whether to delete it for good. Never silently.
func (f *FileService) Delete(rel string, forever bool) error {
	path, err := f.entry(rel)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if forever {
		// A link is removed, not what it points to (Lstat, RemoveAll).
		if info.IsDir() {
			return os.RemoveAll(path)
		}
		return os.Remove(path)
	}
	if !trashAvailable() {
		return errors.New(tr("noTrash"))
	}
	if err := moveToTrash(path); err != nil {
		return err
	}
	// The system may have asked and the user said no.
	if _, err := os.Lstat(path); err == nil {
		return errors.New(tr("notMoved"))
	}
	return nil
}

// entry returns the full path of an entry of the tree that may be changed: not
// the opened folder itself, and nothing that Vim has open.
func (f *FileService) entry(rel string) (string, error) {
	if rel == "" {
		return "", errors.New(tr("changeRoot"))
	}
	path, err := resolve(f.folder(), rel)
	if err != nil {
		return "", err
	}
	if f.isOpen(path) {
		return "", errors.New(tr("fileOpen"))
	}
	return path, nil
}

// setBuffers remembers which files Vim has open.
func (f *FileService) setBuffers(list Buffers) {
	names := make([]string, 0, len(list.List))
	for _, buffer := range list.List {
		if buffer.Name != "" {
			names = append(names, buffer.Name)
		}
	}
	f.mu.Lock()
	f.openNames = names
	f.mu.Unlock()
}

// isOpen reports whether Vim has this file open, or a file in this folder.
func (f *FileService) isOpen(path string) bool {
	f.mu.Lock()
	names := f.openNames
	f.mu.Unlock()
	for _, name := range names {
		if samePath(name, path) || insidePath(path, name) || sameEntry(name, path) {
			return true
		}
	}
	return false
}

// fold makes names comparable: Windows and macOS ignore upper and lower case.
func fold(path string) string {
	path = filepath.Clean(path)
	if runtime.GOOS == "linux" {
		return path
	}
	return strings.ToLower(path)
}

func samePath(a, b string) bool { return fold(a) == fold(b) }

// insidePath reports whether file is somewhere below dir.
func insidePath(dir, file string) bool {
	return strings.HasPrefix(fold(file), fold(dir)+string(filepath.Separator))
}

// sameEntry reports whether both paths are one existing file or folder.
func sameEntry(a, b string) bool {
	first, err1 := os.Stat(a)
	second, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(first, second)
}
