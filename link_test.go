package main

import (
	"path/filepath"
	"testing"
)

// Only web addresses go to the browser. Everything else is refused before a
// program is started.
func TestOpenExternalRefuses(t *testing.T) {
	var f FileService
	for _, address := range []string{
		"", "file:///etc/passwd", "javascript:alert(1)", "mailto:a@b.c",
		"ftp://example.org/x", "//example.org", "example.org", "https://", "http:///x",
		"C:\\Windows\\notepad.exe", "https://exa\nmple.org",
	} {
		if err := f.OpenExternal(address); err == nil {
			t.Errorf("%q: accepted", address)
		}
	}
}

// A link finds files beside the file shown or in the opened folder, never
// outside of both.
func TestLinkPath(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "work", "project")
	doc := filepath.Join(root, "manual", "de.md")
	good := map[string]string{
		"other.md":         filepath.Join(root, "manual", "other.md"),
		"sub/a.md#part":    filepath.Join(root, "manual", "sub", "a.md"),
		"../README.md":     filepath.Join(root, "README.md"),
		"/docs/x.html?y=1": filepath.Join(root, "docs", "x.html"),
		"my%20file.md":     filepath.Join(root, "manual", "my file.md"),
		"./b.md":           filepath.Join(root, "manual", "b.md"),
	}
	for ref, want := range good {
		got, err := linkPath(root, doc, ref)
		if err != nil || got != want {
			t.Errorf("%q: %q, %v (want %q)", ref, got, err, want)
		}
	}
	for _, ref := range []string{
		"", "#top", "https://example.org/a.md", "file:///etc/passwd", "//host/a.md",
		"../../secret.txt", "../../../etc/passwd", "C:/Windows/win.ini", "mailto:a@b.c",
	} {
		if got, err := linkPath(root, doc, ref); err == nil {
			t.Errorf("%q: accepted as %q", ref, got)
		}
	}
	// Without an opened folder the folder of the file counts.
	if _, err := linkPath("", doc, "../README.md"); err == nil {
		t.Error("beside the file only: ../ accepted")
	}
	if got, err := linkPath("", doc, "/x.md"); err != nil || got != filepath.Join(root, "manual", "x.md") {
		t.Errorf("/x.md without folder: %q, %v", got, err)
	}
	// A file that is not named has no place for a relative link.
	if _, err := linkPath(root, "", "a.md"); err == nil {
		t.Error("no file: accepted")
	}
}
