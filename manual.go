// manual.go: the manual of VimFrame inside the program. The Markdown files are
// the same as the ones for the website (manual/vimframe/). The web server shows
// them as a page (web/server.go), menu Help > Manual opens that page.

package main

import (
	"embed"
	"log"
)

//go:embed manual/vimframe/de.md manual/vimframe/en.md
var manualFiles embed.FS

// manualTexts returns the manual, the Markdown text for each language.
func manualTexts() map[string]string {
	texts := map[string]string{}
	for lang, file := range map[string]string{
		"de": "manual/vimframe/de.md",
		"en": "manual/vimframe/en.md",
	} {
		data, err := manualFiles.ReadFile(file)
		if err != nil {
			log.Print(err) // cannot happen: the files are part of the program
			continue
		}
		texts[lang] = string(data)
	}
	return texts
}

// manualLanguage is the language of the manual for a language of the window:
// German for "de", English for everything else.
func manualLanguage(lang string) string {
	if lang == "de" {
		return "de"
	}
	return "en"
}
