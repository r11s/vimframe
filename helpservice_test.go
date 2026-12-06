package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestSetRuntime(t *testing.T) {
	s := newHelpService("")
	if _, err := s.helpInfo(); err == nil {
		t.Errorf("expected an error before Vim has reported")
	}
	s.setRuntime(RuntimeInfo{
		Dir: "/usr/share/vim/vim91",
		Tags: []string{
			"/home/u/.vim/pack/vimdoc-de/start/vimdoc-de/doc/tags-de",
			"/home/u/.vim/pack/other/start/de/doc/tags-de",
			"/home/u/.vim/pack/vimdoc-de/start/vimdoc-de/doc/tags-de", // twice
			"/usr/share/vim/vim91/doc/tags-fr",
			"/home/u/.vim/doc/tags",         // English tags: not a translation
			"/home/u/.vim/doc/tags-german",  // not a language code
			"/home/u/.vim/doc/tags-DE",      // not lower case
			"/home/u/.vim/doc/tags-de.bak",  // other file
			"/home/u/.vim/doc/something-de", // other file
		},
		Lang: "de,en",
	})
	info, err := s.helpInfo()
	if err != nil {
		t.Fatal(err)
	}
	// The paths come back in the notation of the system (backslashes on Windows).
	want := map[string][]string{
		"de": {filepath.FromSlash("/home/u/.vim/pack/vimdoc-de/start/vimdoc-de/doc"), filepath.FromSlash("/home/u/.vim/pack/other/start/de/doc")},
		"fr": {filepath.FromSlash("/usr/share/vim/vim91/doc")},
	}
	if info.Dir != filepath.FromSlash("/usr/share/vim/vim91/doc") || info.HelpLang != "de,en" || !reflect.DeepEqual(info.Translations, want) {
		t.Errorf("got %+v", info)
	}
}

func TestWebsiteAddress(t *testing.T) {
	for lang, want := range map[string]string{
		"de": "https://r11s.github.io/vimframe/de/",
		"en": "https://r11s.github.io/vimframe/en/",
		"":   "https://r11s.github.io/vimframe/en/",
		"fr": "https://r11s.github.io/vimframe/en/",
	} {
		if got := websiteAddress(lang); got != want {
			t.Errorf("websiteAddress(%q) = %q, want %q", lang, got, want)
		}
	}
}

func TestHelpLanguage(t *testing.T) {
	s := newHelpService(filepath.Join(t.TempDir(), "settings.json"))
	// Vim has not reported: automatic, nothing to choose.
	if got := s.HelpLanguage(); got.Choice != "auto" || len(got.Options) != 0 {
		t.Errorf("before the report: %+v", got)
	}
	s.setRuntime(RuntimeInfo{
		Dir:  "/usr/share/vim/vim91",
		Tags: []string{"/home/u/.vim/doc/tags-de"},
		Lang: "de",
	})
	got := s.HelpLanguage()
	if got.Choice != "auto" || len(got.Options) != 1 || got.Options[0].Code != "de" || got.Options[0].Name != "Deutsch" {
		t.Errorf("with a translation: %+v", got)
	}
	got, err := s.SetHelpLanguage("de")
	if err != nil || got.Choice != "de" {
		t.Errorf("SetHelpLanguage(de): %+v, %v", got, err)
	}
	if got := s.HelpLanguage(); got.Choice != "de" {
		t.Errorf("not remembered: %+v", got)
	}
	if got, err := s.SetHelpLanguage("german"); err == nil || got.Choice != "de" {
		t.Errorf("SetHelpLanguage(german): %+v, %v", got, err)
	}
}
