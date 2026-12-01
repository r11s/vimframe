// reading.go: the reading view. It shows a Markdown file formatted in place of
// Vim, read only. The user interface does that (frontend/reading.js); Go only
// passes on the requests and Vim's answers.

package main

// Busy says whether Vim is carrying out a command of vimframe. While it does,
// it may ask a question, and then the reading view has to uncover Vim.
type Busy struct {
	Busy bool `json:"busy"`
	// The command has ended with an error, which Vim shows.
	Failed bool `json:"failed"`
}

// ReadBuffer asks Vim for the text of the file nr. The answer comes as event
// "vim:reading".
func (f *FileService) ReadBuffer(nr int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.read(nr)
}

// GoToLine puts Vim's cursor into a line (from 1) of the file nr.
func (f *FileService) GoToLine(nr, line int) error {
	link, err := f.term.connection()
	if err != nil {
		return err
	}
	return link.goTo(nr, line)
}
