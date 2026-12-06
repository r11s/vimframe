// settings.go: the settings page (show and save) and the stylesheet made from
// the settings (/user.css). Loading and saving help.json is in config.go.

package help

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// settingsPage is the template of the settings page.
var settingsPage = template.Must(template.ParseFS(web, "web/settings.html"))

// option is one entry of a selection list on the settings page.
type option struct {
	Value, Label string
	Selected     bool
}

// settingsView is what the template web/settings.html needs.
type settingsView struct {
	Words            words
	Config           settings
	Theme            string
	Version          string
	SizeMode         string // "auto" or "fixed"
	SizeValue        int    // the size in the field; with "auto" the one that was before
	Backgrounds      []option
	Leadings         []option
	Languages        []option
	HelpLanguages    []option // empty if Vim has no translation
	MinSize, MaxSize int
	Token            string // only this page knows it
	From             string // way back to the help
	Path             string // the file help.json
	Saved            bool
	Problem          string
}

// newToken makes the secret that a saving request must carry, new at every start.
func newToken() string { return rand.Text() }

// current reads the settings. An unreadable file does not stop the help.
func (s *server) current() settings {
	v, err := s.config.load()
	if err != nil {
		log.Println("VimFrame help:", err)
	}
	return v
}

// back accepts only pages of the help as way back, so that the link cannot be
// used to lead somewhere else.
func (s *server) back(from string) string {
	u, err := url.Parse(from)
	if err != nil || u.Scheme != "" || u.Host != "" || u.RawQuery != "" || !strings.HasPrefix(u.Path, "/") {
		return "/"
	}
	t, err := s.topics()
	if err != nil {
		return "/"
	}
	name := strings.TrimPrefix(u.Path, "/")
	if !t.files[name] && !t.files[name+".gz"] {
		return "/"
	}
	result := (&url.URL{Path: u.Path}).EscapedPath()
	if u.Fragment != "" {
		result += "#" + u.EscapedFragment()
	}
	return result
}

// showSettings writes the settings page; problem is a message to show, or "".
func (s *server) showSettings(w http.ResponseWriter, r *http.Request, status int, problem string) {
	words := s.words(r)
	config, err := s.config.load()
	if err != nil && problem == "" {
		problem = words.Unreadable + " " + err.Error()
	}
	v := settingsView{
		Words: words, Config: config, Theme: config.Background,
		Version: config.version(), SizeMode: config.sizeMode(), SizeValue: sizeValue(config),
		MinSize: minSize, MaxSize: maxSize, Token: s.token,
		From: s.back(r.FormValue("from")), Path: s.config.path,
		Saved: r.Method == http.MethodGet && r.URL.Query().Has("saved"), Problem: problem,
	}
	labels := []string{words.Auto, words.Light, words.Dark}
	for i, value := range backgrounds {
		v.Backgrounds = append(v.Backgrounds, option{value, labels[i], value == config.Background})
	}

	for i, value := range languageChoices {
		labels := []string{words.Auto, "Deutsch", "English"}
		v.Languages = append(v.Languages, option{value, labels[i], value == config.Language})
	}

	v.HelpLanguages = s.helpLanguageOptions(words, config.HelpLanguage)

	// The usual line heights, plus the one in help.json if it is another one.
	heights := []float64{1.2, 1.3, 1.45, 1.6, 1.8}
	if !slices.Contains(heights, config.LineHeight) {
		heights = append(heights, config.LineHeight)
		slices.Sort(heights)
	}
	for _, h := range heights {
		text := strconv.FormatFloat(h, 'f', -1, 64)
		v.Leadings = append(v.Leadings, option{text, text, h == config.LineHeight})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := settingsPage.Execute(w, v); err != nil {
		log.Println("VimFrame help:", err)
	}
}

// languageNames are the names of languages as they call themselves.
var languageNames = map[string]string{
	"en": "English", "de": "Deutsch", "fr": "Français", "it": "Italiano", "es": "Español",
	"pt": "Português", "nl": "Nederlands", "sv": "Svenska", "da": "Dansk", "nb": "Norsk",
	"fi": "Suomi", "pl": "Polski", "cs": "Čeština", "hu": "Magyar", "tr": "Türkçe",
	"ru": "Русский", "uk": "Українська", "ja": "日本語", "ko": "한국어", "zh": "中文",
}

// languageName is the name of a language as it calls itself, or its code.
func languageName(code string) string {
	if name := languageNames[code]; name != "" {
		return name
	}
	return code
}

// helpLanguageOptions lists the choices for the language of the help texts. It
// is empty if Vim has no translation, then the choice would change nothing.
func (s *server) helpLanguageOptions(words words, chosen string) []option {
	info, err := s.info()
	if err != nil || len(info.Translations) == 0 {
		return nil
	}
	codes := []string{"en"}
	for code := range info.Translations {
		codes = append(codes, code)
	}
	slices.Sort(codes[1:])
	if chosen != "auto" && !slices.Contains(codes, chosen) {
		codes = append(codes, chosen) // no longer found: stays chosen until changed
	}
	list := []option{{"auto", words.AutoVim, chosen == "auto"}}
	for _, code := range codes {
		list = append(list, option{code, languageName(code), code == chosen})
	}
	return list
}

// saveSettings saves only what comes from our own page: a foreign website can
// send to 127.0.0.1, but it does not know the token.
func (s *server) saveSettings(w http.ResponseWriter, r *http.Request) {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	words := s.words(r)
	if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("token")), []byte(s.token)) != 1 {
		// Mostly VimFrame was restarted while the page was open.
		s.showSettings(w, r, http.StatusForbidden, words.Expired)
		return
	}
	v := defaults()
	if r.PostForm.Get("action") != "reset" {
		v.Background = r.PostForm.Get("background")
		v.Language = r.PostForm.Get("language")
		v.HelpLanguage = r.PostForm.Get("helpLanguage")
		if r.PostForm.Get("sizeMode") == "fixed" {
			v.FontSize, _ = strconv.Atoi(r.PostForm.Get("fontSize"))
		}
		v.LineHeight, _ = strconv.ParseFloat(r.PostForm.Get("lineHeight"), 64)
	}
	if err := s.config.save(v); err != nil {
		s.showSettings(w, r, http.StatusInternalServerError, words.NotSaved+" "+err.Error())
		return
	}
	// Redirect after saving, so that reloading does not send the form again.
	query := url.Values{"saved": {"1"}, "from": {s.back(r.PostForm.Get("from"))}}
	http.Redirect(w, r, "/settings?"+query.Encode(), http.StatusSeeOther)
}

// sizeValue is the number for the field of the font size: the chosen size, or
// the usual one while the size is automatic.
func sizeValue(config settings) int {
	if config.FontSize == 0 {
		return 15
	}
	return config.FontSize
}

// userCSS makes a stylesheet from the settings. It follows after style.css.
// With the automatic size it leaves the size alone: page.js sets it.
func (s *server) userCSS(w http.ResponseWriter) {
	v := s.current()
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	leading := strconv.FormatFloat(v.LineHeight, 'f', -1, 64)
	if v.FontSize == 0 {
		fmt.Fprintf(w, ":root {\n  --leading: %s;\n}\n", leading)
		return
	}
	fmt.Fprintf(w, ":root {\n  --size: %dpx;\n  --leading: %s;\n}\n", v.FontSize, leading)
}
