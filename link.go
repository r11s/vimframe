// link.go: Ctrl+click on a link in the reading view (frontend/reading.js). An
// address on the web opens in the browser of the system, a file beside the one
// shown opens as a tab. Nothing else leaves the view: a page never gets to call
// the program by itself, the click comes from the user.

package main

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
)

// OpenExternal opens an address in the browser of the system. Only http and
// https are accepted.
func (f *FileService) OpenExternal(address string) error {
	address = strings.TrimSpace(address)
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New(tr("linkRefused") + ": " + address)
	}
	if err := openBrowser(u.String()); err != nil {
		return err
	}
	return nil
}

// OpenLink opens the file a link of the file doc (full path) points to, in Vim.
// A part after "#" or "?" is ignored. Only files in the opened folder or in the
// folder of doc (and below) are opened.
func (f *FileService) OpenLink(doc, ref string) error {
	file, err := linkPath(f.folder(), doc, ref)
	if err != nil {
		return err
	}
	return f.openPath(file)
}

// linkPath turns a reference like a browser would, into a path. An address
// beginning with "/" counts from the opened folder, as if that were a website.
func linkPath(folder, doc, ref string) (string, error) {
	refused := errors.New(tr("outsideFolder"))
	ref, _, _ = strings.Cut(ref, "#")
	ref, _, _ = strings.Cut(ref, "?")
	ref = strings.TrimSpace(ref)
	if ref == "" || scheme.MatchString(ref) || strings.HasPrefix(ref, "//") ||
		!filepath.IsAbs(doc) {
		return "", refused
	}
	if plain, err := url.PathUnescape(ref); err == nil {
		ref = plain
	}
	home := filepath.Dir(doc)
	from := home
	if strings.HasPrefix(ref, "/") {
		from = folder
		if from == "" {
			from = home
		}
	}
	file := filepath.Join(from, filepath.FromSlash(ref))
	for _, root := range []string{folder, home} {
		if root == "" {
			continue
		}
		if rel, err := filepath.Rel(root, file); err == nil && filepath.IsLocal(rel) {
			return file, nil
		}
	}
	return "", refused
}
