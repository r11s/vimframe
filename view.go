// view.go: what the menu Settings chooses: some options of Vim (line numbers,
// cursor line, wrapping, invisible characters, spelling, indent, search,
// clipboard), cursor shape and color, contrast, the attributes of the color
// scheme and the mouse.
//
// VimFrame remembers the choice in the settings file, the vimrc stays unchanged.
// The options of Vim are applied by Vim (vim/vimframe.vim). The
// cursor is drawn by the user interface (app.js). Vim tells the colors for it,
// since they depend on the color scheme, and for a good contrast adjusts the
// color of the cursor line.

package main

import "encoding/json"

// ViewChoice is the user's own choice from the menu. A field that is not set
// means: as in the vimrc. Contrast, GuiAttrs and NeovimMouse are on unless set
// to false, so are ExplorerScrollbar and TagClick. The middle and the right mouse button go to Vim unless BlockButtons
// is set.
type ViewChoice struct {
	Number         *bool `json:"number,omitempty"`
	RelativeNumber *bool `json:"relativeNumber,omitempty"`
	CursorLine     *bool `json:"cursorLine,omitempty"`
	// More options of Vim, set the same way: not set means as in the vimrc.
	Wrap       *bool `json:"wrap,omitempty"`
	Invisible  *bool `json:"invisible,omitempty"`  // show invisible characters
	ExpandTab  *bool `json:"expandTab,omitempty"`  // tab key inserts spaces
	HlSearch   *bool `json:"hlSearch,omitempty"`   // highlight the matches
	IgnoreCase *bool `json:"ignoreCase,omitempty"` // search without case
	SmartCase  *bool `json:"smartCase,omitempty"`  // ... unless there is a capital
	Clipboard  *bool `json:"clipboard,omitempty"`  // "unnamedplus" in 'clipboard'
	// Indent is the width for 'tabstop' and 'shiftwidth', 0: as in the vimrc.
	Indent int `json:"indent,omitempty"`
	// Spell is "" (as in the vimrc), "off" or a language for 'spelllang'.
	Spell       string `json:"spell,omitempty"`
	Cursor      string `json:"cursor,omitempty"`      // "", "mode", "block", "bar" or "underline"
	CursorBlink bool   `json:"cursorBlink,omitempty"` // only with an own cursor
	// CursorColor is "" or "red", "orange", "yellow", "green", "blue", "violet".
	CursorColor string `json:"cursorColor,omitempty"`
	Contrast    *bool  `json:"contrast,omitempty"` // not set: on
	// GuiAttrs gives the color scheme the attributes (bold ...) that gvim
	// shows. Not set: on.
	GuiAttrs *bool `json:"guiAttrs,omitempty"`
	// NeovimMouse sets 'mousemodel' to "popup_setpos" and gives Vim the small
	// menu of Neovim for the right button. Not set: on. Off: Vim's own way.
	NeovimMouse *bool `json:"neovimMouse,omitempty"`
	// RightMenu says which menu the right mouse button opens in Neovim: "" (not
	// set) the one of the window, "editor" Neovim's own, drawn in the terminal.
	// Vim has no menu of its own in the terminal, so for Vim it makes no
	// difference. Applies at the next start.
	RightMenu string `json:"rightMenu,omitempty"`
	// TagClick lets Ctrl+click (and g and click) on a word jump to its tag, as in
	// Vim. Not set: on. Off: these mouse keys do nothing; CTRL-] stays.
	TagClick *bool `json:"tagClick,omitempty"`
	// ExplorerScrollbar shows the vertical scroll bar of the file tree. Not set:
	// on. Off: no bar, the tree still scrolls with the wheel. Only the user
	// interface (app.js) uses it, Vim ignores it.
	ExplorerScrollbar *bool `json:"explorerScrollbar,omitempty"`
	// The font of the terminal, only for the user interface (app.js,
	// terminalfont.js checks the values); Vim ignores them. Not set: Cascadia
	// Mono, 15 pixels, line spacing 1. They apply after a restart.
	FontFamily string  `json:"fontFamily,omitempty"` // name, or "monospace" for the system
	FontSize   int     `json:"fontSize,omitempty"`   // pixels
	LineHeight float64 `json:"lineHeight,omitempty"` // factor, 1 to 2
	// BlockButtons keeps the middle and the right mouse button from Vim. Not
	// set: they go to Vim (paste, menu). Only the user interface (app.js) uses
	// it, Vim ignores it. Before 4 December the buttons were blocked unless
	// "mouseButtons" was set; that old key is ignored.
	BlockButtons bool `json:"blockButtons,omitempty"`
}

// neovimMouse tells whether the mouse works as in Neovim (the default).
func (v ViewChoice) neovimMouse() bool {
	return v.NeovimMouse == nil || *v.NeovimMouse
}

// env passes the choice on to Vim at the start.
func (v ViewChoice) env() string {
	data, err := json.Marshal(v)
	if err != nil {
		data = []byte("{}")
	}
	return "VIMFRAME_VIEW=" + string(data)
}

// SavedView returns the choice from the settings file, for the menu.
func (s *TerminalService) SavedView() ViewChoice {
	return loadSettings(s.settings).View
}

// SetView takes over a new choice: it is saved and, if Vim is running, applied
// at once.
//
// Called by the menu (app.js). Vim reports the result with "status".
func (s *TerminalService) SetView(view ViewChoice) error {
	saveErr := updateSettings(s.settings, func(saved *settings) { saved.View = view })
	// Even if saving fails the choice applies until VimFrame is closed.
	if link, err := s.connection(); err == nil {
		if err := link.view(view); err != nil {
			return err
		}
	}
	return saveErr
}
