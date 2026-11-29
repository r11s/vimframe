// Markdown-Vorschau: Vim schickt den Text, die Oberfläche stellt ihn dar.
package main

// Preview ist der Text einer md für die Vorschau.
type Preview struct {
	Seq    int    `json:"seq"`    // Reihenfolge, damit nichts Altes gewinnt
	Buffer int    `json:"buffer"` // Vims Nummer der Datei
	Path   string `json:"path"`   // voller Pfad, "" ohne Namen
	Visit  int    `json:"visit"`  // zählt Vims Wechsel zu einer md
	TooBig bool   `json:"tooBig"`
	Text   string `json:"text"`
}

// SetPreview sagt Vim, ob es den Text der md-Dateien schicken soll.
func (s *TerminalService) SetPreview(on bool) error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.preview(on)
}

func (s *TerminalService) resendPreview() error {
	link, err := s.connection()
	if err != nil {
		return err
	}
	return link.resendPreview()
}
