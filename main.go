// VimFrame is Vim or Neovim in its own window with a file tree, tabs and a reading view
// for Markdown, for Windows, Linux and macOS.
//
// The program has three parts: the user interface (frontend/, HTML and
// JavaScript), this Go program and the installed Vim. ARCHITECTURE.md describes
// how they work together.
//
// main.go is the place where everything is connected.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// assets is the folder frontend/ with the user interface, built into the
// program. The go:embed line is an instruction to the compiler, even though it
// starts with "//".
//
//go:embed all:frontend
var assets embed.FS

// main puts the program together and runs it. The sections:
//
//  1. Create the services
//  2. Wails application and main window
//  3. Remember and restore the window position
//  4. What happens when Vim reports something
//  5. File dialogs
//  6. Closing, and the start of the event loop
//
// Most assignments of the form "x.onSomething = func…" do not run anything yet.
// They only define what happens later.
func main() {
	// --- 1. Create the services ---
	//
	// term runs Vim, files handles files, sessions the last state. Arguments (for example file names) are passed on to Vim unchanged.
	term := &TerminalService{args: os.Args[1:]}
	files := &FileService{term: term}
	// Without a settings folder everything works, nothing is remembered.
	term.settings, _ = settingsFile()
	files.recent = recentPath(term.settings)
	helpService := newHelpService(term.settings)
	vendor, err := fs.Sub(assets, "frontend/vendor")
	if err != nil {
		log.Fatal(err)
	}
	webService := newWebService(vendor)
	sessions := newSessionService(files, sessionPath(term.settings), len(term.args) > 0)
	term.restoreEnv = sessions.vimEnv
	term.onSession = sessions.setOpen
	term.onRuntime = helpService.setRuntime
	helpService.ask = term.askHelpInfo
	term.onExit = func() {
		if err := sessions.save(); err != nil {
			log.Print(err)
		}
	}

	// --- 2. Wails application and main window ---
	//
	// Services: the user interface can call their public methods.
	// Assets: the window loads its pages from here.
	app := application.New(application.Options{
		Name: "vimframe",
		Icon: appIcon, // Dock icon on macOS, see icon_darwin.go
		Services: []application.Service{
			application.NewService(term),
			application.NewService(files),
			application.NewService(helpService),
			application.NewService(webService),
			application.NewService(sessions),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: guardRuntime, // page.go
		},
		// Quitting from outside the window (Cmd+Q and the Quit item of the Dock on
		// macOS) goes through Vim too: it asks about unsaved changes itself.
		ShouldQuit: term.requestClose,
		OnShutdown: func() {
			term.shutdown()
			helpService.close()
			webService.close()
		},
	})
	term.app = app
	setAppMenu(app) // macOS menu bar, nothing on other systems

	options := application.WebviewWindowOptions{
		Title:     "VimFrame",
		Width:     standardWidth,
		Height:    standardHeight,
		MinWidth:  minWidth,
		MinHeight: minHeight,
		URL:       "/",
		// No Windows title bar: VimFrame draws its own, together with the menu.
		Frameless: true,
		// Windows then handles dragging and double click on that bar.
		Windows: application.WindowsWindow{NonClientRegionSupport: true},
	}
	// --- 3. Remember and restore the window position ---
	//
	// The window as it was when closed. It is maximised later, in showWindow.
	last := sessions.last.Window
	if usable(last) {
		options.InitialPosition = application.WindowXY
		options.X, options.Y = last.X, last.Y
		options.Width, options.Height = last.Width, last.Height
	}
	win := app.Window.NewWithOptions(options)

	// memory keeps track of where the window is (windowstate.go) and looks again
	// on every move and resize.
	memory := &windowMemory{win: win, minW: minWidth, minH: minHeight}
	if usable(last) {
		memory.load(*last)
	}
	for _, event := range []events.WindowEventType{events.Common.WindowDidMove,
		events.Common.WindowDidResize, events.Common.WindowMaximise,
		events.Common.WindowUnMaximise} {
		win.OnWindowEvent(event, func(*application.WindowEvent) { memory.note() })
	}
	// Is enough of it on one of the screens? Without information: yes.
	visible := func(state windowState) bool {
		var areas []application.Rect
		for _, screen := range app.Screen.GetAll() {
			areas = append(areas, screen.WorkArea)
		}
		return len(areas) == 0 || onScreen(state, areas)
	}
	sessions.window = memory.current
	// Called when the user interface asks for the last state (Restore in
	// session.go). If the window would be outside of all screens, it is centred.
	sessions.showWindow = func(saved *windowState) {
		if usable(saved) {
			if !visible(*saved) {
				win.SetSize(standardWidth, standardHeight)
				win.Center()
			} else {
				win.SetBounds(application.Rect{X: saved.X, Y: saved.Y, Width: saved.Width, Height: saved.Height})
			}
			if saved.Maximised {
				win.Maximise()
			}
		}
		memory.note()
	}
	// --- 4. What happens when Vim reports something ---
	//
	// Usually the message is passed on to the user interface as an event "vim:…"
	// (app.js listens), sometimes the Go part uses it first.
	//
	// The title goes to the window (task bar) and to the own title bar.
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
		files.setBuffers(list)
		app.Event.Emit("vim:buffers", list)
	}
	term.onStatus = func(status Status) { app.Event.Emit("vim:status", status) }

	// Color scheme: a new choice from the menu is saved.
	term.onColors = func(colors Colors) {
		if colors.Save {
			err := updateSettings(term.settings, func(saved *settings) {
				saved.ColorScheme, saved.Background = colors.Choice, colors.ChoiceBackground
			})
			if err != nil {
				files.showError(fmt.Errorf("%s: %w", tr("colorsNotSaved"), err))
			}
		}
		app.Event.Emit("vim:colors", colors)
	}
	term.onReading = func(text Reading) { app.Event.Emit("vim:reading", text) }
	term.onBusy = func(state Busy) { app.Event.Emit("vim:busy", state) }
	term.onPopup = func(menu Popup) { app.Event.Emit("vim:popup", menu) }
	// New language: change the title and tell the user interface.
	term.onLanguage = func(lang string) {
		title.refresh()
		setAppMenu(app)
		app.Event.Emit("vim:language", lang)
	}
	term.onSaveAs = files.saveAs
	term.onWritten = func() { app.Event.Emit("vim:written") }

	// --- 5. What files reports to the user interface, and the file dialogs ---
	//
	// Wails shows the dialogs of the operating system. An empty path means:
	// cancelled.
	files.showFile = func(rel string) { app.Event.Emit("vim:file", rel) }
	files.showError = func(err error) { app.Event.Emit("vim:error", err.Error()) }
	files.showFolder = func(folder Folder) { app.Event.Emit("vim:folder", folder) }
	term.onFolder = files.folderSwitched
	files.chooseDir = func() (string, error) {
		return chosen(app.Dialog.OpenFile().
			CanChooseDirectories(true).
			CanChooseFiles(false).
			AttachToWindow(win).
			SetTitle(tr("openFolder")).
			PromptForSingleSelection())
	}
	webService.openFolder = files.folder
	webService.askHtml = term.askHtml
	webService.showError = files.showError
	term.onHtml = webService.htmlReady
	files.chooseFile = func(dir string) (string, error) {
		dialog := app.Dialog.OpenFile().
			CanChooseDirectories(false).
			CanChooseFiles(true).
			AttachToWindow(win).
			SetTitle(tr("openFile"))
		if isDir(dir) {
			dialog.SetDirectory(dir)
		}
		return chosen(dialog.PromptForSingleSelection())
	}
	// No own title: Windows writes "Save As".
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

	// --- 6. Closing and start ---
	//
	// Closing the window: ask Vim first, so nothing gets lost. A "hook" runs before
	// the window closes and can stop it with Cancel.
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !term.requestClose() {
			e.Cancel()
		}
	})

	// From here the application is running. Run returns only when it quits.
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// chosen turns a cancelled dialog into an empty path: on Windows, Wails
// reports cancelling as an error.
func chosen(path string, err error) (string, error) {
	if err != nil && strings.Contains(err.Error(), "cancelled by user") {
		return "", nil
	}
	return path, err
}

// isDir: does the path exist, and is it a folder?
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// windowTitle builds the window title, for example
// "notes.txt - VimFrame - C:\Program Files\Vim\vim91\vim.exe".
type windowTitle struct {
	show func(string)

	mu        sync.Mutex
	vim, file string // file: "" without a name
	reported  bool   // Vim has already reported a file
}

// setVim remembers which Vim is running.
func (t *windowTitle) setVim(path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.vim = path
	t.update()
}

// setFile takes the active file, "" for one without a name.
func (t *windowTitle) setFile(path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.file, t.reported = "", true
	if path != "" {
		t.file = filepath.Base(path)
	}
	t.update()
}

// refresh writes the title again, for example in another language.
func (t *windowTitle) refresh() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.vim != "" {
		t.update()
	}
}

// update builds the title and shows it. The caller holds the lock.
func (t *windowTitle) update() {
	text := "VimFrame - " + t.vim
	if t.reported {
		name := t.file
		if name == "" {
			name = tr("untitled")
		}
		text = name + " - " + text
	}
	t.show(text)
}
