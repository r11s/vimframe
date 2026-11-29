// Merkt sich Platz und Grösse des Fensters.
package main

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	standardWidth  = 1200
	standardHeight = 650
	minWidth       = 400
	minHeight      = 200
	titleHeight    = 32 // eigene Titelleiste, daran greift man das Fenster
)

// windowSource ist, was vom Fenster gebraucht wird.
type windowSource interface {
	Bounds() application.Rect
	IsMaximised() bool
	IsMinimised() bool
	IsFullscreen() bool
}

// windowMemory hält fest, wie das Fenster zuletzt war. Maximiert behält es
// Platz und Grösse von vorher.
type windowMemory struct {
	win        windowSource
	minW, minH int // kleiner ist keine Grösse, die man sich merkt

	mu    sync.Mutex
	state windowState
	known bool
}

// note schaut nach, wie das Fenster jetzt ist.
func (m *windowMemory) note() {
	if m.win.IsMinimised() || m.win.IsFullscreen() {
		return
	}
	// Ausserhalb der Sperre: Das Fenster antwortet über seinen eigenen Thread.
	maximised := m.win.IsMaximised()
	var bounds application.Rect
	if !maximised {
		bounds = m.win.Bounds()
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if !maximised && bounds.Width >= m.minW && bounds.Height >= m.minH {
		m.state = windowState{X: bounds.X, Y: bounds.Y, Width: bounds.Width, Height: bounds.Height}
		m.known = true
	}
	m.state.Maximised = maximised
}

// load übernimmt den gemerkten Stand.
func (m *windowMemory) load(state windowState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state, m.known = state, true
}

func (m *windowMemory) current() (windowState, bool) {
	m.note()
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state, m.known
}

// frameShift: Unter X11 setzt Wails den Rahmen eines Fensters an die Stelle,
// liest aber die Ecke darunter ab; sonst rutschte es bei jedem Start um die
// Titelleiste weiter. Zurück kommt, wohin es stattdessen gesetzt werden muss,
// false, wenn nichts zu tun ist oder der Unterschied nicht vom Rahmen kommt.
func frameShift(want, got application.Rect) (application.Rect, bool) {
	dx, dy := got.X-want.X, got.Y-want.Y
	if (dx == 0 && dy == 0) || dx < 0 || dy < 0 || dx > 64 || dy > 64 {
		return want, false
	}
	want.X, want.Y = want.X-dx, want.Y-dy
	return want, true
}

// usable: Die Grösse passt zu einem Fenster von vimframe.
func usable(w *windowState) bool {
	return w != nil && w.Width >= minWidth && w.Height >= minHeight
}

// onScreen: Ist genug von der Titelleiste auf einem Bildschirm, um das
// Fenster zu greifen? Sonst fehlt vielleicht ein Bildschirm von damals.
func onScreen(w windowState, areas []application.Rect) bool {
	for _, a := range areas {
		width := min(w.X+w.Width, a.X+a.Width) - max(w.X, a.X)
		height := min(w.Y+titleHeight, a.Y+a.Height) - max(w.Y, a.Y)
		if width >= 100 && height >= titleHeight/2 {
			return true
		}
	}
	return false
}
