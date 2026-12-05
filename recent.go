// recent.go: the folders opened last, for the menu File → Open Recent. They are
// kept in recent.json next to the settings, the newest first.
//
// A folder is noted as soon as it is opened, not only when VimFrame ends. So the
// list does not depend on how a window was closed.

package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// At most this many folders are offered. One more is kept, because the open
// folder is not offered.
const maxRecent = 10

// recentMu protects recent.json while it is read, changed and written.
var recentMu sync.Mutex

// recentPath is next to the settings file, "" without that.
func recentPath(settings string) string {
	if settings == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(settings), "recent.json")
}

// loadRecent reads the list. If the file is missing or unreadable, it is empty.
func loadRecent(path string) []string {
	var list []string
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &list) != nil {
		return nil
	}
	return list
}

// saveRecent writes recent.json and creates its folder if needed.
func saveRecent(path string, list []string) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// withRecent puts folder in front of the list. It appears only once.
func withRecent(list []string, folder string) []string {
	list = slices.DeleteFunc(list, func(old string) bool {
		return old == folder || sameDir(old, folder)
	})
	list = slices.Insert(list, 0, folder)
	return list[:min(len(list), maxRecent+1)]
}

// remember notes a folder that has been opened. Failing is not worth a message
// to the user.
func (f *FileService) remember(folder string) {
	if f.recent == "" || folder == "" { // "": the folder was closed
		return
	}
	recentMu.Lock()
	defer recentMu.Unlock()
	if err := saveRecent(f.recent, withRecent(loadRecent(f.recent), folder)); err != nil {
		log.Print(err)
	}
}

// Recent returns the folders for the menu: without the open one, and without
// those that cannot be found. These stay in the file, a drive may come back.
func (f *FileService) Recent() []string {
	current := f.folder()
	recentMu.Lock()
	defer recentMu.Unlock()
	list := []string{} // a list for JavaScript, not null
	for _, folder := range loadRecent(f.recent) {
		if folder != current && !sameDir(folder, current) && isDir(folder) {
			list = append(list, folder)
		}
	}
	return list[:min(len(list), maxRecent)]
}

// OpenRecent opens a folder of the list. The result is like that of
// ChooseFolder.
func (f *FileService) OpenRecent(path string) (*Folder, error) {
	recentMu.Lock()
	known := slices.Contains(loadRecent(f.recent), path)
	recentMu.Unlock()
	if !known || !isDir(path) {
		return nil, errors.New(tr("folderGone") + ": " + path)
	}
	return f.openFolder(path)
}

// ClearRecent empties the list. The open folder stays in it, so it is offered
// again after changing to another one.
func (f *FileService) ClearRecent() error {
	if f.recent == "" {
		return nil
	}
	list := []string{}
	if current := f.folder(); current != "" {
		list = append(list, current)
	}
	recentMu.Lock()
	defer recentMu.Unlock()
	return saveRecent(f.recent, list)
}
