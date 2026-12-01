// previewwindow.go: the window of the Markdown preview.

package main

import "sync"

// PreviewState is what a newly opened preview window needs to know: Vim only
// reports changes and does not repeat anything.
type PreviewState struct {
	Line    int     `json:"line"`    // cursor line
	Buffers Buffers `json:"buffers"` // open and active file
	Theme   string  `json:"theme"`   // "light" or "dark"
}

// PreviewService manages the preview window.
type PreviewService struct {
	term *TerminalService
	// Filled in by main.go: open the window (restored: as last time, Vim stays in
	// front; closed reports that it was closed, the result is the function that
	// closes it), bring Vim to the front, and tell the user interface that the user
	// has closed the window.
	newWindow   func(restored bool, closed func()) (close func())
	focusEditor func()
	onClosed    func()

	mu          sync.Mutex
	closeWindow func() // nil: no window open
	number      int    // of the open window, to recognise old messages

	stateMu sync.Mutex
	state   PreviewState
}

// OpenWindow opens the window if there is none yet. restored: at the start of
// vimframe, the keyboard shall stay with Vim.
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

// CloseWindow closes the window if one is open: for the check mark in the menu
// and when quitting.
func (p *PreviewService) CloseWindow() {
	closeWindow := p.take()
	if closeWindow == nil {
		return
	}
	// Switch off first: the caller may switch it on again right away.
	_ = p.term.SetPreview(false)
	closeWindow()
}

// Dock closes the window because the preview moves into the main window, so Vim
// keeps sending.
func (p *PreviewService) Dock() {
	if closeWindow := p.take(); closeWindow != nil {
		closeWindow()
	}
}

// take forgets the window and returns the function that closes it, nil without
// an open window.
func (p *PreviewService) take() func() {
	p.mu.Lock()
	defer p.mu.Unlock()
	closeWindow := p.closeWindow
	p.closeWindow = nil
	return closeWindow
}

// closedByUser: the window was closed with its ×. If the message comes from
// CloseWindow or Dock itself, there is nothing left to do.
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

// Ready is called by whoever has just started to listen, the window or the
// preview in the main window: Vim sends the text again.
func (p *PreviewService) Ready() (PreviewState, error) {
	p.stateMu.Lock()
	state := p.state
	p.stateMu.Unlock()
	return state, p.term.resendPreview()
}

// FocusEditor gives the keyboard back to Vim.
func (p *PreviewService) FocusEditor() { p.focusEditor() }

// setBuffers keeps the latest list of open files, for a window opened later.
func (p *PreviewService) setBuffers(buffers Buffers) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.state.Buffers = buffers
}

// setStatus keeps the latest cursor line and theme, for a window opened later.
func (p *PreviewService) setStatus(status Status) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.state.Line, p.state.Theme = status.Line, status.Theme
}
