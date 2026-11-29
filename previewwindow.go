// Das Fenster der Markdown-Vorschau.
package main

import "sync"

// PreviewState ist, was ein neu geöffnetes Vorschaufenster wissen muss: Vim
// meldet nur Änderungen und wiederholt nichts.
type PreviewState struct {
	Line    int     `json:"line"`    // Cursorzeile
	Buffers Buffers `json:"buffers"` // offene und aktive Datei
	Theme   string  `json:"theme"`   // "light" oder "dark"
}

// PreviewService verwaltet das Vorschaufenster.
type PreviewService struct {
	term *TerminalService
	// Setzt main.go: Fenster öffnen (restored: wie beim letzten Mal, danach
	// bleibt Vim vorne; closed meldet sein Schliessen, zurück kommt die
	// Funktion zum Schliessen), Vim in den Vordergrund holen und der
	// Oberfläche sagen, dass der Benutzer das Fenster geschlossen hat.
	newWindow   func(restored bool, closed func()) (close func())
	focusEditor func()
	onClosed    func()

	mu          sync.Mutex
	closeWindow func() // nil: kein Fenster offen
	number      int    // des offenen Fensters, um alte Meldungen zu erkennen

	stateMu sync.Mutex
	state   PreviewState
}

// OpenWindow öffnet das Fenster, falls es noch keines gibt. restored: beim
// Start von vimframe, die Tastatur soll bei Vim bleiben.
func (p *PreviewService) OpenWindow(restored bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closeWindow != nil {
		return
	}
	p.number++
	number := p.number
	p.closeWindow = p.newWindow(restored, func() { p.closedByUser(number) })
}

// CloseWindow schliesst das Fenster, falls eines offen ist: beim Haken im Menü
// und beim Beenden.
func (p *PreviewService) CloseWindow() {
	closeWindow := p.take()
	if closeWindow == nil {
		return
	}
	// Zuerst abschalten: der Aufrufer schaltet vielleicht gleich wieder ein.
	_ = p.term.SetPreview(false)
	closeWindow()
}

// Dock schliesst das Fenster, weil die Vorschau ins Hauptfenster wechselt:
// Vim schickt also weiter.
func (p *PreviewService) Dock() {
	if closeWindow := p.take(); closeWindow != nil {
		closeWindow()
	}
}

// take vergisst das Fenster und gibt die Funktion zum Schliessen zurück, nil
// ohne offenes Fenster.
func (p *PreviewService) take() func() {
	p.mu.Lock()
	defer p.mu.Unlock()
	closeWindow := p.closeWindow
	p.closeWindow = nil
	return closeWindow
}

// closedByUser: Das Fenster wurde mit seinem × geschlossen. Kommt die Meldung
// von CloseWindow oder Dock selbst, ist nichts mehr zu tun.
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

// Ready ruft auf, wer eben zuzuhören begann, das Fenster oder die Vorschau im
// Hauptfenster: Vim schickt den Text noch einmal.
func (p *PreviewService) Ready() (PreviewState, error) {
	p.stateMu.Lock()
	state := p.state
	p.stateMu.Unlock()
	return state, p.term.resendPreview()
}

// FocusEditor gibt die Tastatur an Vim zurück.
func (p *PreviewService) FocusEditor() { p.focusEditor() }

func (p *PreviewService) setBuffers(buffers Buffers) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.state.Buffers = buffers
}

func (p *PreviewService) setStatus(status Status) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.state.Line, p.state.Theme = status.Line, status.Theme
}
