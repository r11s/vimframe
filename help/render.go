// render.go: shows a help file of Vim as readable HTML. It is read by the same
// rules as in Vim (syntax/help.vim): *topic*, |link|, examples between > and <,
// headings. The lines stay as in the file, so that columns and drawings are
// right. See ":help help-writing".
//
// Two steps: parse turns the text into lines and pieces, render turns those into
// HTML.
//
// The browser can translate a page. What a translator should leave alone is
// marked: commands, keys and topics inside a sentence as <kbd>, examples and
// lines laid out by hand as a whole. Both carry translate="no". Inside a
// sentence the translator of Firefox only looks at the element, not at the
// attribute.

package help

import (
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const tabSpace = ' ' // blanks that come from a tab

// piece is a part of a line: kind "" (text), "link", "tag", "cmd", "opt", "key"
// or "quote".
type piece struct{ kind, text string }

// line: kind "", "meta", "title", "sub", "example", "code", "rule" or "line".
type line struct {
	kind   string
	pieces []piece
	tags   []string
	number string // chapter number before a heading
	keep   bool   // laid out by hand: not to be translated
}

// expand writes tabs as blanks; help files count on a width of 8.
func expand(text string) string {
	var out strings.Builder
	column := 0
	for _, r := range text {
		if r != '\t' {
			out.WriteRune(r)
			column++
			continue
		}
		width := 8 - column%8
		out.WriteString(strings.Repeat(string(tabSpace), width))
		column += width
	}
	return out.String()
}

// What is highlighted inside a line, in this order.
var kinds = []struct {
	name   string
	source string
	hidden int // this many characters (| * `) Vim does not show
}{
	{"link", `\|[^ \x{a0}"*|]+\|`, 2},
	{"tag", `\*[^ \x{a0}*|]+\*`, 2},
	{"cmd", "`[^` \\x{a0}](?:[^`]*[^` \\x{a0}])?`", 2},
	{"opt", `'(?:[a-z]{2,}|t_..)'`, 0},
	{"key", `CTRL-(?:SHIFT-)?(?:<[A-Za-z]+>|[^ \x{a0}])|<(?:[SCM]-.|[A-Za-z][A-Za-z0-9_-]*)>` +
		`|\{[-a-zA-Z0-9'"*+/:%#=\[\]<>.,]+\}|\[(?:count|range|line|offset|cmd|arg|N)\]`, 0},
	{"quote", `"[^"]{1,30}"`, 0},
}

// inline joins all kinds into one expression with one group per kind.
var inline = func() *regexp.Regexp {
	groups := make([]string, len(kinds))
	for i, kind := range kinds {
		groups[i] = "(" + kind.source + ")"
	}
	return regexp.MustCompile(strings.Join(groups, "|"))
}()

// linkIn finds a link inside another piece, but not after a backslash.
var linkIn = regexp.MustCompile(`(^|[^\\])` + kinds[0].source)

// gap is a place between two columns: two or more blanks.
var gap = regexp.MustCompile(`[ \x{a0}]{2,}|\x{a0}`)

// plainSpaces turns the marked blanks from tabs into normal ones.
func plainSpaces(text string) string { return strings.ReplaceAll(text, string(tabSpace), " ") }

// pieces splits a line. The | * ` that are left out come back as blanks before
// the next gap: so the columns stay.
func pieces(text string) []piece {
	var list []piece
	lost, from, search := 0, 0, 0
	quoted := 0 // up to here no quote starts, because of a link in quotes
	// plain adds the ordinary text up to "to" and puts the lost blanks back.
	plain := func(to int) {
		part := text[from:to]
		if lost > 0 {
			if at := gap.FindStringIndex(part); at != nil {
				part = part[:at[0]] + strings.Repeat(" ", lost) + part[at[0]:]
				lost = 0
			}
		}
		if part != "" {
			list = append(list, piece{"", plainSpaces(part)})
		}
	}
	for search < len(text) {
		match := inline.FindStringSubmatchIndex(text[search:])
		if match == nil {
			break
		}
		start, end := search+match[0], search+match[1]
		// Which group, that is which kind, has matched?
		kind := 0
		for match[2+2*kind] < 0 {
			kind++
		}
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		space := func(r rune) bool { return r == utf8.RuneError || r == ' ' || r == tabSpace }
		name := kinds[kind].name
		found := text[start:end]
		// Some matches do not count.
		skip := false
		switch name {
		case "link":
			// "\|" is not a link. A status line in a drawing, such as
			// |one.c=====|, is not one either; Vim makes the same exception.
			skip = before == '\\' || strings.Contains(found, "===")
		case "tag":
			// A topic stands on its own.
			skip = !(space(before) && space(after))
		case "quote":
			// A link inside quotes counts, the quotes do not. The closing quote
			// must not start a new quote.
			if start >= quoted && linkIn.MatchString(found) {
				quoted = end
			}
			skip = start < quoted
		}
		if skip {
			search = start + 1
			continue
		}
		plain(start)
		hidden := kinds[kind].hidden
		if hidden > 0 {
			found = found[1 : len(found)-1]
		}
		list = append(list, piece{name, plainSpaces(found)})
		lost += hidden
		from, search = end, end
	}
	plain(len(text))
	return list
}

// Patterns for whole lines.
var (
	tagWord  = regexp.MustCompile(`^\*([^ \t*|]+)\*$`)
	modeline = regexp.MustCompile(`(^|[ \t])vim:.*(ft|filetype)=help.*$|^[ \t]*vim:.*:[ \t]*$`)
	starts   = regexp.MustCompile(`(^| )>[a-z0-9]*$`) // >, >vim, >vim9 and so on
	rule     = regexp.MustCompile(`^={5,}$`)
	thinRule = regexp.MustCompile(`^-{5,}$`)
	subTitle = regexp.MustCompile(`^[A-Z][A-Z0-9 .,()'_-]{2,}(?:[ \t]+\*|$)`)
	chapter  = regexp.MustCompile(`^\d+\.\d+$`)
	blanks   = regexp.MustCompile(`[ \t]+`)
)

// What shows how a line is laid out.
var (
	word      = regexp.MustCompile(`\p{L}{2}`)
	linkFirst = regexp.MustCompile("^(?:" + kinds[0].source + ")")
)

// laidOut tells that the places of the characters matter in a line: columns,
// drawings and the syntax of a command. A translator would break them. This is
// a guess, help files do not say it.
func laidOut(current string) bool {
	_, text := splitTags(current)
	if text == "" {
		return false
	}
	// No word at all, or the syntax of a command at the left border.
	if !word.MatchString(text) || strings.HasPrefix(current, ":") {
		return true
	}
	// A row of a box. A line that starts with a link is not one, except for a
	// status line such as |one.c=====|.
	first, last := text[0], text[len(text)-1]
	if (last == '|' || last == '+') && (first == '+' ||
		first == '|' && (!linkFirst.MatchString(text) || strings.Contains(text, "==="))) {
		return true
	}
	// Columns: more than one blank. Two blanks or one tab at the end of a
	// sentence are normal in help files.
	for _, at := range blanks.FindAllStringIndex(text, -1) {
		switch text[at[0]:at[1]] {
		case " ":
			continue
		case "  ", "\t":
			before := strings.TrimRight(text[:at[0]], "\"')]|*`")
			if before != "" && strings.ContainsRune(".!?:", rune(before[len(before)-1])) {
				continue
			}
		}
		return true
	}
	return false
}

// splitTags separates the topics *xxx* (with a blank or the border before and
// after them) from the rest of the line.
func splitTags(text string) (tags []string, rest string) {
	var kept strings.Builder
	from := 0
	for i := 0; i <= len(text); i++ {
		if i < len(text) && text[i] != ' ' && text[i] != '\t' {
			continue
		}
		if m := tagWord.FindStringSubmatch(text[from:i]); m != nil {
			tags = append(tags, m[1])
		} else {
			kept.WriteString(text[from:i])
		}
		if i < len(text) {
			kept.WriteByte(text[i])
		}
		from = i + 1
	}
	return tags, strings.TrimSpace(kept.String())
}

// parse turns the text of the file into a list of lines.
func parse(text string) []line {
	var lines []line
	code := false
	title := false       // after ===: the next line with text is the heading
	var waiting []string // topics waiting for the next line with text
	// Empty lines at the end of an example do not belong to it any more.
	endCode := func() {
		code = false
		for i := len(lines) - 1; i >= 0 && lines[i].kind == "code" && len(lines[i].pieces) == 0; i-- {
			lines[i].kind = ""
		}
	}

	source := strings.Split(text, "\n")
	if source[len(source)-1] == "" {
		source = source[:len(source)-1]
	}
	// Each line goes through these steps: inside an example, modeline, rules,
	// start of an example, topics and heading, ordinary line.
	for i, current := range source {
		current = strings.TrimSuffix(current, "\r")
		// An example goes on as long as lines are empty or indented. "<" at the
		// start of a line ends it too.
		if code {
			if current == "" || current[0] == ' ' || current[0] == '\t' {
				l := line{kind: "code"}
				if current != "" {
					l.pieces = []piece{{"", plainSpaces(expand(current))}}
				}
				lines = append(lines, l)
				continue
			}
			endCode()
			if current[0] == '<' {
				current = current[1:]
				if strings.TrimSpace(current) == "" {
					continue
				}
			}
		}

		// Do not show the line with the settings for Vim itself.
		if at := modeline.FindStringIndex(current); at != nil {
			current = strings.TrimRight(current[:at[0]], " \t")
			if current == "" {
				continue
			}
		}
		if rule.MatchString(current) {
			lines = append(lines, line{kind: "rule"})
			title = true
			continue
		}
		if thinRule.MatchString(current) {
			lines = append(lines, line{kind: "line"})
			continue
		}
		begins := false
		if at := starts.FindStringIndex(current); at != nil {
			begins = true
			current = strings.TrimRight(current[:at[0]], " \t")
		}

		tags, rest := splitTags(current)
		if title && strings.TrimSpace(current) != "" {
			if len(tags) > 0 && rest == "" {
				waiting = append(waiting, tags...)
				code = code || begins
				continue
			}
			title = false
			heading := blanks.ReplaceAllString(rest, " ")
			if !begins && current[0] != ' ' && current[0] != '\t' && !strings.HasSuffix(current, "~") &&
				utf8.RuneCountInString(heading) <= 70 {
				l := line{kind: "title", pieces: pieces(heading), tags: append(waiting, tags...)}
				// Chapter numbers such as *04.1* go before the heading.
				if at := slices.IndexFunc(tags, chapter.MatchString); at >= 0 {
					l.number = tags[at]
				}
				lines = append(lines, l)
				waiting = nil
				continue
			}
		}

		kind := ""
		switch {
		case i == 0:
			kind = "meta"
		case strings.HasSuffix(current, "~"):
			kind = "example"
			current = strings.TrimRight(current[:len(current)-1], " \t")
		case subTitle.MatchString(current):
			kind = "sub"
		}
		// " `" at the end marks a drawing.
		drawing := strings.HasSuffix(current, " `")
		current = strings.TrimSuffix(current, " `")
		// A line that only starts an example is left out.
		if current != "" || !begins {
			l := line{kind: kind, pieces: pieces(expand(current)), tags: tags}
			l.keep = drawing || laidOut(current)
			if strings.TrimSpace(current) != "" {
				l.tags = append(waiting, tags...)
				waiting = nil
			}
			lines = append(lines, l)
		}
		code = code || begins
	}
	if code {
		endCode()
	}
	return lines
}

// fragment is the topic as jump target in an address.
func fragment(topic string) string { return (&url.URL{Fragment: topic}).EscapedFragment() }

// pageName is the name of the page of a file in the address.
func pageName(file string) string { return strings.TrimSuffix(file, ".gz") }

// href is the address of a topic, seen from the page of the file here. It is
// false if there is no such topic.
func (t *topics) href(topic, here string) (string, bool) {
	file, ok := t.file[topic]
	if !ok {
		return "", false
	}
	page := "/" + url.PathEscape(pageName(file))
	switch {
	// Named like the file, or the list of all topics (help-tags): to the top.
	case topic == pageName(file), pageName(file) == "tags":
		return page, true
	case file == here:
		return "#" + fragment(topic), true
	}
	return page + "#" + fragment(topic), true
}

// renderTags is the list of all topics, which Vim shows with ":help help-tags".
func renderTags(t *topics) string {
	var out strings.Builder
	for _, topic := range t.names {
		address, _ := t.href(topic, "tags")
		out.WriteString(`<div class="l" translate="no"><a href="` + html.EscapeString(address) + `">` +
			html.EscapeString(topic) + `</a>  <span class="tag">` + html.EscapeString(pageName(t.file[topic])) +
			"</span></div>\n")
	}
	return out.String()
}

// render builds the HTML of the page of a file from its lines. All text is
// escaped here.
func render(lines []line, t *topics, file string) string {
	var out strings.Builder
	seen := map[string]bool{}
	// kbd writes text that a translator must not change.
	kbd := func(class, text string) {
		out.WriteString("<kbd")
		if class != "" {
			out.WriteString(` class="` + class + `"`)
		}
		out.WriteString(` translate="no">` + text + `</kbd>`)
	}
	// fill writes the pieces of one line.
	fill := func(parts []piece) {
		for _, p := range parts {
			text := html.EscapeString(p.text)
			switch p.kind {
			case "":
				out.WriteString(text)
			case "link", "opt":
				// As in Vim, the name of an option also leads to its description. A link
				// without topic searches for it.
				address, ok := t.href(p.text, file)
				if !ok && p.kind == "link" {
					address, ok = "/go?q="+url.QueryEscape(p.text), true
				}
				if ok {
					out.WriteString(`<a href="` + html.EscapeString(address) + `">`)
					kbd("", text)
					out.WriteString(`</a>`)
				} else {
					kbd("", text)
				}
			default:
				class := p.kind
				if class == "quote" {
					class = "cmd"
				}
				kbd(class, text)
			}
		}
	}
	// box opens or closes the box around consecutive example lines.
	code := false
	box := func(open bool) {
		if open != code {
			if open {
				out.WriteString(`<div class="code" translate="no">`)
			} else {
				out.WriteString("</div>\n")
			}
			code = open
		}
	}
	for _, l := range lines {
		box(l.kind == "code")
		element, class := "div", "l"
		switch l.kind {
		case "rule":
			element, class = "hr", ""
		case "line":
			element, class = "hr", "thin"
		case "title":
			element, class = "h2", ""
		case "", "code":
		default:
			class = "l " + l.kind
		}
		out.WriteString("<" + element)
		if class != "" {
			out.WriteString(` class="` + class + `"`)
		}
		if l.keep {
			out.WriteString(` translate="no"`)
		}
		out.WriteString(">")
		// Jump targets: every topic only once.
		for _, tag := range l.tags {
			if !seen[tag] {
				seen[tag] = true
				out.WriteString(`<span class="a" id="` + html.EscapeString(tag) + `"></span>`)
			}
		}
		if element == "hr" {
			out.WriteString("\n")
			continue
		}
		if l.number != "" {
			out.WriteString(`<span class="nr">` + html.EscapeString(l.number) + `</span>`)
		}
		fill(l.pieces)
		out.WriteString("</" + element + ">\n")
	}
	box(false)
	return out.String()
}
