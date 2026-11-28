// vimframe, erster Test: ein Fenster, darin vim.exe.
package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	// Argumente (z. B. Dateinamen) gehen unverändert an Vim.
	term := &TerminalService{args: os.Args[1:]}
	files := &FileService{term: term}
	preview := &PreviewService{term: term}

	app := application.New(application.Options{
		Name: "vimframe",
		Services: []application.Service{
			application.NewService(term),
			application.NewService(files),
			application.NewService(preview),
		},
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		OnShutdown: term.shutdown,
	})
	term.app = app
	// Ohne Ordner für Einstellungen läuft alles, nur wird nichts gemerkt.
	term.settings, _ = settingsFile()

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "vimframe",
		Width:     1200,
		Height:    650,
		MinWidth:  400,
		MinHeight: 200,
		URL:       "/",
		// Ohne Windows-Titelleiste: sie wird mit dem Menü selbst gezeichnet.
		Frameless: true,
		// Ziehen und Doppelklick auf der Leiste macht dann Windows selbst.
		Windows: application.WindowsWindow{NonClientRegionSupport: true},
	})
	// Der Titel geht an Windows (Taskleiste) und an die eigene Titelleiste.
	title := &windowTitle{show: func(text string) {
		win.SetTitle(text)
		app.Event.Emit("vim:title", text)
	}}
	term.onStarted = title.setVim
	term.onFile = func(path string) {
		title.setFile(path)
		files.setActive(path)
	}
	term.onBuffers = func(list Buffers) {
		preview.setBuffers(list)
		app.Event.Emit("vim:buffers", list)
	}
	term.onStatus = func(status Status) {
		preview.setStatus(status)
		app.Event.Emit("vim:status", status)
	}

	term.onColors = func(colors Colors) {
		if colors.Save {
			choice := settings{ColorScheme: colors.Choice, Background: colors.ChoiceBackground}
			if err := saveSettings(term.settings, choice); err != nil {
				files.showError(fmt.Errorf("Farbschema nicht gemerkt: %w", err))
			}
		}
		app.Event.Emit("vim:colors", colors)
	}
	term.onPreview = func(text Preview) { app.Event.Emit("vim:preview", text) }
	// Eigenes Fenster für die Vorschau, mit der Titelleiste von Windows.
	preview.newWindow = func(closed func()) func() {
		w := app.Window.NewWithOptions(application.WebviewWindowOptions{
			Title:     "Markdown-Vorschau - vimframe",
			Width:     700,
			Height:    700,
			MinWidth:  250,
			MinHeight: 150,
			URL:       "/preview.html",
		})
		w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) { closed() })
		return w.Close
	}
	preview.focusEditor = func() { win.Focus() }
	preview.onClosed = func() { app.Event.Emit("vim:previewclosed") }
	term.onSaveAs = files.saveAs
	term.onWritten = func() { app.Event.Emit("vim:written") }

	files.showFile = func(rel string) { app.Event.Emit("vim:file", rel) }
	files.showError = func(err error) { app.Event.Emit("vim:error", err.Error()) }
	files.chooseDir = func() (string, error) {
		return chosen(app.Dialog.OpenFile().
			CanChooseDirectories(true).
			CanChooseFiles(false).
			AttachToWindow(win).
			SetTitle("Ordner öffnen").
			PromptForSingleSelection())
	}
	files.chooseFile = func(dir string) (string, error) {
		dialog := app.Dialog.OpenFile().
			CanChooseDirectories(false).
			CanChooseFiles(true).
			AttachToWindow(win).
			SetTitle("Datei öffnen")
		if isDir(dir) {
			dialog.SetDirectory(dir)
		}
		return chosen(dialog.PromptForSingleSelection())
	}
	// Ohne eigenen Titel: Windows schreibt "Speichern unter".
	files.chooseSave = func(dir, name string) (string, error) {
		dialog := app.Dialog.SaveFile().AttachToWindow(win)
		if isDir(dir) {
			dialog.SetDirectory(dir)
		}
		if name != "" {
			dialog.SetFilename(name)
		}
		return chosen(dialog.PromptForSingleSelection())
	}

	// Fenster schliessen: zuerst Vim fragen, damit nichts verloren geht.
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !term.requestClose() {
			e.Cancel()
			return
		}
		// Sonst liefe vimframe mit dem Vorschaufenster allein weiter.
		preview.CloseWindow()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// chosen: Wails meldet den Abbruch eines Dialogs unter Windows als Fehler.
func chosen(path string, err error) (string, error) {
	if err != nil && strings.Contains(err.Error(), "cancelled by user") {
		return "", nil
	}
	return path, err
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// windowTitle setzt den Fenstertitel aus aktiver Datei und Vim-Pfad zusammen.
type windowTitle struct {
	show func(string)

	mu        sync.Mutex
	vim, file string
}

func (t *windowTitle) setVim(path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.vim = path
	t.update()
}

func (t *windowTitle) setFile(path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.file = "[Kein Name]"
	if path != "" {
		t.file = filepath.Base(path)
	}
	t.update()
}

func (t *windowTitle) update() {
	text := "vimframe - " + t.vim
	if t.file != "" {
		text = t.file + " - " + text
	}
	t.show(text)
}
