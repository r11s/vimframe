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
