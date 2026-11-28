// vimframe, erster Test: ein Fenster, darin vim.exe.
package main

import (
	"embed"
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

	app := application.New(application.Options{
		Name: "vimframe",
		Services: []application.Service{
			application.NewService(term),
			application.NewService(files),
		},
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		OnShutdown: term.shutdown,
	})
	term.app = app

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
	term.onBuffers = func(list Buffers) { app.Event.Emit("vim:buffers", list) }
	term.onStatus = func(status Status) { app.Event.Emit("vim:status", status) }

	files.showFile = func(rel string) { app.Event.Emit("vim:file", rel) }
	files.chooseDir = func() (string, error) {
		path, err := app.Dialog.OpenFile().
			CanChooseDirectories(true).
			CanChooseFiles(false).
			AttachToWindow(win).
			SetTitle("Ordner öffnen").
			PromptForSingleSelection()
		// Wails meldet den Abbruch unter Windows als Fehler.
		if err != nil && strings.Contains(err.Error(), "cancelled by user") {
			return "", nil
		}
		return path, err
	}

	// Fenster schliessen: zuerst Vim fragen, damit nichts verloren geht.
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !term.requestClose() {
			e.Cancel()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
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
