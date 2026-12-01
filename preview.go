// preview.go: the Markdown preview. Vim sends the text, the user interface
// displays it.

package main

// Preview is the text of a Markdown file for the preview.
type Preview struct {
	Seq    int    `json:"seq"`    // order, so nothing old wins
	Buffer int    `json:"buffer"` // Vim's number of the file
	Path   string `json:"path"`   // full path, "" without a name
	Visit  int    `json:"visit"`  // counts Vim's changes to a Markdown file
	TooBig bool   `json:"tooBig"`
	Text   string `json:"text"`
}

// SetPreview tells Vim whether to send the text of Markdown files.
func (s *TerminalService) SetPreview(on bool) error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.preview(on)
}

// resendPreview makes Vim send the text again, for a preview that has just
// started to listen.
func (s *TerminalService) resendPreview() error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.resendPreview()
}
