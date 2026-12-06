// server.go: the web server: pages of the help, jumping to a topic, suggestions
// while typing and the settings. It listens on 127.0.0.1 only and writes nothing
// but help.json.

package help

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// web holds the pages, scripts and the stylesheet inside the program.
//
//go:embed web
var web embed.FS

// page is the template of a help page.
var page = template.Must(template.ParseFS(web, "web/page.html"))

// words are the few texts of our own; the help itself is always as in Vim.
type words struct {
	Lang, Title, Search, Home, NoHelp, Similar string

	// settings page
	Settings, BackToHelp                                       string
	Background, Auto, Light, Dark, Language, FontSize, Leading string
	Fixed                                                      string
	HelpLanguage, AutoVim                                      string
	Preview, Save, Reset, Saved, StoredIn                      string
	Expired, NotSaved, Unreadable                              string
}

// The texts in English and German.
var languages = map[string]words{
	"en": {
		Lang: "en", Title: "Vim help", Search: "Topic, as with :help", Home: "Start page",
		NoHelp: "No help for", Similar: "Similar topics:",
		Settings: "Settings", BackToHelp: "Back to the help",
		Background: "Background", Auto: "Automatic", Light: "Light", Dark: "Dark",
		Language: "Language", FontSize: "Font size", Leading: "Line height", Fixed: "Fixed",
		HelpLanguage: "Help language", AutoVim: "Automatic (as in Vim)",
		Preview: "Preview", Save: "Save", Reset: "Reset", Saved: "Saved.", StoredIn: "Stored in",
		Expired:    "Not saved, the page was out of date. Please save again.",
		NotSaved:   "Not saved:",
		Unreadable: "The configuration file cannot be read, defaults apply:",
	},
	"de": {
		Lang: "de", Title: "Vim-Hilfe", Search: "Thema wie bei :help", Home: "Startseite",
		NoHelp: "Keine Hilfe zu", Similar: "Ähnliche Themen:",
		Settings: "Einstellungen", BackToHelp: "Zurück zur Hilfe",
		Background: "Hintergrund", Auto: "Automatisch", Light: "Hell", Dark: "Dunkel",
		Language: "Sprache", FontSize: "Schriftgrösse", Leading: "Zeilenabstand", Fixed: "Fest",
		HelpLanguage: "Sprache der Hilfe", AutoVim: "Automatisch (wie in Vim)",
		Preview: "Vorschau", Save: "Speichern", Reset: "Zurücksetzen", Saved: "Gespeichert.", StoredIn: "Gespeichert in",
		Expired:    "Nicht gespeichert, die Seite war veraltet. Bitte nochmals speichern.",
		NotSaved:   "Nicht gespeichert:",
		Unreadable: "Die Konfigurationsdatei ist nicht lesbar, es gilt die Voreinstellung:",
	},
}

// words returns the texts in the language of the settings. With "automatic" it
// is German if the browser's first language is German, otherwise English.
func (s *server) words(r *http.Request) words {
	if lang := s.current().Language; lang != "auto" {
		return languages[lang]
	}
	first, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	if strings.HasPrefix(strings.ToLower(first), "de") {
		return languages["de"]
	}
	return languages["en"]
}

// view is what the template web/page.html needs.
type view struct {
	Words    words
	Name     string        // name of the page in the title
	Body     template.HTML // the help
	Query    string
	Missing  bool // there is nothing for the input
	Similar  []link
	Focus    bool   // input field active right away
	BodyLang string // language of the help text if it is not English
	From     string // this page, for the way back from the settings

	// from the settings
	Theme, Version, SizeMode string
}

// link is a topic with its file and address, used for suggestions.
type link struct {
	Topic string `json:"topic"`
	File  string `json:"file"`
	Href  string `json:"href"`
}

// server answers all requests.
type server struct {
	docs   *docs
	info   func() (Info, error)
	config *store
	token  string          // secret of the settings page
	hosts  map[string]bool // accepted values of the Host header
}

// newServer puts the parts together; port is the port that is listened on.
func newServer(info func() (Info, error), config *store, port int) http.Handler {
	p := strconv.Itoa(port)
	return &server{docs: &docs{}, info: info, config: config, token: newToken(),
		hosts: map[string]bool{"127.0.0.1:" + p: true, "localhost:" + p: true}}
}

// ServeHTTP is the way in for every request: it sets the security headers, checks
// the host and the method and calls the part for the path.
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("Content-Security-Policy",
		"default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Cache-Control", "no-cache")

	// Only under our own address: a foreign site that lets its name point to
	// 127.0.0.1 cannot get at us this way.
	if !s.hosts[r.Host] {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodPost && r.URL.Path == "/settings" {
		s.saveSettings(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch path := r.URL.Path; path {
	case "/assets/style.css":
		s.asset(w, "web/style.css", "text/css; charset=utf-8")
	// The type is fixed here: Windows does not always know the right one for .js.
	case "/assets/search.js":
		s.asset(w, "web/search.js", "text/javascript; charset=utf-8")
	case "/assets/page.js":
		s.asset(w, "web/page.js", "text/javascript; charset=utf-8")
	case "/assets/settings.js":
		s.asset(w, "web/settings.js", "text/javascript; charset=utf-8")
	case "/settings":
		s.showSettings(w, r, http.StatusOK, "")
	case "/user.css":
		s.userCSS(w)
	default:
		// All other pages need the topic index.
		t, err := s.topics()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		switch path {
		case "/":
			s.file(w, r, t, t.file["help.txt"], true)
		case "/go":
			s.jump(w, r, t)
		case "/suggest":
			s.suggest(w, r, t)
		default:
			// Everything else is the name of a help file.
			s.file(w, r, t, strings.TrimPrefix(path, "/"), false)
		}
	}
}

// topics returns the topic index for the language of the help that is chosen in
// the settings.
func (s *server) topics() (*topics, error) {
	info, err := s.info()
	if err != nil {
		return nil, err
	}
	return s.docs.index(info, helpLanguages(s.current().HelpLanguage, info))
}

// helpLanguages is the order of the languages for the help texts. "auto" takes
// the option 'helplang' of Vim, as ":help" does; a language that Vim has no
// translation of is left out. English always comes last, see sources.
func helpLanguages(choice string, info Info) []string {
	switch choice {
	case "auto":
		var langs []string
		for _, lang := range strings.Split(info.HelpLang, ",") {
			lang = strings.TrimSpace(lang)
			if _, ok := info.Translations[lang]; ok || lang == "en" {
				langs = append(langs, lang)
			}
		}
		return langs
	case "en":
		return []string{"en"}
	}
	return []string{choice}
}

// asset serves a built-in file with the given content type.
func (s *server) asset(w http.ResponseWriter, name, kind string) {
	data, err := web.ReadFile(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", kind)
	_, _ = w.Write(data)
}

// file shows a help page. Only what is in the topic index is read. start: the
// start page, where the input field gets the focus.
func (s *server) file(w http.ResponseWriter, r *http.Request, t *topics, name string, start bool) {
	file := name
	if !t.files[file] {
		file += ".gz"
	}
	if !t.files[file] {
		http.NotFound(w, r)
		return
	}
	var body string
	if pageName(file) == "tags" {
		body = renderTags(t)
	} else {
		text, err := s.docs.text(t, file)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		body = render(parse(text), t, file)
	}
	s.show(w, http.StatusOK, view{
		Words:    s.words(r),
		Name:     pageName(file),
		From:     (&url.URL{Path: "/" + pageName(file)}).EscapedPath(),
		Body:     template.HTML(body), // both functions above escape all text
		Focus:    start,
		BodyLang: t.lang[file],
	})
}

// jump leads from an input to its topic, like ":help".
func (s *server) jump(w http.ResponseWriter, r *http.Request, t *topics) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if topic, ok := t.resolve(query); ok {
		address, _ := t.href(topic, "")
		http.Redirect(w, r, address, http.StatusSeeOther)
		return
	}
	// Nothing found: the start of the input may lead further.
	var similar []link
	for runes := []rune(query); len(runes) > 1 && len(runes) <= 200 && len(similar) == 0; {
		runes = runes[:len(runes)-1]
		similar = t.links(string(runes), 10)
	}
	s.show(w, http.StatusNotFound, view{
		Words: s.words(r), From: "/", Name: query, Query: query, Missing: true, Similar: similar, Focus: true,
	})
}

// links returns the best topics for the query as links, at most limit.
func (t *topics) links(query string, limit int) []link {
	list := []link{}
	for _, topic := range t.matches(query, limit) {
		address, _ := t.href(topic, "")
		list = append(list, link{topic, pageName(t.file[topic]), address})
	}
	return list
}

// suggest returns topics for what has been typed so far, as JSON.
func (s *server) suggest(w http.ResponseWriter, r *http.Request, t *topics) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(t.links(r.URL.Query().Get("q"), 15))
}

// show fills in the settings and writes a help page.
func (s *server) show(w http.ResponseWriter, status int, v view) {
	config := s.current()
	v.Theme, v.Version, v.SizeMode = config.Background, config.version(), config.sizeMode()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Fetch it again also when going back, the settings may be different.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = page.Execute(w, v)
}
