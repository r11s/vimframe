package main

// Versionsnummer von vimframe, steht nur hier.
const version = "0.1.0"

// Version zeigt der Dialog "Über vimframe".
func (s *TerminalService) Version() string { return version }
