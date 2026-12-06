// hex.go: a binary file is shown as hex and ASCII (frontend/hex.js), because
// Vim's text of it is hard to read. The file is read in sections, so that a
// large one is no problem.

package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// So many bytes are shown at once. frontend/hex.js counts with the same size.
const sectionSize = 64 << 10

// Section is a part of a file.
type Section struct {
	Offset int64  `json:"offset"` // where it starts
	Size   int64  `json:"size"`   // of the whole file
	Data   []byte `json:"data"`   // arrives in JavaScript as Base64
}

// FileSection reads the section of the file (full path) that holds the byte at
// offset. Behind the end, for example after the file has become shorter, it is
// the last section.
func (f *FileService) FileSection(file string, offset int64) (Section, error) {
	if !filepath.IsAbs(file) {
		return Section{}, errors.New(tr("notRegular"))
	}
	// Before opening: opening a named pipe would wait.
	info, err := os.Stat(file)
	if err != nil {
		return Section{}, err
	}
	if !info.Mode().IsRegular() {
		return Section{}, errors.New(tr("notRegular"))
	}
	size := info.Size()
	offset = max(0, min(offset, size-1))
	offset -= offset % sectionSize
	handle, err := os.Open(file)
	if err != nil {
		return Section{}, err
	}
	defer handle.Close()
	data, err := io.ReadAll(io.NewSectionReader(handle, offset, sectionSize))
	if err != nil {
		return Section{}, err
	}
	return Section{Offset: offset, Size: size, Data: data}, nil
}
