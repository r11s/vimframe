// settings.go: the settings page (show and save), the stylesheet made from the
// settings (/user.css) and the chosen font for the browser (/font). Loading and
// saving help.json is in config.go.

package help

import (
	"bytes"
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
	Theme, Tone      string
	Version          string
	Backgrounds      []option
	Fonts, Leadings  []option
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
		log.Println("vimframe help:", err)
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
	t, err := s.help.index()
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
	words := wordsFor(r)
	config, err := s.config.load()
	if err != nil && problem == "" {
		problem = words.Unreadable + " " + err.Error()
	}
	v := settingsView{
		Words: words, Config: config, Theme: config.Background, Tone: config.tone(),
		Version: config.version(), MinSize: minSize, MaxSize: maxSize, Token: s.token,
		From: s.back(r.FormValue("from")), Path: s.config.path,
		Saved: r.Method == http.MethodGet && r.URL.Query().Has("saved"), Problem: problem,
	}
	labels := []string{words.Auto, words.Light, words.Dark, words.Sepia, words.Custom}
	for i, value := range backgrounds {
		v.Backgrounds = append(v.Backgrounds, option{value, labels[i], value == config.Background})
	}

	v.Fonts = []option{{"", words.Standard, config.Font == ""}}
	found := false
	for _, f := range s.fonts.all() {
		found = found || f.Name == config.Font
		v.Fonts = append(v.Fonts, option{f.Name, f.Name, f.Name == config.Font})
	}
	// A removed font stays chosen until another one is saved.
	if config.Font != "" && !found {
		v.Fonts = append(v.Fonts, option{config.Font, config.Font + " " + words.NotFound, true})
	}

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
		log.Println("vimframe help:", err)
	}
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
	words := wordsFor(r)
	if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("token")), []byte(s.token)) != 1 {
		// Mostly vimframe was restarted while the page was open.
		s.showSettings(w, r, http.StatusForbidden, words.Expired)
		return
	}
	v := defaults()
	if r.PostForm.Get("action") != "reset" {
		v.Background = r.PostForm.Get("background")
		v.BackColor = r.PostForm.Get("backColor")
		v.TextColor = r.PostForm.Get("textColor")
		v.Font = r.PostForm.Get("font")
		v.FontSize, _ = strconv.Atoi(r.PostForm.Get("fontSize"))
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

// userCSS makes a stylesheet from the settings. It follows after style.css.
func (s *server) userCSS(w http.ResponseWriter) {
	v := s.current()
	var css bytes.Buffer
	stack := ""
	if v.Font != "" {
		// The installed font is offered to the browser under the name
		// "help-font", with a second file for bold if there is one.
		if f := s.fonts.find(v.Font); f != nil {
			rule := func(weight, span string) {
				fmt.Fprintf(&css, "@font-face { font-family: \"help-font\"; font-display: block; font-weight: %s;\n"+
					"  src: url(\"/font?name=%s&weight=%s\"); }\n", span, url.QueryEscape(f.Name), weight)
			}
			switch {
			case f.bold != nil:
				rule("regular", "normal")
				rule("bold", "bold")
			case f.regular.variable:
				rule("regular", "100 900")
			default:
				rule("regular", "normal") // the browser makes bold itself
			}
			stack = "  --font: \"help-font\", ui-monospace, Consolas, Menlo, monospace;\n"
		}
	}
	fmt.Fprintf(&css, ":root {\n%s  --size: %dpx;\n  --leading: %s;\n}\n",
		stack, v.FontSize, strconv.FormatFloat(v.LineHeight, 'f', -1, 64))
	// Only on the screen, printing is on white.
	fmt.Fprintf(&css, "@media screen {\n  :root[data-theme=\"custom\"] { --bg: %s; --fg: %s; }\n}\n",
		v.BackColor, v.TextColor)
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(css.Bytes())
}

// font serves one of the installed fonts to our own page.
func (s *server) font(w http.ResponseWriter, r *http.Request) {
	f := s.fonts.find(r.URL.Query().Get("name"))
	if f == nil {
		http.NotFound(w, r)
		return
	}
	chosen := f.regular
	if r.URL.Query().Get("weight") == "bold" {
		chosen = f.bold
	}
	if chosen == nil {
		http.NotFound(w, r)
		return
	}
	data, kind, changed, err := chosen.data()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, "", changed, bytes.NewReader(data))
}
