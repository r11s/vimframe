// previewmemory.go: remembers position and size of the separate preview window,
// also after it is closed.

package main

import "sync"

// Size of the preview window at first, and the smallest allowed size.
const (
	previewWidth     = 700
	previewHeight    = 700
	previewMinWidth  = 250
	previewMinHeight = 150
)

// previewMemory remembers the preview window. The window can be opened and
// closed many times, the memory stays. main.go uses it, session.go saves it.
type previewMemory struct {
	mu    sync.Mutex
	state *windowState  // nil: never yet
	live  *windowMemory // nil: no window to read from
	used  bool          // a window was open in this run
}

// saved returns the remembered state, ok only if it fits a preview window.
func (p *previewMemory) saved() (windowState, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state == nil || p.state.Width < previewMinWidth || p.state.Height < previewMinHeight {
		return windowState{}, false
	}
	return *p.state, true
}

// watch: the window is now where it should be; from here on what it shows
// counts.
func (p *previewMemory) watch(window *windowMemory) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live, p.used = window, true
}

// release reads the window a last time before it closes.
func (p *previewMemory) release(window *windowMemory) {
	p.read(window)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.live == window {
		p.live = nil
	}
}

// read takes over the state if window is the watched window.
func (p *previewMemory) read(window *windowMemory) {
	p.mu.Lock()
	watched := window != nil && p.live == window
	p.mu.Unlock()
	if !watched {
		return
	}
	// Outside of the lock: the window answers through its own thread.
	if state, ok := window.current(); ok {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.state = &state
	}
}

// current returns the state to be saved. Without a window in this run there is
// nothing new.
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
