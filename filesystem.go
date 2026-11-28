// Zugriff auf die Dateien im geöffneten Ordner.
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

// Entry ist ein Eintrag im Dateibaum.
type Entry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
}

var swapFile = regexp.MustCompile(`^\..*\.s[a-w][a-z]$`)

// hidden blendet aus, was beim Arbeiten nur stört: Git-Verwaltung sowie
// Swap-, Sicherungs- und Undo-Dateien von Vim.
func hidden(name string) bool {
	return name == ".git" || swapFile.MatchString(name) || strings.HasSuffix(name, "~")
}

// resolve macht aus einem Pfad relativ zum Ordner (mit "/") einen vollen
// Pfad. Pfade, die aus dem Ordner herausführen, werden abgelehnt.
func resolve(root, rel string) (string, error) {
	if root == "" {
		return "", errors.New("kein Ordner geöffnet")
	}
	if rel == "" {
		return root, nil
	}
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return "", errors.New("Pfad liegt ausserhalb des Ordners")
	}
	return filepath.Join(root, local), nil
}

// relative liefert path relativ zu root mit "/", oder "" wenn path nicht
// innerhalb von root liegt.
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

// listDir liefert die Einträge eines Ordners: zuerst Ordner, dann Dateien.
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
		// Verknüpfungen: nachsehen, worauf sie zeigen.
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
