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
	"sync/atomic"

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

	memory := &windowMemory{win: win}
	if usable(last) {
		memory.load(*last)
	}
	for _, event := range []events.WindowEventType{events.Common.WindowDidMove,
		events.Common.WindowDidResize, events.Common.WindowMaximise,
		events.Common.WindowUnMaximise} {
		win.OnWindowEvent(event, func(*application.WindowEvent) { memory.note() })
	}
	sessions.window = memory.current
	sessions.showWindow = func(saved *windowState) {
		if usable(saved) {
			var areas []application.Rect
			for _, screen := range app.Screen.GetAll() {
				areas = append(areas, screen.WorkArea)
			}
			if len(areas) > 0 && !onScreen(*saved, areas) {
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
	// Eigenes Fenster für die Vorschau, mit der Titelleiste von Windows. Beide
	// stehen nebeneinander, je auf der halben Arbeitsfläche des Bildschirms,
	// auf dem vimframe gerade ist.
	var restore func()                                       // stellt vimframe wieder an seinen alten Platz
	var previewWin atomic.Pointer[application.WebviewWindow] // für den Titel
	// Neue Sprache: die Titel ändern und es den Fenstern sagen.
	term.onLanguage = func(lang string) {
		title.refresh()
		if w := previewWin.Load(); w != nil {
			w.SetTitle(tr("previewTitle"))
		}
		app.Event.Emit("vim:language", lang)
	}
	preview.newWindow = func(closed func()) func() {
		options := application.WebviewWindowOptions{
			Title:     tr("previewTitle"),
			Width:     700,
			Height:    700,
			MinWidth:  250,
			MinHeight: 150,
			URL:       "/preview.html",
		}
		restore = nil
		var right application.Rect
		screen, err := win.GetScreen()
		arrange := err == nil && screen != nil && screen.WorkArea.Width > 0
		if arrange {
			// Gemerkt bleibt der Platz von vorher.
			memory.hold()
			var left application.Rect
			left, right = halves(screen.WorkArea)
			maximised := win.IsMaximised()
			if maximised {
				win.UnMaximise()
			}
			before := win.Bounds()
			restore = func() {
				// Inzwischen minimiert oder maximiert: so lassen.
				if win.IsMinimised() || win.IsMaximised() {
					return
				}
				win.SetBounds(before)
				if maximised {
					win.Maximise()
				}
			}
			win.SetBounds(left)
			options.InitialPosition = application.WindowXY
			options.X, options.Y = right.X, right.Y
			options.Width, options.Height = right.Width, right.Height
		}
		w := app.Window.NewWithOptions(options)
		if arrange {
			w.SetBounds(right)
		}
		previewWin.Store(w)
		w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
			previewWin.CompareAndSwap(w, nil)
			closed()
		})
		return w.Close
	}
	preview.restore = func() {
		if restore != nil {
			restore()
		}
		memory.release()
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
		preview.discard()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// halves teilt eine Fläche in eine linke und eine rechte Hälfte.
func halves(area application.Rect) (left, right application.Rect) {
	left, right = area, area
	left.Width = area.Width / 2
	right.X = area.X + left.Width
	right.Width = area.Width - left.Width
	return left, right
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
