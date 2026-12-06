// image.go: reading files that the reading view shows besides text. An image
// file that is open in Vim is shown from the file itself (frontend/picture.js),
// because Vim's text of it is useless.

package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Larger images are not shown.
const maxImage = 20 << 20

// ImageFile reads the image file Vim has open (full path).
func (f *FileService) ImageFile(file string) (Resource, error) {
	kind := resourceTypes[strings.ToLower(filepath.Ext(file))]
	if !filepath.IsAbs(file) || !strings.HasPrefix(kind, "image/") {
		return Resource{}, errors.New(tr("notRegular"))
	}
	return readResource(file, kind, maxImage, "imageTooBig")
}

// readResource reads a regular file of at most max bytes. tooBig is the text
// for a larger one.
func readResource(file, kind string, max int64, tooBig string) (Resource, error) {
	info, err := os.Stat(file)
	if err != nil {
		return Resource{}, err
	}
	if !info.Mode().IsRegular() {
		return Resource{}, errors.New(tr("notRegular"))
	}
	if info.Size() > max {
		return Resource{}, errors.New(tr(tooBig))
	}
	handle, err := os.Open(file)
	if err != nil {
		return Resource{}, err
	}
	defer handle.Close()
	data, err := io.ReadAll(io.LimitReader(handle, max))
	if err != nil {
		return Resource{}, err
	}
	return Resource{Path: file, Type: kind, Data: data}, nil
}
