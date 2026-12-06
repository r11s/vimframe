// filemenu.go: what the right-click menu of the file tree needs from Go. The
// parts that differ between systems are in filemenu_windows.go,
// filemenu_darwin.go and filemenu_other.go.

package main

import (
	"os"
	"runtime"
)

// FullPath returns the full path of an entry of the tree ("" is the opened
// folder), for "Copy Path".
func (f *FileService) FullPath(rel string) (string, error) {
	return resolve(f.folder(), rel)
}

// Reveal shows an entry of the tree in the file manager of the system.
func (f *FileService) Reveal(rel string) error {
	path, err := resolve(f.folder(), rel)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	return revealInManager(path, info.IsDir())
}

// Platform returns "windows", "darwin" or "linux", so that the menu can name
// the file manager (Explorer, Finder, ...).
func (f *FileService) Platform() string {
	return runtime.GOOS
}
