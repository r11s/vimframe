// fonts.go: the fixed-width fonts installed on the computer. From TrueType and
// OpenType files only the few tables are read that name family, weight and
// character widths.
//
// Terms: a face is one style (for example Consolas Bold), a family all faces of
// one name. A collection (.ttc) is one file with several faces. A font file has a
// directory of tables, each with a four-letter tag such as "name" or "hmtx".

package help

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"
)

// face is one face in a file.
type face struct {
	path       string
	start      int64 // start of its table directory in the file
	collection bool  // the file holds several faces (.ttc)
	family     string
	weight     int
	italic     bool
	variable   bool // all weights in one face
}

// family is what can be chosen on the settings page.
type family struct {
	Name          string
	regular, bold *face // bold may be missing
}

// fontList searches the font folders and remembers the result.
type fontList struct {
	dirs []string

	mu     sync.Mutex
	byName map[string]*family // nil as long as nothing has been searched
	sorted []*family
}

// fontDirs are the places where the system expects fonts.
func fontDirs() []string {
	home, _ := os.UserHomeDir()
	var dirs []string
	add := func(base string, parts ...string) {
		if base != "" {
			dirs = append(dirs, filepath.Join(append([]string{base}, parts...)...))
		}
	}
	switch runtime.GOOS {
	case "windows":
		add(os.Getenv("WINDIR"), "Fonts")
		add(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts")
	case "darwin":
		add("/System/Library/Fonts")
		add("/Library/Fonts")
		add(home, "Library", "Fonts")
	default:
		add("/usr/share/fonts")
		add("/usr/local/share/fonts")
		add(home, ".local", "share", "fonts")
		add(home, ".fonts")
	}
	return dirs
}

// all searches anew, so that fonts installed just now appear.
func (l *fontList) all() []*family {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.scan()
	return l.sorted
}

// find returns the font with this name, or nil. Only this way does a file reach
// the browser; the server accepts no paths.
func (l *fontList) find(name string) *family {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.byName == nil {
		l.scan()
	}
	return l.byName[name]
}

// scan reads all font files and builds the list of families. The caller holds the
// lock.
func (l *fontList) scan() {
	faces := map[string][]*face{}
	for _, dir := range l.dirs {
		// What cannot be read is missing in the list.
		_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".ttf", ".otf", ".ttc", ".otc":
				for _, f := range monospaceFaces(path) {
					faces[f.family] = append(faces[f.family], f)
				}
			}
			return nil
		})
	}
	l.byName = map[string]*family{}
	l.sorted = nil
	for name, list := range faces {
		// nearest: the upright face closest to the wanted weight, but not lighter
		// than from. Weights: 400 normal, 700 bold.
		nearest := func(weight, from int) *face {
			var best *face
			distance := func(f *face) int { return max(f.weight-weight, weight-f.weight) }
			for _, f := range list {
				if !f.italic && f.weight >= from && (best == nil || distance(f) < distance(best)) {
					best = f
				}
			}
			return best
		}
		entry := &family{Name: name, regular: nearest(400, 0), bold: nearest(700, 600)}
		if entry.regular == nil {
			continue
		}
		if entry.bold == entry.regular {
			entry.bold = nil
		}
		l.byName[name] = entry
		l.sorted = append(l.sorted, entry)
	}
	slices.SortFunc(l.sorted, func(a, b *family) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
}

// sfnt is the table directory of one face ("sfnt" is the name of the format).
type sfnt struct {
	file    io.ReaderAt
	version uint32
	tables  []table
}

// table is one entry of the directory.
type table struct {
	tag            string
	offset, length uint32
}

// maxTable limits what is read, so a damaged file cannot use up the memory.
const maxTable = 64 << 20

// Numbers in font files are stored big-endian.
var be = binary.BigEndian

// readAt reads length bytes at offset, within the limit maxTable.
func readAt(file io.ReaderAt, offset int64, length int) ([]byte, error) {
	if length < 0 || length > maxTable {
		return nil, errors.New("font table too large")
	}
	data := make([]byte, length)
	if _, err := file.ReadAt(data, offset); err != nil {
		return nil, err
	}
	return data, nil
}

// openSfnt reads the table directory that starts at start.
func openSfnt(file io.ReaderAt, start int64) (*sfnt, error) {
	head, err := readAt(file, start, 12)
	if err != nil {
		return nil, err
	}
	s := &sfnt{file: file, version: be.Uint32(head)}
	switch s.version {
	case 0x00010000, 0x4F54544F /* OTTO */, 0x74727565 /* true */ :
	default:
		return nil, errors.New("not a font")
	}
	records, err := readAt(file, start+12, 16*int(be.Uint16(head[4:])))
	if err != nil {
		return nil, err
	}
	for r := records; len(r) >= 16; r = r[16:] {
		s.tables = append(s.tables, table{string(r[:4]), be.Uint32(r[8:]), be.Uint32(r[12:])})
	}
	return s, nil
}

// table reads a table, nil if it is missing.
func (s *sfnt) table(tag string) []byte {
	for _, t := range s.tables {
		if t.tag == tag {
			data, err := readAt(s.file, int64(t.offset), int(t.length))
			if err != nil {
				return nil
			}
			return data
		}
	}
	return nil
}

// faceStarts returns where in the file the faces start.
func faceStarts(file io.ReaderAt) (starts []int64, collection bool) {
	head, err := readAt(file, 0, 12)
	if err != nil {
		return nil, false
	}
	if string(head[:4]) != "ttcf" {
		return []int64{0}, false
	}
	count := min(be.Uint32(head[8:]), 256)
	offsets, err := readAt(file, 12, int(count)*4)
	if err != nil {
		return nil, false
	}
	for ; len(offsets) >= 4; offsets = offsets[4:] {
		starts = append(starts, int64(be.Uint32(offsets)))
	}
	return starts, true
}

// monospaceFaces returns the fixed-width faces of a file.
func monospaceFaces(path string) []*face {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	starts, collection := faceStarts(file)
	var found []*face
	for _, start := range starts {
		s, err := openSfnt(file, start)
		if err != nil || !monospace(s) {
			continue
		}
		name := familyName(s.table("name"))
		// Names starting with a dot are reserved for the system on macOS.
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		f := &face{path: path, start: start, collection: collection, family: name, weight: 400}
		// Weight and italic come from "OS/2", or else from "head".
		if os2 := s.table("OS/2"); len(os2) >= 64 {
			f.weight = int(be.Uint16(os2[4:]))
			f.italic = be.Uint16(os2[62:])&1 != 0
		} else if head := s.table("head"); len(head) >= 46 {
			style := be.Uint16(head[44:])
			if style&1 != 0 {
				f.weight = 700
			}
			f.italic = style&2 != 0
		}
		f.variable = hasWeightAxis(s.table("fvar"))
		found = append(found, f)
	}
	return found
}

// monospace checks that all visible ASCII characters and the space are there and
// equally wide. What the file itself says about this is not always right.
func monospace(s *sfnt) bool {
	glyph := charMap(s.table("cmap"))
	hhea, hmtx := s.table("hhea"), s.table("hmtx")
	if glyph == nil || len(hhea) < 36 {
		return false
	}
	count := min(int(be.Uint16(hhea[34:])), len(hmtx)/4)
	if count == 0 {
		return false
	}
	var width uint16
	for c := rune(' '); c <= '~'; c++ {
		g := glyph(c)
		if g <= 0 {
			return false
		}
		// After the last entry its width goes on applying.
		w := be.Uint16(hmtx[4*min(g, count-1):])
		if c == ' ' {
			width = w
		}
		if w != width || w == 0 {
			return false
		}
	}
	return true
}

// charMap returns a function that gives the glyph number of a character, 0 if it
// is missing. It returns nil if the font has no Unicode mapping.
func charMap(cmap []byte) func(rune) int {
	if len(cmap) < 4 {
		return nil
	}
	for i := range int(be.Uint16(cmap[2:])) {
		record := 4 + 8*i
		if record+8 > len(cmap) {
			break
		}
		platform, encoding := be.Uint16(cmap[record:]), be.Uint16(cmap[record+2:])
		if !(platform == 0 || platform == 3 && (encoding == 1 || encoding == 10)) {
			continue
		}
		offset := int(be.Uint32(cmap[record+4:]))
		if offset < 0 || offset+16 > len(cmap) {
			continue
		}
		sub := cmap[offset:]
		switch be.Uint16(sub) {
		case 4:
			return format4(sub)
		case 12:
			return format12(sub)
		}
	}
	return nil
}

// format4 is the common mapping for characters up to U+FFFF, in segments.
func format4(sub []byte) func(rune) int {
	n := int(be.Uint16(sub[6:])) // two bytes per segment
	at := func(i int) int {
		if i < 0 || i+2 > len(sub) {
			return 0
		}
		return int(be.Uint16(sub[i:]))
	}
	return func(c rune) int {
		for i := 0; i < n; i += 2 {
			end, start := at(14+i), at(16+n+i)
			if int(c) > end {
				continue
			}
			if int(c) < start {
				return 0
			}
			delta, where := at(16+2*n+i), 16+3*n+i
			offset := at(where)
			if offset == 0 {
				return (int(c) + delta) & 0xffff
			}
			g := at(where + offset + 2*(int(c)-start))
			if g != 0 {
				g = (g + delta) & 0xffff
			}
			return g
		}
		return 0
	}
}

// format12 is the mapping for all of Unicode, in groups of consecutive characters.
func format12(sub []byte) func(rune) int {
	groups := sub[16:]
	count := min(int(be.Uint32(sub[12:])), len(groups)/12)
	return func(c rune) int {
		for i := range count {
			g := groups[12*i:]
			start, end := be.Uint32(g), be.Uint32(g[4:])
			if uint32(c) >= start && uint32(c) <= end {
				return int(be.Uint32(g[8:]) + uint32(c) - start)
			}
		}
		return 0
	}
}

// familyName takes the name of the whole family (entry 16), otherwise that of the
// group (entry 1), preferably the English one.
func familyName(data []byte) string {
	if len(data) < 6 {
		return ""
	}
	strings16 := int(be.Uint16(data[4:]))
	// Every suitable name gets a score; the highest wins.
	best, rank := "", 0
	for i := range int(be.Uint16(data[2:])) {
		r := 6 + 12*i
		if r+12 > len(data) {
			break
		}
		platform, language := be.Uint16(data[r:]), be.Uint16(data[r+4:])
		id := be.Uint16(data[r+6:])
		from := strings16 + int(be.Uint16(data[r+10:]))
		to := from + int(be.Uint16(data[r+8:]))
		if id != 1 && id != 16 || to > len(data) {
			continue
		}
		score := 0
		var text string
		switch {
		case platform == 3: // Windows, UTF-16
			units := make([]uint16, (to-from)/2)
			for j := range units {
				units[j] = be.Uint16(data[from+2*j:])
			}
			text = string(utf16.Decode(units))
			score = 2
			if language == 0x409 {
				score = 3
			}
		case platform == 1 && language == 0: // Macintosh, English
			text = string(data[from:to])
			if strings.ContainsFunc(text, func(c rune) bool { return c > unicode.MaxASCII }) {
				continue
			}
			score = 1
		default:
			continue
		}
		if id == 16 {
			score += 10
		}
		text = strings.TrimSpace(text)
		if score > rank && text != "" && len(text) <= 200 && !strings.ContainsFunc(text, unicode.IsControl) {
			best, rank = text, score
		}
	}
	return best
}

// hasWeightAxis recognizes a variable font that can also be bold.
func hasWeightAxis(fvar []byte) bool {
	if len(fvar) < 16 {
		return false
	}
	first, count, size := int(be.Uint16(fvar[4:])), int(be.Uint16(fvar[8:])), int(be.Uint16(fvar[10:]))
	for i := range count {
		at := first + i*size
		if at < 0 || at+4 > len(fvar) {
			break
		}
		if string(fvar[at:at+4]) == "wght" {
			return true
		}
	}
	return false
}

// data is the face as a file of its own, as every browser can read it.
func (f *face) data() (data []byte, kind string, changed time.Time, err error) {
	file, err := os.Open(f.path)
	if err != nil {
		return nil, "", changed, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, "", changed, err
	}
	s, err := openSfnt(file, f.start)
	if err != nil {
		return nil, "", changed, err
	}
	kind = "font/ttf"
	if s.version == 0x4F54544F {
		kind = "font/otf"
	}
	if f.collection {
		data, err = s.standalone()
	} else {
		data, err = io.ReadAll(io.LimitReader(file, maxTable))
	}
	return data, kind, info.ModTime(), err
}

// standalone takes a face out of a collection: a new header and directory, then
// its tables.
func (s *sfnt) standalone() ([]byte, error) {
	// The collection's signature does not fit after this.
	tables := slices.DeleteFunc(slices.Clone(s.tables), func(t table) bool { return t.tag == "DSIG" })
	count := len(tables)
	// The header holds values for a binary search, based on powers of two.
	power, exponent := 1, 0
	for power*2 <= count {
		power, exponent = power*2, exponent+1
	}
	var head, body bytes.Buffer
	for _, v := range []any{s.version, uint16(count), uint16(power * 16), uint16(exponent), uint16((count - power) * 16)} {
		_ = binary.Write(&head, be, v)
	}
	offset := 12 + 16*count
	for _, t := range tables {
		data, err := readAt(s.file, int64(t.offset), int(t.length))
		if err != nil {
			return nil, err
		}
		// Tables are padded to four bytes; the checksum adds them up.
		data = append(data, make([]byte, (4-len(data)%4)%4)...)
		var sum uint32
		for i := 0; i < len(data); i += 4 {
			sum += be.Uint32(data[i:])
		}
		head.WriteString(t.tag)
		for _, v := range []uint32{sum, uint32(offset + body.Len()), t.length} {
			_ = binary.Write(&head, be, v)
		}
		body.Write(data)
		if body.Len() > maxTable {
			return nil, errors.New("font too large")
		}
	}
	return append(head.Bytes(), body.Bytes()...), nil
}
