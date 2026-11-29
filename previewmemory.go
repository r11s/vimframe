// Merkt sich Platz und Grösse des eigenen Vorschaufensters, auch über das
// Schliessen hinaus.
package main

import "sync"

const (
	previewWidth     = 700
	previewHeight    = 700
	previewMinWidth  = 250
	previewMinHeight = 150
)

type previewMemory struct {
	mu    sync.Mutex
	state *windowState  // nil: noch nie
	live  *windowMemory // nil: kein Fenster, an dem sich etwas ablesen lässt
	used  bool          // in diesem Lauf war ein Fenster offen
}

// saved ist der gemerkte Stand, ok nur, wenn er zu einem Vorschaufenster passt.
func (p *previewMemory) saved() (windowState, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state == nil || p.state.Width < previewMinWidth || p.state.Height < previewMinHeight {
		return windowState{}, false
	}
	return *p.state, true
}

// watch: Das Fenster steht jetzt, wo es soll; ab hier gilt, was es zeigt.
func (p *previewMemory) watch(window *windowMemory) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live, p.used = window, true
}

// release liest das Fenster ein letztes Mal ab, bevor es zugeht.
func (p *previewMemory) release(window *windowMemory) {
	p.read(window)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.live == window {
		p.live = nil
	}
}

// read übernimmt den Stand, falls window das beobachtete Fenster ist.
func (p *previewMemory) read(window *windowMemory) {
	p.mu.Lock()
	watched := window != nil && p.live == window
	p.mu.Unlock()
	if !watched {
		return
	}
	// Ausserhalb der Sperre: Das Fenster antwortet über seinen eigenen Thread.
	if state, ok := window.current(); ok {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.state = &state
	}
}

// current ist der Stand zum Speichern. Ohne ein Fenster in diesem Lauf gibt es
// nichts Neues.
func (p *previewMemory) current() (windowState, bool) {
	p.mu.Lock()
	live := p.live
	p.mu.Unlock()
	p.read(live)

	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.used || p.state == nil {
		return windowState{}, false
	}
	return *p.state, true
}
