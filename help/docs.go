// docs.go: reading Vim's help folders: the topic index (the files "tags" and
// "tags-xx" of the translations) and the help files.
// Which topic an input means is in topic.go.

package help

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// docs reads the topic index and keeps it until a tags file changes.
type docs struct {
	mu     sync.Mutex
	key    string // folders and languages of the index below
	sig    string // modification times of the tags files that were read
	topics *topics
}

// topics is the topic index as read. It is not changed any more.
type topics struct {
	file  map[string]string // topic -> file name, as in tags
	names []string          // all topics, sorted
	files map[string]bool   // all files that are named in tags
	dir   map[string]string // file name -> the folder it is in
	lang  map[string]string // file name -> language of the file, empty for English
}

// source is one tags file with the folder of the files that it names.
type source struct {
	dir  string
	tags string
	lang string // empty for English
}

// sources lists the tags files in the order in which they count, like Vim: for
// every language of langs its tags-xx files, and the English tags last. "en" in
// the list puts the English tags at that place.
func sources(info Info, langs []string) []source {
	var list []source
	english := false
	addEnglish := func() {
		if !english {
			list = append(list, source{dir: info.Dir, tags: filepath.Join(info.Dir, "tags")})
			english = true
		}
	}
	for _, lang := range langs {
		if lang == "en" {
			addEnglish()
			continue
		}
		for _, dir := range info.Translations[lang] {
			list = append(list, source{dir: dir, tags: filepath.Join(dir, "tags-"+lang), lang: lang})
		}
	}
	addEnglish()
	return list
}

// index returns the topic index for the languages. It reads the tags files again
// if one has changed, for example after an update of Vim. A topic counts in the
// first language that has it. A missing translation is skipped, a missing
// English tags file is an error.
func (d *docs) index(info Info, langs []string) (*topics, error) {
	list := sources(info, langs)
	var key, sig strings.Builder
	var usable []source
	for _, src := range list {
		key.WriteString(src.tags + "\n")
		stat, err := os.Stat(src.tags)
		if err != nil {
			if src.dir == info.Dir && filepath.Base(src.tags) == "tags" {
				return nil, err
			}
			continue
		}
		fmt.Fprintf(&sig, "%s %d\n", src.tags, stat.ModTime().UnixNano())
		usable = append(usable, src)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.topics != nil && d.key == key.String() && d.sig == sig.String() {
		return d.topics, nil
	}
	t := &topics{file: map[string]string{}, files: map[string]bool{}, dir: map[string]string{}, lang: map[string]string{}}
	for _, src := range usable {
		err := readTags(src, t)
		// The English tags must be usable, a broken translation is left out.
		if err != nil && src.dir == info.Dir && filepath.Base(src.tags) == "tags" {
			return nil, err
		}
	}
	if len(t.file) == 0 {
		return nil, errors.New("no topics in " + filepath.Join(info.Dir, "tags"))
	}
	for name := range t.file {
		t.names = append(t.names, name)
	}
	slices.Sort(t.names)
	d.topics, d.key, d.sig = t, key.String(), sig.String()
	return t, nil
}

// readTags adds the topics of one tags file. Topics that are already there stay.
func readTags(src source, t *topics) error {
	f, err := os.Open(src.tags)
	if err != nil {
		return err
	}
	defer f.Close()
	// A line of tags: topic <Tab> file <Tab> search command.
	// Lines starting with "!_" describe the file itself.
	lines := bufio.NewScanner(f)
	lines.Buffer(make([]byte, 64<<10), 1<<20)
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
		if _, ok := t.file[name]; ok {
			continue
		}
		t.file[name] = file
		t.files[file] = true
		if _, ok := t.dir[file]; !ok {
			t.dir[file], t.lang[file] = src.dir, src.lang
		}
	}
	return lines.Err()
}

// text reads a help file. The caller passes only names that are in the topic
// index; the folder is the one that the tags file came from.
func (d *docs) text(t *topics, file string) (string, error) {
	path := filepath.Join(t.dir[file], file)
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
