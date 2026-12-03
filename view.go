// view.go: line numbers, cursor line, cursor shape and color, contrast, the
// attributes of the scheme "default" and the mouse buttons, chosen in the menu.
//
// vimframe remembers the choice in the settings file, the vimrc stays unchanged.
// Line numbers and cursor line are options of Vim, so Vim applies them. The
// cursor is drawn by the user interface (app.js). Vim tells the colors for it,
// since they depend on the color scheme, and for a good contrast adjusts the
// color of the cursor line.

package main

import "encoding/json"

// ViewChoice is the user's own choice from the menu. A field that is not set
// means: as in the vimrc. Contrast and GuiAttrs are on unless set to false. The middle and
// the right mouse button are blocked unless MouseButtons is set.
type ViewChoice struct {
	Number         *bool  `json:"number,omitempty"`
	RelativeNumber *bool  `json:"relativeNumber,omitempty"`
	CursorLine     *bool  `json:"cursorLine,omitempty"`
	Cursor         string `json:"cursor,omitempty"`      // "", "mode" or "block"
	CursorBlink    bool   `json:"cursorBlink,omitempty"` // only with an own cursor
	// CursorColor is "" or "red", "orange", "yellow", "green", "blue", "violet".
	CursorColor string `json:"cursorColor,omitempty"`
	Contrast    *bool  `json:"contrast,omitempty"` // not set: on
	// GuiAttrs gives the scheme "default" the attributes (bold ...) that gvim
	// shows. Not set: on.
	GuiAttrs *bool `json:"guiAttrs,omitempty"`
	// MouseButtons passes the middle and the right mouse button on to Vim. Not
	// set: blocked. Only the user interface (app.js) uses it, Vim ignores it.
	MouseButtons bool `json:"mouseButtons,omitempty"`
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
	// Even if saving fails the choice applies until vimframe is closed.
	if link, err := s.connection(); err == nil {
		if err := link.view(view); err != nil {
			return err
		}
	}
	return saveErr
}
