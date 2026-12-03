package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// newTestWeb makes a service with a home folder of its own.
func newTestWeb(t *testing.T) (*WebService, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s := newWebService(fstest.MapFS{"markdown-it.min.js": {Data: []byte("x")}})
	t.Cleanup(s.close)
	return s, home
}

// The web folder is the opened folder, and htdocs in the home folder when none
// is open. Only htdocs is created by the program.
func TestWebFolder(t *testing.T) {
	s, home := newTestWeb(t)
	htdocs := filepath.Join(home, "htdocs")
	project := filepath.Join(home, "project")
	other := filepath.Join(home, "other")
	os.MkdirAll(project, 0o755)
	os.MkdirAll(other, 0o755)
	current := ""
	s.openFolder = func() string { return current }

	// No folder open: htdocs, created at the start.
	if got := s.State(); got.Folder != htdocs || got.Running {
		t.Fatalf("state at the start: %+v", got)
	}
	state, err := s.Toggle()
	if err != nil || !state.Running || state.Address == "" {
		t.Fatalf("start: %+v, %v", state, err)
	}
	if !isDir(htdocs) {
		t.Error("htdocs was not created")
	}
	if state, err = s.Toggle(); err != nil || state.Running {
		t.Errorf("stop: %+v, %v", state, err)
	}
	os.RemoveAll(htdocs)

	// A folder is open: the server shows it, and a running server follows a
	// change at once. htdocs is not created.
	current = project
	if state, err = s.Toggle(); err != nil || !state.Running || state.Folder != project {
		t.Fatalf("start with an open folder: %+v, %v", state, err)
	}
	current = other
	if got := s.State().Folder; got != other {
		t.Errorf("after opening another folder: %q", got)
	}
	current = ""
	if got := s.State().Folder; got != htdocs {
		t.Errorf("after closing the folder: %q", got)
	}
	s.Toggle()
	if isDir(htdocs) {
		t.Error("htdocs was created although a folder was open")
	}

	// A folder that is not there any more is not created.
	current = filepath.Join(home, "gone")
	if _, err := s.Toggle(); err == nil {
		t.Error("started with an opened folder that is gone")
	}
	if isDir(current) {
		t.Error("the opened folder was created")
	}
}

func TestWebOpenInBrowserRefuses(t *testing.T) {
	s, home := newTestWeb(t)
	htdocs := filepath.Join(home, "htdocs")
	os.MkdirAll(filepath.Join(htdocs, "my site"), 0o755)
	for name, file := range map[string]string{
		"no name":  "",
		"relative": "a.html",
		"outside":  filepath.Join(home, "elsewhere.html"),
		"bad name": filepath.Join(htdocs, "my site", "x.html"),
	} {
		if err := s.OpenInBrowser(file); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// ShowAsHtml starts the server (the web folder is not needed), makes a folder of
// its own for Vim, and removes it at the end. A page outside that folder is not
// opened.
func TestShowAsHtml(t *testing.T) {
	s, home := newTestWeb(t)
	if err := s.ShowAsHtml(); err == nil {
		t.Error("no connection to Vim: no error")
	}
	var dir string
	s.askHtml = func(d string) error { dir = d; return nil }
	var shown []error
	s.showError = func(err error) { shown = append(shown, err) }
	if err := s.ShowAsHtml(); err != nil {
		t.Fatal(err)
	}
	if !isDir(dir) || s.server.Port() == 0 {
		t.Fatalf("export folder %q, port %d", dir, s.server.Port())
	}
	if isDir(filepath.Join(home, "htdocs")) {
		t.Error("the web folder was created for a page that does not need it")
	}
	// A page outside the folder is refused and shown as an error.
	s.htmlReady(filepath.Join(home, "x.html"))
	s.htmlReady(filepath.Join(dir, "x.txt"))
	if len(shown) != 2 {
		t.Errorf("errors shown: %v", shown)
	}
	s.close()
	if isDir(dir) {
		t.Error("export folder was not removed")
	}
}

// Earlier versions saved a fixed web folder. The key is ignored, and the next
// change of the settings removes it.
func TestOldWebFolderIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	old := `{"language": "de", "webFolder": "/gone/folder"}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path).Language; got != "de" {
		t.Errorf("language: %q", got)
	}
	if err := updateSettings(path, func(c *settings) { c.Background = "dark" }); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "webFolder") || !strings.Contains(string(data), `"de"`) {
		t.Errorf("settings after the change: %s", data)
	}
}
