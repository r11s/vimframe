// page.go: what the reading view needs for an HTML file. The page is shown in a
// closed frame (frontend/page.js) that cannot load anything itself. So the user
// interface asks here for the style sheets, images and fonts lying beside the
// file and puts them into the page.
//
// guardRuntime belongs to the same subject: it keeps an address in a page from
// ever calling the Go program.

package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Larger files are left out.
const maxResource = 5 << 20

// The only kinds of files a page gets, with their types.
var resourceTypes = map[string]string{
	".css": "text/css",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".svg": "image/svg+xml", ".webp": "image/webp",
	".bmp": "image/bmp", ".ico": "image/x-icon", ".avif": "image/avif",
	".woff": "font/woff", ".woff2": "font/woff2",
	".ttf": "font/ttf", ".otf": "font/otf",
}

// An address with a scheme ("https:", "data:", also "C:") is not a file beside
// the page.
var scheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

// Resource is a file a page refers to.
type Resource struct {
	Path string `json:"path"` // full path, for the references inside a style sheet
	Type string `json:"type"`
	Data []byte `json:"data"` // arrives in JavaScript as Base64
}

// PageResource reads what the page doc (full path) refers to. base is the file
// containing the reference ref: the page itself or a style sheet. Only files in
// the opened folder or in the folder of the page (and below) are given out.
func (f *FileService) PageResource(doc, base, ref string) (Resource, error) {
	file, err := resourcePath(f.folder(), doc, base, ref)
	if err != nil {
		return Resource{}, err
	}
	kind := resourceTypes[strings.ToLower(filepath.Ext(file))]
	info, err := os.Stat(file)
	if err != nil {
		return Resource{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxResource {
		return Resource{}, errors.New(tr("notRegular"))
	}
	handle, err := os.Open(file)
	if err != nil {
		return Resource{}, err
	}
	defer handle.Close()
	data, err := io.ReadAll(io.LimitReader(handle, maxResource))
	if err != nil {
		return Resource{}, err
	}
	return Resource{Path: file, Type: kind, Data: data}, nil
}

// resourcePath turns a reference like a browser would, into a path. An address
// beginning with "/" counts from the opened folder, as if that were a website.
func resourcePath(folder, doc, base, ref string) (string, error) {
	refused := errors.New(tr("outsideFolder"))
	ref, _, _ = strings.Cut(ref, "#")
	ref, _, _ = strings.Cut(ref, "?")
	ref = strings.TrimSpace(ref)
	if ref == "" || scheme.MatchString(ref) || strings.HasPrefix(ref, "//") ||
		!filepath.IsAbs(doc) || !filepath.IsAbs(base) {
		return "", refused
	}
	if plain, err := url.PathUnescape(ref); err == nil {
		ref = plain
	}
	if _, ok := resourceTypes[strings.ToLower(path.Ext(ref))]; !ok {
		return "", refused
	}
	home := filepath.Dir(doc)
	from := filepath.Dir(base)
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

// guardRuntime lets calls of the Go program through only as POST, which is how
// the user interface makes them. Wails would also accept them as an ordinary
// address, for example of an image, and then a page would not need a script to
// call the program.
func guardRuntime(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wails/runtime" && r.Method != http.MethodPost {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}
