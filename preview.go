// Markdown-Vorschau: Vim schickt den Text, die Oberfläche stellt ihn dar.
package main

// Preview ist der Inhalt für die Vorschau.
type Preview struct {
	Seq      int    `json:"seq"`      // Reihenfolge, damit nichts Altes gewinnt
	Buffer   int    `json:"buffer"`   // Vims Nummer der Datei
	Markdown bool   `json:"markdown"` // false: keine Markdown-Datei
	TooBig   bool   `json:"tooBig"`
	Text     string `json:"text"`
}

// SetPreview schaltet das Mitschicken des Texts ein oder aus.
func (s *TerminalService) SetPreview(on bool) error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.preview(on)
}
