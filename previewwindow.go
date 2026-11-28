// Die Markdown-Vorschau in einem eigenen Fenster.
package main

import "sync"

// PreviewState ist, was ein neu geöffnetes Vorschaufenster wissen muss: Vim
// meldet nur Änderungen und wiederholt nichts.
type PreviewState struct {
	Line   int    `json:"line"`   // Cursorzeile
	Buffer int    `json:"buffer"` // aktive Datei
	Theme  string `json:"theme"`  // "light" oder "dark"
}

// PreviewService verwaltet das Vorschaufenster.
type PreviewService struct {
	term *TerminalService
	// Setzt main.go: Fenster öffnen (closed meldet sein Schliessen, zurück
	// kommt die Funktion zum Schliessen), Vim in den Vordergrund holen und der
	// Oberfläche sagen, dass der Benutzer das Fenster geschlossen hat.
	newWindow   func(closed func()) (close func())
	focusEditor func()
	onClosed    func()

	mu          sync.Mutex
	closeWindow func() // nil: kein Fenster offen
	number      int    // des offenen Fensters, um alte Meldungen zu erkennen

	stateMu sync.Mutex
	state   PreviewState
}

// OpenWindow öffnet das Fenster, falls es noch keines gibt.
func (p *PreviewService) OpenWindow() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closeWindow != nil {
		return
	}
	p.number++
	number := p.number
	p.closeWindow = p.newWindow(func() { p.closedByUser(number) })
}

// CloseWindow schliesst das Fenster, z. B. beim Wechsel auf die Vorschau
// neben Vim.
func (p *PreviewService) CloseWindow() {
	p.mu.Lock()
	closeWindow := p.closeWindow
	p.closeWindow = nil
	p.mu.Unlock()

	if closeWindow != nil {
		// Zuerst abschalten: der Aufrufer schaltet vielleicht gleich wieder ein.
		_ = p.term.SetPreview(false)
		closeWindow()
	}
}

// closedByUser: Das Fenster wurde mit seinem × geschlossen. Kommt die Meldung
// von CloseWindow selbst, ist nichts mehr zu tun.
func (p *PreviewService) closedByUser(number int) {
	p.mu.Lock()
	if p.closeWindow == nil || number != p.number {
		p.mu.Unlock()
		return
	}
	p.closeWindow = nil
	p.mu.Unlock()

	_ = p.term.SetPreview(false)
	p.onClosed()
}

// Ready ruft das Fenster auf, sobald es zuhört. Erst dann schickt Vim den Text.
func (p *PreviewService) Ready() (PreviewState, error) {
	p.stateMu.Lock()
	state := p.state
	p.stateMu.Unlock()
	return state, p.term.SetPreview(true)
}

// FocusEditor gibt die Tastatur an Vim zurück.
func (p *PreviewService) FocusEditor() { p.focusEditor() }

func (p *PreviewService) setBuffers(buffers Buffers) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.state.Buffer = buffers.Current
}

func (p *PreviewService) setStatus(status Status) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.state.Line, p.state.Theme = status.Line, status.Theme
}
