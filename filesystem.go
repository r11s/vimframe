// filesystem.go: reading the files in the opened folder.

package main

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Entry is an entry in the file tree.
type Entry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
}

// swapFile matches the names of Vim's swap files, such as .notes.txt.swp.
var swapFile = regexp.MustCompile(`^\..*\.s[a-w][a-z]$`)

// hidden hides what only gets in the way while working: Git's own folder and
// Vim's swap, backup and undo files.
func hidden(name string) bool {
	return name == ".git" || swapFile.MatchString(name) || strings.HasSuffix(name, "~")
}

// resolve turns a path relative to the folder (with "/") into a full path.
// Paths that lead out of the folder are rejected.
func resolve(root, rel string) (string, error) {
	if root == "" {
		return "", errors.New(tr("noFolder"))
	}
	if rel == "" {
		return root, nil
	}
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return "", errors.New(tr("outsideFolder"))
	}
	return filepath.Join(root, local), nil
}

// relative returns path relative to root with "/", or "" if path is not inside
// of root.
func relative(root, path string) string {
	if root == "" || path == "" {
		return ""
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return ""
	}
	return filepath.ToSlash(rel)
}

// listDir returns the entries of a folder: folders first, then files.
func listDir(root, rel string) ([]Entry, error) {
	dir, err := resolve(root, rel)
	if err != nil {
		return nil, err
	}
	found, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(found))
	for _, f := range found {
		if hidden(f.Name()) {
			continue
		}
		isDir := f.IsDir()
		// Links: look at what they point to.
		if f.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			if info, err := os.Stat(filepath.Join(dir, f.Name())); err == nil {
				isDir = info.IsDir()
			}
		}
		entries = append(entries, Entry{Name: f.Name(), Dir: isDir})
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return entries, nil
}
