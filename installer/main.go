// VimFrame installer: a small window that puts VimFrame in place for the
// current user. It is a program of its own with its own Go module, and it
// knows nothing about VimFrame's source: it looks for the built program
// (vimframe.exe, vimframe or vimframe.app) next to itself.
//
// The work is done in the package setup, which does not know Wails and has its
// own tests. This file and service.go only show it in a window.
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vimframe-installer/setup"
)

// assets is the folder frontend/ with the page of the window, built into the
// program.
//
//go:embed all:frontend
var assets embed.FS

// iconPNG is the icon of VimFrame. The installer puts it where the application
// menu of Linux looks for it.
//
//go:embed vimframe.png
var iconPNG []byte

func main() {
	service := &InstallerService{opt: setup.Options{Icon: iconPNG}}
	app := application.New(application.Options{
		Name:     "vimframe-installer",
		Icon:     appIcon, // Dock icon on macOS, see icon_darwin.go
		Services: []application.Service{application.NewService(service)},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		// Closing the window ends the program, also on macOS.
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	service.app = app
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:         "VimFrame",
		Width:         560,
		Height:        600,
		DisableResize: true,
		URL:           "/",
	})
	win.Center()
	service.win = win
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
