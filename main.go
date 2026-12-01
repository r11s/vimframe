// vimframe is Vim in its own window with a file tree, tabs and a Markdown
// preview, for Windows, Linux and macOS.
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
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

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
//  5. The separate preview window
//  6. File dialogs
//  7. Closing, and the start of the event loop
//
// Most assignments of the form "x.onSomething = func…" do not run anything yet.
// They only define what happens later.
func main() {
	// --- 1. Create the services ---
	//
	// term runs Vim, files handles files, preview the preview, sessions the last
	// state. Arguments (for example file names) are passed on to Vim unchanged.
	term := &TerminalService{args: os.Args[1:]}
	files := &FileService{term: term}
	preview := &PreviewService{term: term}
	// Without a settings folder everything works, nothing is remembered.
	term.settings, _ = settingsFile()
	sessions := newSessionService(files, sessionPath(term.settings), len(term.args) > 0)
	term.restoreEnv = sessions.vimEnv
	term.onSession = sessions.setOpen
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
		Services: []application.Service{
			application.NewService(term),
			application.NewService(files),
			application.NewService(preview),
			application.NewService(sessions),
		},
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		OnShutdown: term.shutdown,
	})
	term.app = app

	options := application.WebviewWindowOptions{
		Title:     "vimframe",
		Width:     standardWidth,
		Height:    standardHeight,
		MinWidth:  minWidth,
		MinHeight: minHeight,
		URL:       "/",
		// No Windows title bar: vimframe draws its own, together with the menu.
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
		preview.setBuffers(list)
		app.Event.Emit("vim:buffers", list)
	}
	term.onStatus = func(status Status) {
		preview.setStatus(status)
		app.Event.Emit("vim:status", status)
	}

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
	term.onPreview = func(text Preview) { app.Event.Emit("vim:preview", text) }
	term.onReading = func(text Preview) { app.Event.Emit("vim:reading", text) }
	term.onBusy = func(state Busy) { app.Event.Emit("vim:busy", state) }
	// --- 5. The separate preview window ---
	//
	// With the title bar of the system. The user decides where it is: vimframe only
	// puts it back where it was last. On Wayland only the size is restored.
	previewBounds := &previewMemory{state: sessions.last.PreviewWindow}
	sessions.previewWindow = previewBounds.current
	var previewWin atomic.Pointer[application.WebviewWindow] // for its title
	// New language: change the titles and tell the windows.
	term.onLanguage = func(lang string) {
		title.refresh()
		if w := previewWin.Load(); w != nil {
			w.SetTitle(tr("previewTitle"))
		}
		app.Event.Emit("vim:language", lang)
	}
	// newWindow opens the window and returns the function that closes it.
	// PreviewService (previewwindow.go) calls it.
	preview.newWindow = func(restored bool, closed func()) func() {
		options := application.WebviewWindowOptions{
			Title:     tr("previewTitle"),
			Width:     previewWidth,
			Height:    previewHeight,
			MinWidth:  previewMinWidth,
			MinHeight: previewMinHeight,
			URL:       "/preview.html",
		}
		saved, known := previewBounds.saved()
		place := known && visible(saved)
		if known {
			options.Width, options.Height = saved.Width, saved.Height
		}
		if place {
			options.InitialPosition = application.WindowXY
			options.X, options.Y = saved.X, saved.Y
		}
		w := app.Window.NewWithOptions(options)
		previewWin.Store(w)

		bounds := &windowMemory{win: w, minW: previewMinWidth, minH: previewMinHeight}
		if known {
			bounds.load(saved)
		}
		// Once the page runs, the window is there: place it exactly, like the main
		// window, and only then start reading its position.
		var ready sync.Once
		w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
			ready.Do(func() {
				if place {
					want := application.Rect{X: saved.X, Y: saved.Y, Width: saved.Width, Height: saved.Height}
					w.SetBounds(want)
					if runtime.GOOS == "linux" {
						time.Sleep(300 * time.Millisecond) // the window manager needs a moment
						if shifted, ok := frameShift(want, w.Bounds()); ok {
							w.SetBounds(shifted)
							time.Sleep(300 * time.Millisecond)
						}
					}
				}
				if known && saved.Maximised {
					w.Maximise()
				}
				previewBounds.watch(bounds)
				if restored {
					win.Focus()
				}
			})
		})
		for _, event := range []events.WindowEventType{events.Common.WindowDidMove,
			events.Common.WindowDidResize, events.Common.WindowMaximise,
			events.Common.WindowUnMaximise} {
			w.OnWindowEvent(event, func(*application.WindowEvent) { previewBounds.read(bounds) })
		}
		w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
			previewBounds.release(bounds)
			previewWin.CompareAndSwap(w, nil)
			closed()
		})
		return w.Close
	}
	preview.focusEditor = func() { win.Focus() }
	preview.onClosed = func() { app.Event.Emit("vim:previewclosed") }
	term.onSaveAs = files.saveAs
	term.onWritten = func() { app.Event.Emit("vim:written") }

	// --- 6. What files reports to the user interface, and the file dialogs ---
	//
	// Wails shows the dialogs of the operating system. An empty path means:
	// cancelled.
	files.showFile = func(rel string) { app.Event.Emit("vim:file", rel) }
	files.showError = func(err error) { app.Event.Emit("vim:error", err.Error()) }
	files.showFolder = func(change FolderChange) { app.Event.Emit("vim:folder", change) }
	term.onFolder = files.folderSwitched
	files.chooseDir = func() (string, error) {
		return chosen(app.Dialog.OpenFile().
			CanChooseDirectories(true).
			CanChooseFiles(false).
			AttachToWindow(win).
			SetTitle(tr("openFolder")).
			PromptForSingleSelection())
	}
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

	// --- 7. Closing and start ---
	//
	// Closing the window: ask Vim first, so nothing gets lost. A "hook" runs before
	// the window closes and can stop it with Cancel.
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !term.requestClose() {
			e.Cancel()
			return
		}
		// Otherwise vimframe would keep running with only the preview window.
		preview.CloseWindow()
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
// "notes.txt - vimframe - C:\Program Files\Vim\vim91\vim.exe".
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
	text := "vimframe - " + t.vim
	if t.reported {
		name := t.file
		if name == "" {
			name = tr("untitled")
		}
		text = name + " - " + text
	}
	t.show(text)
}
