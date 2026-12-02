// topic.go: which topic an input means, by the same rules as ":help" in Vim
// (help.c of Vim: find_help_tags and help_heuristic). First the input is turned
// into a search pattern, then every topic that matches gets a score.

package help

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Inputs for which Vim knows its own spelling of the topic, mainly because "*"
// and "?" would be wildcards otherwise.
var exceptions = map[string]string{
	"*": "star", "g*": "gstar", "[*": "[star", "]*": "]star", ":*": ":star",
	"/*": "/star", `/\*`: `/\star`, `"*`: "quotestar", "**": "starstar", "cpo-*": "cpo-star",
	`/\(\)`: `/\(\)`, `/\%(\)`: `/\%(\)`, "?": "?", "??": "??", ":?": ":?", "?<CR>": "?<CR>",
	"g?": "g?", "g?g?": "g?g?", "g??": "g??", "-?": "-?", "q?": "q?", "v_g?": "v_g?",
	`/\?`: `/\?`, `/\z(\)`: `/\z(\)`, `\=`: `\=`, `:s\=`: `:s\=`, "[count]": "[count]",
	"[quotex]": "[quotex]", "[range]": "[range]", ":[range]": ":[range]",
	"[pattern]": "[pattern]", `\|`: `\bar`, `\%$`: `/\%$`, `s/\~`: `s/\~`, `s/\U`: `s/\U`,
	`s/\L`: `s/\L`, `s/\1`: `s/\1`, `s/\2`: `s/\2`, `s/\3`: `s/\3`, `s/\9`: `s/\9`,
}

// pattern turns the input into the regular expression with which Vim searches
// the topics.
func pattern(arg string) string {
	if literal, ok := exceptions[arg]; ok {
		return regexp.QuoteMeta(literal)
	}
	// Operators such as "expr-==?" are taken literally.
	if len(arg) > 5 && strings.EqualFold(arg[:5], "expr-") {
		if slices.Contains([]string{"!=?", "!~?", "<=?", "<?", "==?", "=~?", ">=?", ">?", "is?", "isnot?"}, arg[5:]) {
			return regexp.QuoteMeta(arg)
		}
	}
	// "\S" means the search pattern "/\S".
	if len(arg) >= 2 && arg[0] == '\\' && (len(arg) == 2 || strings.IndexByte("%_z@", arg[1]) >= 0) {
		return regexp.QuoteMeta(`/\` + arg[1:])
	}

	s := []rune(arg)
	// "('option'" means the option.
	if len(s) > 1 && s[0] == '(' && s[1] == '\'' {
		s = s[1:]
	}
	var out []string // one character or wildcard of the pattern each
	// last, literal and at: the end of out, adding plain text, looking ahead in s.
	last := func() string {
		if len(out) == 0 {
			return ""
		}
		return out[len(out)-1]
	}
	literal := func(text string) {
		for _, r := range text {
			out = append(out, regexp.QuoteMeta(string(r)))
		}
	}
	at := func(i int) rune {
		if i < len(s) {
			return s[i]
		}
		return 0
	}
loop:
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '|':
			literal("bar")
			continue
		case c == '"':
			literal("quote")
			continue
		case c == '*':
			out = append(out, ".*")
			continue
		case c == '?':
			out = append(out, ".")
			continue
		// "^x" and control characters become "CTRL-X", with "_" before and after.
		case c < ' ' || c == '^' && (isLetter(at(i+1)) || at(i+1) != 0 && strings.ContainsRune(`?@[\]^`, at(i+1))):
			if len(out) > 0 && last() != "_" && last() != `\\` {
				literal("_")
			}
			literal("CTRL-")
			if c < ' ' {
				literal(string(c + '@'))
			} else {
				i++
				literal(string(s[i]))
			}
			if at(i+1) != 0 && at(i+1) != '_' {
				literal("_")
			}
			continue
		}
		literal(string(c))
		// "abs({expr})" means "abs(".
		if c == '(' && (at(i+1) == '{' || at(i+1) == '[') {
			break loop
		}
		// Nothing counts after the second "'" of an option, nor after "}".
		if i > 0 && (c == '\'' && s[0] == '\'' || c == '}' && s[0] == '{') {
			break loop
		}
	}
	// `command` in backticks, also with a comma or full stop behind it.
	if len(out) > 2 && out[0] == "`" {
		end := len(out) - 1
		if out[end] == "," || out[end] == `\.` {
			end--
		}
		if out[end] == "`" {
			out = out[1:end]
		}
	}
	return strings.Join(out, "")
}

// isLetter reports whether r is an ASCII letter.
func isLetter(r rune) bool { return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }

// isAlnum reports whether b is an ASCII letter or digit.
func isAlnum(b byte) bool { return isLetter(rune(b)) || b >= '0' && b <= '9' }

// heuristic scores a match that starts at offset; smaller is better. wrongCase
// means the match only works when upper and lower case are ignored.
func heuristic(name string, offset int, wrongCase bool) int {
	letters := 0
	for i := 0; i < len(name); i++ {
		if isAlnum(name[i]) {
			letters++
		}
	}
	// A match inside a word or further back counts less.
	if offset > 0 && offset < len(name) && isAlnum(name[offset]) && isAlnum(name[offset-1]) {
		offset += 10000
	} else if offset > 2 {
		offset *= 200
	}
	if wrongCase {
		offset += 5000
	}
	// Features such as "+cmdline" are less wanted than the topics themselves.
	if len(name) > 1 && name[0] == '+' {
		offset += 100
	}
	return 100*letters + len(name) + offset
}

// matches returns the best topics for the input, at most limit.
func (t *topics) matches(arg string, limit int) []string {
	arg = strings.TrimSpace(arg)
	if arg == "" || !utf8.ValidString(arg) || len(arg) > 200 {
		return nil
	}
	source := pattern(arg)
	exact, err := regexp.Compile(source)
	if err != nil {
		return nil
	}
	loose := regexp.MustCompile("(?i)" + source)

	type hit struct {
		name  string
		score int
	}
	var hits []hit
	for _, name := range t.names {
		if found := exact.FindStringIndex(name); found != nil {
			hits = append(hits, hit{name, heuristic(name, found[0], false)})
		} else if found := loose.FindStringIndex(name); found != nil {
			hits = append(hits, hit{name, heuristic(name, found[0], true)})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(a.score, b.score), cmp.Compare(a.name, b.name))
	})
	// A topic with exactly this name always comes first.
	if _, ok := t.file[arg]; ok {
		if i := slices.IndexFunc(hits, func(h hit) bool { return h.name == arg }); i >= 0 {
			found := hits[i]
			hits = slices.Insert(slices.Delete(hits, i, i+1), 0, found)
		} else {
			hits = slices.Insert(hits, 0, hit{arg, 0})
		}
	}
	names := make([]string, 0, min(limit, len(hits)))
	for _, h := range hits[:min(limit, len(hits))] {
		names = append(names, h.name)
	}
	return names
}

// resolve returns the topic that ":help arg" would open.
func (t *topics) resolve(arg string) (string, bool) {
	if found := t.matches(arg, 1); len(found) > 0 {
		return found[0], true
	}
	return "", false
}
