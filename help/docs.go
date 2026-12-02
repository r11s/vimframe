// docs.go: reading Vim's help folder: the topic index "tags" and the help files.
// Which topic an input means is in topic.go.

package help

import (
	"bufio"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// docs is the help folder of Vim and what has been read from it.
type docs struct {
	dir string

	mu     sync.Mutex
	read   time.Time // modification time of the tags file that was read
	topics *topics
}

// topics is the topic index as read. It is not changed any more.
type topics struct {
	file  map[string]string // topic -> file name, as in tags
	names []string          // all topics, sorted
	files map[string]bool   // all files that are named in tags
}

// newDocs takes the folder; nothing is read yet.
func newDocs(dir string) *docs { return &docs{dir: dir} }

// index returns the topic index. It reads tags again if the file has changed,
// for example after an update of Vim.
func (h *docs) index() (*topics, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	path := filepath.Join(h.dir, "tags")
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if h.topics != nil && info.ModTime().Equal(h.read) {
		return h.topics, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	t := &topics{file: map[string]string{}, files: map[string]bool{}}
	// A line of tags: topic <Tab> file <Tab> search command.
	// Lines starting with "!_" describe the file itself.
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		fields := strings.SplitN(lines.Text(), "\t", 3)
		if len(fields) < 3 || strings.HasPrefix(fields[0], "!_") {
			continue
		}
		name, file := fields[0], fields[1]
		// Only files in the folder itself.
		if file != filepath.Base(file) {
			continue
		}
		t.file[name] = file
		t.files[file] = true
		t.names = append(t.names, name)
	}
	if err := lines.Err(); err != nil {
		return nil, err
	}
	if len(t.names) == 0 {
		return nil, errors.New("no topics in " + path)
	}
	slices.Sort(t.names)
	h.topics, h.read = t, info.ModTime()
	return t, nil
}

// text reads a help file. The caller passes only names that are in the topic
// index.
func (h *docs) text(file string) (string, error) {
	path := filepath.Join(h.dir, file)
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		// Some packages ship the help compressed.
		f, err = os.Open(path + ".gz")
		path += ".gz"
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	var from io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		zipped, err := gzip.NewReader(f)
		if err != nil {
			return "", err
		}
		defer zipped.Close()
		from = zipped
	}
	data, err := io.ReadAll(from)
	if err != nil {
		return "", err
	}
	if utf8.Valid(data) {
		return string(data), nil
	}
	// Old help files are written in Latin-1: every byte is one character.
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes), nil
}
