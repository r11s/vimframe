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

// The web folder is the opened folder, and without one nothing is shown. The
// first "Open in Browser" starts the server.
func TestWebFolder(t *testing.T) {
	s, home := newTestWeb(t)
	project := filepath.Join(home, "project")
	other := filepath.Join(home, "other")
	for _, dir := range []string{project, filepath.Join(project, "shop"), other} {
		os.MkdirAll(dir, 0o755)
	}
	current := ""
	s.openFolder = func() string { return current }
	var shown []string
	s.browser = func(address string) error { shown = append(shown, address); return nil }
	page := func(dir, name string) string {
		file := filepath.Join(dir, name)
		os.WriteFile(file, []byte("x"), 0o644)
		return file
	}

	// No folder open: an error, and the server is not started.
	if _, err := s.OpenInBrowser(page(home, "a.html")); err == nil || s.server.Port() != 0 {
		t.Fatalf("no folder open: %v, port %d", err, s.server.Port())
	}
	if isDir(filepath.Join(home, "htdocs")) {
		t.Error("htdocs was created")
	}

	// A folder is open: the server starts and shows the file.
	current = project
	opened, err := s.OpenInBrowser(page(project, "index.html"))
	if err != nil || !opened.Started || opened.Folder != project || opened.Root == "" {
		t.Fatalf("first call: %+v, %v", opened, err)
	}
	if len(shown) != 1 || shown[0] != opened.Root+"index.html" {
		t.Errorf("address shown: %v", shown)
	}
	// A second call does not start it again; a sub-folder is a site of its own.
	opened, err = s.OpenInBrowser(page(filepath.Join(project, "shop"), "cart.html"))
	if err != nil || opened.Started {
		t.Fatalf("second call: %+v, %v", opened, err)
	}
	if got := shown[len(shown)-1]; !strings.HasPrefix(got, "http://shop.localhost:") {
		t.Errorf("site address: %q", got)
	}

	// The running server follows another opened folder at once.
	current = other
	if _, err := s.OpenInBrowser(page(other, "b.html")); err != nil {
		t.Errorf("file in the new folder: %v", err)
	}
	if _, err := s.OpenInBrowser(filepath.Join(project, "index.html")); err == nil {
		t.Error("file of the old folder accepted")
	}

	// An opened folder that is not there any more is an error.
	os.RemoveAll(other)
	if _, err := s.OpenInBrowser(filepath.Join(other, "b.html")); err == nil {
		t.Error("accepted with a folder that is gone")
	}
	if isDir(other) {
		t.Error("the opened folder was created")
	}
}

// The manual is in the program: it opens without a web folder, in the language
// of the window.
func TestOpenManual(t *testing.T) {
	s, _ := newTestWeb(t)
	var shown []string
	s.browser = func(address string) error { shown = append(shown, address); return nil }
	for lang, want := range map[string]string{"de": "/__vimframe/manual/de", "en": "/__vimframe/manual/en", "fr": "/__vimframe/manual/en", "": "/__vimframe/manual/en"} {
		shown = nil
		if err := s.OpenManual(lang); err != nil {
			t.Fatalf("%q: %v", lang, err)
		}
		if len(shown) != 1 || !strings.HasPrefix(shown[0], "http://localhost:") || !strings.HasSuffix(shown[0], want) {
			t.Errorf("%q: address shown %v, want ...%s", lang, shown, want)
		}
	}
	texts := manualTexts()
	for _, lang := range []string{"de", "en"} {
		if !strings.HasPrefix(texts[lang], "# VimFrame") {
			t.Errorf("manual %s: %.30q", lang, texts[lang])
		}
	}
}

func TestWebOpenInBrowserRefuses(t *testing.T) {
	s, home := newTestWeb(t)
	project := filepath.Join(home, "project")
	os.MkdirAll(filepath.Join(project, "my site"), 0o755)
	s.openFolder = func() string { return project }
	s.browser = func(string) error { return nil }
	for name, file := range map[string]string{
		"no name":  "",
		"relative": "a.html",
		"outside":  filepath.Join(home, "elsewhere.html"),
		"bad name": filepath.Join(project, "my site", "x.html"),
	} {
		if _, err := s.OpenInBrowser(file); err == nil {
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
