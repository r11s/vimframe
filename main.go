// vimframe, erster Test: ein Fenster, darin vim.exe.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	// Argumente (z. B. Dateinamen) gehen unverändert an Vim.
	term := &TerminalService{args: os.Args[1:]}

	app := application.New(application.Options{
		Name:       "vimframe",
		Services:   []application.Service{application.NewService(term)},
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		OnShutdown: term.shutdown,
	})
	term.app = app

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "vimframe",
		Width:  1000,
		Height: 650,
		URL:    "/",
	})
	title := &windowTitle{show: func(text string) { win.SetTitle(text) }}
	term.onStarted = title.setVim
	term.onFile = title.setFile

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
