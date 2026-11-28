// vimframe, erster Test: ein Fenster, darin vim.exe.
package main

import (
	"embed"
	"log"
	"os"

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
	term.onStarted = func(vim string) { win.SetTitle("vimframe - " + vim) }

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
