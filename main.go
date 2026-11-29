// vimframe, erster Test: ein Fenster, darin vim.exe.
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

//go:embed all:frontend
var assets embed.FS

func main() {
	// Argumente (z. B. Dateinamen) gehen unverändert an Vim.
	term := &TerminalService{args: os.Args[1:]}
	files := &FileService{term: term}
	preview := &PreviewService{term: term}
	// Ohne Ordner für Einstellungen läuft alles, nur wird nichts gemerkt.
	term.settings, _ = settingsFile()
	sessions := newSessionService(files, sessionPath(term.settings), len(term.args) > 0)
	term.restoreEnv = sessions.vimEnv
	term.onSession = sessions.setOpen
	term.onExit = func() {
		if err := sessions.save(); err != nil {
			log.Print(err)
		}
	}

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
		// Ohne Windows-Titelleiste: sie wird mit dem Menü selbst gezeichnet.
		Frameless: true,
		// Ziehen und Doppelklick auf der Leiste macht dann Windows selbst.
		Windows: application.WindowsWindow{NonClientRegionSupport: true},
	}
	// Fenster wie beim letzten Schliessen. Maximiert wird erst in showWindow.
	last := sessions.last.Window
	if usable(last) {
		options.InitialPosition = application.WindowXY
		options.X, options.Y = last.X, last.Y
		options.Width, options.Height = last.Width, last.Height
	}
	win := app.Window.NewWithOptions(options)

	memory := &windowMemory{win: win, minW: minWidth, minH: minHeight}
	if usable(last) {
		memory.load(*last)
	}
	for _, event := range []events.WindowEventType{events.Common.WindowDidMove,
		events.Common.WindowDidResize, events.Common.WindowMaximise,
		events.Common.WindowUnMaximise} {
		win.OnWindowEvent(event, func(*application.WindowEvent) { memory.note() })
	}
	// Liegt genug davon auf einem der Bildschirme? Ohne Auskunft: ja.
	visible := func(state windowState) bool {
		var areas []application.Rect
		for _, screen := range app.Screen.GetAll() {
			areas = append(areas, screen.WorkArea)
		}
		return len(areas) == 0 || onScreen(state, areas)
	}
	sessions.window = memory.current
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
	// Eigenes Fenster für die Vorschau, mit der Titelleiste des Systems. Wo es
	// liegt, bestimmt der Benutzer: vimframe stellt nur wieder her, wohin er es
	// zuletzt gelegt hat. Unter Wayland gilt dabei nur die Grösse.
	previewBounds := &previewMemory{state: sessions.last.PreviewWindow}
	sessions.previewWindow = previewBounds.current
	var previewWin atomic.Pointer[application.WebviewWindow] // für den Titel
	// Neue Sprache: die Titel ändern und es den Fenstern sagen.
	term.onLanguage = func(lang string) {
		title.refresh()
		if w := previewWin.Load(); w != nil {
			w.SetTitle(tr("previewTitle"))
		}
		app.Event.Emit("vim:language", lang)
	}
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
		// Sobald die Seite läuft, steht das Fenster: genau hinsetzen wie das
		// Hauptfenster und erst von da an ablesen.
		var ready sync.Once
		w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
			ready.Do(func() {
				if place {
					want := application.Rect{X: saved.X, Y: saved.Y, Width: saved.Width, Height: saved.Height}
					w.SetBounds(want)
					if runtime.GOOS == "linux" {
						time.Sleep(300 * time.Millisecond) // der Fensterverwalter braucht etwas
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
	vim, file string // file: "" ohne Namen
	reported  bool   // Vim hat schon eine Datei gemeldet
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
	t.file, t.reported = "", true
	if path != "" {
		t.file = filepath.Base(path)
	}
	t.update()
}

// refresh schreibt den Titel neu, z. B. in einer anderen Sprache.
func (t *windowTitle) refresh() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.vim != "" {
		t.update()
	}
}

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
