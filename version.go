// version.go: the version number.

package main

// version is the version number of vimframe, it is only here.
const version = "0.1.0"

// Version is shown by the dialog "About vimframe".
func (s *TerminalService) Version() string { return version }
