// language.go: language of the texts from the Go part.
//
// The user interface decides which language applies (at the first start the
// language of the system). Its own texts are in frontend/i18n.js.

package main

import "sync/atomic"

// texts holds all texts of the Go part, per language and key. A new language
// comes here and into frontend/i18n.js.
var texts = map[string]map[string]string{
	"de": {
		"openFolder":     "Ordner öffnen",
		"openFile":       "Datei öffnen",
		"untitled":       "[Kein Name]",
		"colorsNotSaved": "Farbschema nicht gemerkt",
		"folderNotTaken": "Vim hat den Ordner nicht übernommen",
		"folderGone":     "Der Ordner wurde nicht gefunden",
		"notRegular":     "keine normale Datei",
		"imageTooBig":    "Das Bild ist grösser als 20 MB.",
		"resourceTooBig": "Datei zu gross",
		"vimNotFound":    "Vim nicht gefunden, bitte VIMFRAME_VIM setzen",
		"helpFailed":     "Vim-Hilfe nicht verfügbar",
		"noRuntime":      "Vim hat den Ort seiner Hilfe nicht gemeldet",
		"browserFailed":  "Browser konnte nicht gestartet werden, Adresse:",
		"noSettingsDir":  "kein Ordner für Einstellungen",
		"vimRunning":     "Vim läuft bereits",
		"pty":            "Pseudo-Terminal",
		"terminalSize":   "Terminalgrösse",
		"vimStart":       "Vim-Start",
		"noConnection":   "keine Verbindung zu Vim",
		"vimFailed":      "Vim wurde mit Fehler beendet",
		"connected":      "VimFrame verbunden",
		"noFolder":       "kein Ordner geöffnet",
		"outsideFolder":  "Pfad liegt ausserhalb des Ordners",
		"changeRoot":     "Der geöffnete Ordner selbst kann hier nicht umbenannt oder gelöscht werden",
		"fileOpen":       "In Vim geöffnet: bitte zuerst schliessen",
		"noTrash":        "Hier gibt es keinen Papierkorb, den VimFrame benutzen kann",
		"macAbout":       "Über VimFrame",
		"macHide":        "VimFrame ausblenden",
		"macQuit":        "VimFrame beenden",
		"notMoved":       "Nicht in den Papierkorb verschoben",
		"nameEmpty":      "Bitte einen Namen eingeben",
		"nameInvalid":    "Der Name darf kein / oder \\ enthalten, nicht . oder .. sein und nicht mit einem Punkt enden",
		"nameExists":     "Es gibt schon eine Datei oder einen Ordner mit diesem Namen",
		"webOutside":     "Die Datei liegt nicht im Webserver-Ordner",
		"webSiteName":    "Der Ordnername passt nicht in eine Adresse (erlaubt: Buchstaben, Ziffern, . _ -)",
		"vimPathMissing": "Die Datei gibt es nicht",
		"vimPathFails":   "Das Programm lässt sich nicht starten",
		"vimPathNotVim":  "Das ist kein Vim (\"--version\" meldet etwas anderes)",
		"vimPathNotNvim": "Das ist kein Neovim (\"--version\" meldet etwas anderes)",
		"vimPathIsNvim":  "Das ist Neovim, kein Vim. Wähle oben Neovim als Editor.",
		"editorUnknown":  "Unbekannter Editor",
		"nvimNotFound":   "Neovim nicht gefunden, bitte VIMFRAME_VIM setzen",
	},
	"en": {
		"openFolder":     "Open Folder",
		"openFile":       "Open File",
		"untitled":       "[No Name]",
		"colorsNotSaved": "color scheme not remembered",
		"folderNotTaken": "Vim did not change to the folder",
		"folderGone":     "The folder was not found",
		"notRegular":     "not a regular file",
		"imageTooBig":    "The image is larger than 20 MB.",
		"resourceTooBig": "file too big",
		"vimNotFound":    "Vim not found, please set VIMFRAME_VIM",
		"helpFailed":     "Vim help not available",
		"noRuntime":      "Vim has not reported where its help is",
		"browserFailed":  "Could not start the browser, address:",
		"noSettingsDir":  "no folder for settings",
		"vimRunning":     "Vim is already running",
		"pty":            "pseudo terminal",
		"terminalSize":   "terminal size",
		"vimStart":       "starting Vim",
		"noConnection":   "no connection to Vim",
		"vimFailed":      "Vim exited with an error",
		"connected":      "VimFrame connected",
		"noFolder":       "no folder open",
		"outsideFolder":  "path is outside the folder",
		"changeRoot":     "The open folder itself cannot be renamed or deleted here",
		"fileOpen":       "Open in Vim: please close it first",
		"noTrash":        "There is no trash that VimFrame can use here",
		"macAbout":       "About VimFrame",
		"macHide":        "Hide VimFrame",
		"macQuit":        "Quit VimFrame",
		"notMoved":       "Not moved to the trash",
		"nameEmpty":      "Please enter a name",
		"nameInvalid":    "The name must not contain / or \\, be . or .., or end with a dot",
		"nameExists":     "A file or folder with this name already exists",
		"webOutside":     "The file is not in the web server folder",
		"webSiteName":    "The folder name does not fit in an address (allowed: letters, digits, . _ -)",
		"vimPathMissing": "The file does not exist",
		"vimPathFails":   "The program cannot be started",
		"vimPathNotVim":  "This is not Vim (\"--version\" says something else)",
		"vimPathNotNvim": "This is not Neovim (\"--version\" says something else)",
		"vimPathIsNvim":  "This is Neovim, not Vim. Choose Neovim as the editor above.",
		"editorUnknown":  "Unknown editor",
		"nvimNotFound":   "Neovim not found, please set VIMFRAME_VIM",
	},
}

// currentLang is the language in use. atomic.Value can be read and written by
// several goroutines without a lock.
var currentLang atomic.Value // "de" or "en", empty: "en"

// currentLanguage returns "de" or "en".
func currentLanguage() string {
	if lang, ok := currentLang.Load().(string); ok {
		return lang
	}
	return "en"
}

// tr returns the text in the current language.
func tr(key string) string { return texts[currentLanguage()][key] }

// SavedLanguage returns the language chosen in the menu, "" if none is chosen.
func (s *TerminalService) SavedLanguage() string {
	return loadSettings(s.settings).Language
}

// Language returns the language in use.
func (s *TerminalService) Language() string { return currentLanguage() }

// UseLanguage switches without saving anything (at the start).
func (s *TerminalService) UseLanguage(lang string) {
	if texts[lang] == nil {
		lang = "en"
	}
	currentLang.Store(lang)
	if s.onLanguage != nil {
		s.onLanguage(lang)
	}
}

// ChooseLanguage switches and saves the choice from the menu.
func (s *TerminalService) ChooseLanguage(lang string) error {
	s.UseLanguage(lang)
	return updateSettings(s.settings, func(saved *settings) {
		saved.Language = currentLanguage()
	})
}
