package main

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// newTestWeb makes a service with a home folder of its own and settings.json in it.
func newTestWeb(t *testing.T) (*WebService, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	settings := filepath.Join(home, "config", "settings.json")
	s := newWebService(settings, fstest.MapFS{"markdown-it.min.js": {Data: []byte("x")}})
	t.Cleanup(s.close)
	return s, home
}

// The web folder is htdocs in the home folder, until one is chosen. Only htdocs
// is created by the program.
func TestWebFolder(t *testing.T) {
	s, home := newTestWeb(t)
	htdocs := filepath.Join(home, "htdocs")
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

	// A chosen folder is remembered, also by a new service.
	other := filepath.Join(home, "site")
	os.MkdirAll(other, 0o755)
	s.chooseDir = func(string) (string, error) { return other, nil }
	if state, err = s.ChooseFolder(); err != nil || state.Folder != other {
		t.Fatalf("choose: %+v, %v", state, err)
	}
	again := newWebService(s.settings, nil)
	if got := again.State().Folder; got != other {
		t.Errorf("remembered folder: %q", got)
	}

	// Cancelling changes nothing.
	s.chooseDir = func(string) (string, error) { return "", nil }
	if state, err = s.ChooseFolder(); err != nil || state.Folder != other {
		t.Errorf("cancel: %+v, %v", state, err)
	}

	// A chosen folder that is gone is not created.
	os.RemoveAll(other)
	if _, err := s.Toggle(); err == nil {
		t.Error("started with a folder that is gone")
	}
	if isDir(other) {
		t.Error("the chosen folder was created")
	}
}

// Without a chosen folder the web server shows the opened folder, and htdocs
// when none is open. A chosen folder wins, until UseOpenFolder forgets it.
func TestWebFolderOpenFolder(t *testing.T) {
	s, home := newTestWeb(t)
	htdocs := filepath.Join(home, "htdocs")
	project := filepath.Join(home, "project")
	os.MkdirAll(project, 0o755)
	current := ""
	s.openFolder = func() string { return current }
	check := func(what, folder string, fixed bool) {
		t.Helper()
		if got := s.State(); got.Folder != folder || got.Fixed != fixed {
			t.Errorf("%s: %+v, want folder %q, fixed %v", what, got, folder, fixed)
		}
	}
	check("no folder open", htdocs, false)

	// A running server follows the opened folder; htdocs is not created.
	current = project
	check("folder open", project, false)
	if state, err := s.Toggle(); err != nil || !state.Running || state.Folder != project {
		t.Fatalf("start: %+v, %v", state, err)
	}
	if isDir(htdocs) {
		t.Error("htdocs was created although a folder is open")
	}
	other := filepath.Join(home, "other")
	os.MkdirAll(other, 0o755)
	current = other
	check("other folder open", other, false)
	s.Toggle()

	// A chosen folder wins, also in a new service.
	site := filepath.Join(home, "site")
	os.MkdirAll(site, 0o755)
	s.chooseDir = func(string) (string, error) { return site, nil }
	if _, err := s.ChooseFolder(); err != nil {
		t.Fatal(err)
	}
	check("chosen", site, true)
	again := newWebService(s.settings, nil)
	again.openFolder = s.openFolder
	if got := again.State(); got.Folder != site || !got.Fixed {
		t.Errorf("remembered: %+v", got)
	}

	// Forgetting it brings back the opened folder, also in a new service.
	if state, err := s.UseOpenFolder(); err != nil || state.Folder != other || state.Fixed {
		t.Errorf("use opened folder: %+v, %v", state, err)
	}
	again = newWebService(s.settings, nil)
	again.openFolder = s.openFolder
	if got := again.State(); got.Folder != other || got.Fixed {
		t.Errorf("after forgetting: %+v", got)
	}

	// An opened folder that is gone is an error and is not created.
	os.RemoveAll(other)
	if _, err := s.Toggle(); err == nil {
		t.Error("started with an opened folder that is gone")
	}
	if isDir(other) {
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
