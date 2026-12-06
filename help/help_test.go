package help

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// helpFolder skips the test if there is no Vim with help on this computer. It
// asks Vim for $VIMRUNTIME, as vim/vimframe.vim does.
func helpFolder(t *testing.T) func() (Info, error) {
	t.Helper()
	program, err := exec.LookPath("vim")
	if err != nil {
		t.Skip("no vim in PATH")
	}
	answer := filepath.Join(t.TempDir(), "runtime")
	_ = exec.Command(program, "-N", "-u", "NONE", "-i", "NONE", "-n", "-es",
		"-c", "call writefile([$VIMRUNTIME], '"+answer+"')", "-c", "qa!").Run()
	data, err := os.ReadFile(answer)
	if err != nil {
		t.Skip(err)
	}
	dir := filepath.Join(strings.TrimSpace(string(data)), "doc")
	if _, err := os.Stat(filepath.Join(dir, "tags")); err != nil {
		t.Skip("no help in " + dir)
	}
	return func() (Info, error) { return Info{Dir: dir}, nil }
}

// get fetches an address with the given Host header ("" keeps the real one).
func get(t *testing.T, address, host string) (int, string) {
	t.Helper()
	request, err := http.NewRequest("GET", address, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		request.Host = host
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	if loc := response.Header.Get("Location"); loc != "" {
		return response.StatusCode, loc
	}
	return response.StatusCode, string(body)
}

func TestServer(t *testing.T) {
	config := filepath.Join(t.TempDir(), "sub", "help.json")
	s := New(helpFolder(t), config)
	defer s.Close()
	address, err := s.Address()
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := s.Address(); again != address {
		t.Errorf("second call gives %q, want %q", again, address)
	}

	if code, body := get(t, address, ""); code != 200 || !strings.Contains(body, "help.txt") {
		t.Errorf("start page: %d", code)
	}
	if code, loc := get(t, address+"go?q=:help", ""); code != 303 || !strings.Contains(loc, "#") {
		t.Errorf("/go: %d %q", code, loc)
	}
	if code, body := get(t, address+"suggest?q=nore", ""); code != 200 || !strings.Contains(body, "noremap") {
		t.Errorf("/suggest: %d %q", code, body)
	}
	if code, _ := get(t, address+"nonsense.txt", ""); code != 404 {
		t.Errorf("unknown file: %d", code)
	}
	if code, _ := get(t, address+"../../etc/passwd", ""); code == 200 {
		t.Errorf("path outside answered")
	}
	// A foreign Host header (DNS rebinding) is refused.
	if code, _ := get(t, address, "evil.example:80"); code != 403 {
		t.Errorf("foreign host: %d", code)
	}
	if code, _ := get(t, address+"user.css", ""); code != 200 {
		t.Errorf("user.css: %d", code)
	}
	// Saving needs the token of the settings page.
	port := strings.TrimSuffix(strings.TrimPrefix(address, "http://"), "/")
	post := func(form url.Values) int {
		request, _ := http.NewRequest("POST", address+"settings", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Host = port
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		return response.StatusCode
	}
	if code := post(url.Values{"background": {"dark"}, "token": {"wrong"}}); code != 403 {
		t.Errorf("wrong token: %d", code)
	}
}

func TestPortTakenAndClose(t *testing.T) {
	folder := helpFolder(t)
	// Take the fixed port, if it is free; otherwise someone else has it already.
	blocker, err := net.Listen("tcp", "127.0.0.1:8467")
	if err == nil {
		defer blocker.Close()
	}
	s := New(folder, "")
	address, err := s.Address()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(address, ":8467/") {
		t.Errorf("port 8467 is taken, but got %s", address)
	}
	if code, _ := get(t, address, ""); code != 200 {
		t.Errorf("fallback port: %d", code)
	}
	s.Close()
	if _, err := http.Get(address); err == nil {
		t.Errorf("server still answers after Close")
	}
}

func TestNoHelp(t *testing.T) {
	// Vim has not reported yet, or its folder has no help.
	s := New(func() (Info, error) { return Info{}, errors.New("not reported") }, "")
	if _, err := s.Address(); err == nil {
		t.Errorf("expected an error without a folder")
	}
	s = New(func() (Info, error) { return Info{Dir: t.TempDir()}, nil }, "")
	if _, err := s.Address(); err == nil {
		t.Errorf("expected an error without tags")
	}
	// A new try is possible.
	if _, err := s.Address(); err == nil {
		t.Errorf("expected an error again")
	}
}

func TestOldConfig(t *testing.T) {
	// A file of an earlier version: unknown keys are dropped, a background that
	// does not exist any more falls back to the default.
	path := filepath.Join(t.TempDir(), "help.json")
	old := `{"background":"sepia","backColor":"#ffffff","font":"Consolas","fontSize":18,"lineHeight":1.6}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := (&store{path: path}).load()
	if err != nil {
		t.Fatal(err)
	}
	if v.Background != "auto" || v.FontSize != 18 || v.LineHeight != 1.6 {
		t.Errorf("got %+v", v)
	}
}

func TestLanguage(t *testing.T) {
	config := filepath.Join(t.TempDir(), "help.json")
	s := New(helpFolder(t), config)
	defer s.Close()
	address, err := s.Address()
	if err != nil {
		t.Fatal(err)
	}
	page := func(acceptLanguage string) string {
		request, _ := http.NewRequest("GET", address, nil)
		request.Header.Set("Accept-Language", acceptLanguage)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return string(body)
	}
	// Automatic: the browser decides.
	if body := page("de-CH,de;q=0.9"); !strings.Contains(body, `lang="de"`) {
		t.Errorf("automatic with a German browser is not German")
	}
	if body := page("en-US"); !strings.Contains(body, `lang="en"`) {
		t.Errorf("automatic with an English browser is not English")
	}
	// A saved choice wins over the browser.
	if err := os.WriteFile(config, []byte(`{"language":"de"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if body := page("en-US"); !strings.Contains(body, `lang="de"`) {
		t.Errorf("saved German is not used")
	}
	// An unknown value counts as automatic.
	if err := os.WriteFile(config, []byte(`{"language":"fr"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if body := page("en-US"); !strings.Contains(body, `lang="en"`) {
		t.Errorf("unknown language is not automatic")
	}
}

// translation makes a small English help and a German one next to it.
func translation(t *testing.T) Info {
	t.Helper()
	write := func(path, text string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	en, de := filepath.Join(root, "doc"), filepath.Join(root, "pack", "de", "doc")
	write(filepath.Join(en, "tags"), "dd\tchange.txt\t/*dd*\nhelp.txt\thelp.txt\t/*help.txt*\nonly-english\thelp.txt\t/*only-english*\n")
	write(filepath.Join(en, "help.txt"), "*help.txt*\tENGLISHHELP *only-english*\n")
	write(filepath.Join(en, "change.txt"), "*dd*\tdelete a line\n")
	write(filepath.Join(de, "tags-de"), "!_TAG_FILE_ENCODING\tutf-8\t//\nhelp.txt\thelp.dex\t/*help.txt*\n")
	write(filepath.Join(de, "help.dex"), "*help.txt*\tDEUTSCHEHILFE\n")
	return Info{Dir: en, Translations: map[string][]string{"de": {de}}}
}

func TestTranslation(t *testing.T) {
	info := translation(t)
	config := filepath.Join(t.TempDir(), "help.json")
	set := func(choice, helplang string) {
		info.HelpLang = helplang
		if err := os.WriteFile(config, []byte(`{"helpLanguage":"`+choice+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := New(func() (Info, error) { return info, nil }, config)
	defer s.Close()
	set("auto", "")
	address, err := s.Address()
	if err != nil {
		t.Fatal(err)
	}
	has := func(path, want string) bool {
		code, body := get(t, address+path, "")
		return code == 200 && strings.Contains(body, want)
	}

	// Automatic with an empty 'helplang': English.
	if !has("", "ENGLISHHELP") {
		t.Errorf("auto without helplang is not English")
	}
	// Automatic follows 'helplang', and what is not translated stays English.
	set("auto", "de")
	if !has("", "DEUTSCHEHILFE") || has("", "ENGLISHHELP") {
		t.Errorf("auto with helplang=de is not German")
	}
	if !has("change.txt", "delete a line") {
		t.Errorf("untranslated page is not English")
	}
	if !has("help.dex", `lang="de"`) {
		t.Errorf("German page has no language mark")
	}
	if has("change.txt", `lang="de"`) {
		t.Errorf("English page is marked as German")
	}
	if !has("help.dex", "DEUTSCHEHILFE") {
		t.Errorf("German page is not under its own name")
	}
	// The topic that only English has leads to the English page.
	if code, loc := get(t, address+"go?q=only-english", ""); code != 303 || !strings.HasPrefix(loc, "/help.txt#") {
		t.Errorf("English-only topic: %d %q", code, loc)
	}
	// Topics of German lead to the German page.
	if code, loc := get(t, address+"go?q=help.txt", ""); code != 303 || !strings.HasPrefix(loc, "/help.dex") {
		t.Errorf("German topic: %d %q", code, loc)
	}
	// The saved choice decides, not 'helplang'.
	set("en", "de")
	if !has("", "ENGLISHHELP") {
		t.Errorf("choice English is not English")
	}
	set("de", "")
	if !has("", "DEUTSCHEHILFE") {
		t.Errorf("choice German is not German")
	}
	// 'helplang' with "en" first: English before German.
	set("auto", "en,de")
	if !has("", "ENGLISHHELP") {
		t.Errorf("helplang=en,de is not English")
	}
	// A language without translation is English, not an error.
	set("fr", "")
	if !has("", "ENGLISHHELP") {
		t.Errorf("missing translation is not English")
	}
	// The settings page offers the choice only with a translation.
	if !has("settings", `name="helpLanguage"`) || !has("settings", "Deutsch") {
		t.Errorf("settings page without the help language")
	}
	info.Translations = nil
	if has("settings", `name="helpLanguage"`) {
		t.Errorf("settings page offers a help language without translations")
	}
}

func TestHelpLanguageChoice(t *testing.T) {
	info := translation(t)
	config := filepath.Join(t.TempDir(), "help.json")
	s := New(func() (Info, error) { return info, nil }, config)
	defer s.Close()

	// Nothing saved: automatic, with the translation Vim has.
	got := s.Language()
	if got.Choice != "auto" || !reflect.DeepEqual(got.Options, []LanguageOption{{"de", "Deutsch"}}) {
		t.Errorf("start: %+v", got)
	}
	// The other settings of the help stay as they are.
	if err := os.WriteFile(config, []byte(`{"background":"dark","fontSize":18}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.SetLanguage("de"); err != nil {
		t.Fatal(err)
	}
	if got := s.Language(); got.Choice != "de" {
		t.Errorf("after saving: %+v", got)
	}
	saved, err := (&store{path: config}).load()
	if err != nil || saved.HelpLanguage != "de" || saved.Background != "dark" || saved.FontSize != 18 {
		t.Errorf("file: %+v, %v", saved, err)
	}
	// What is not a choice is refused and changes nothing.
	for _, bad := range []string{"", "DE", "german", "d", "../"} {
		if err := s.SetLanguage(bad); err == nil {
			t.Errorf("SetLanguage(%q) accepted", bad)
		}
	}
	if got := s.Language(); got.Choice != "de" {
		t.Errorf("after refused values: %+v", got)
	}
	// A choice that is not found any more stays in the list.
	if err := s.SetLanguage("fr"); err != nil {
		t.Fatal(err)
	}
	if got := s.Language(); got.Choice != "fr" || len(got.Options) != 2 || got.Options[0].Code != "de" || got.Options[1] != (LanguageOption{"fr", "Français"}) {
		t.Errorf("missing translation: %+v", got)
	}
	// Without translation the list is empty (never nil: it becomes JSON).
	info.Translations = nil
	if err := s.SetLanguage("auto"); err != nil {
		t.Fatal(err)
	}
	if got := s.Language(); got.Choice != "auto" || got.Options == nil || len(got.Options) != 0 {
		t.Errorf("without translation: %+v", got)
	}
	// Without a configuration folder nothing is saved, and that is reported.
	if err := New(func() (Info, error) { return info, nil }, "").SetLanguage("de"); err == nil {
		t.Errorf("saved without a configuration folder")
	}
}

func TestTranslationOutsideFiles(t *testing.T) {
	// Only files that a tags file names are served, nothing else in the folder.
	info := translation(t)
	secret := filepath.Join(info.Translations["de"][0], "secret.txt")
	if err := os.WriteFile(secret, []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(func() (Info, error) { return info, nil }, "")
	defer s.Close()
	address, err := s.Address()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"secret.txt", "tags-de", "..%2fsecret.txt", "%2e%2e/doc/tags"} {
		if code, body := get(t, address+path, ""); code == 200 && strings.Contains(body, "SECRET") {
			t.Errorf("%s served", path)
		}
	}
}

// The font size is automatic unless a size is chosen: then the stylesheet says
// nothing about the size and the page asks page.js to find it. A chosen size
// applies as it is, and "automatic" saves 0.
func TestFontSize(t *testing.T) {
	config := filepath.Join(t.TempDir(), "help.json")
	s := New(helpFolder(t), config)
	defer s.Close()
	address, err := s.Address()
	if err != nil {
		t.Fatal(err)
	}
	if _, css := get(t, address+"user.css", ""); strings.Contains(css, "--size") || !strings.Contains(css, "--leading") {
		t.Errorf("default stylesheet: %q", css)
	}
	if _, page := get(t, address, ""); !strings.Contains(page, `data-size="auto"`) {
		t.Errorf("default page is not automatic")
	}
	_, form := get(t, address+"settings", "")
	_, rest, _ := strings.Cut(form, `name="token" value="`)
	token, _, _ := strings.Cut(rest, `"`)
	if token == "" {
		t.Fatal("no token on the settings page")
	}
	port := strings.TrimSuffix(strings.TrimPrefix(address, "http://"), "/")
	post := func(values url.Values) int {
		values.Set("token", token)
		request, _ := http.NewRequest("POST", address+"settings", strings.NewReader(values.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Host = port
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		return response.StatusCode
	}
	base := url.Values{"background": {"auto"}, "language": {"auto"}, "helpLanguage": {"auto"}, "lineHeight": {"1.45"}}
	fixed := url.Values{"sizeMode": {"fixed"}, "fontSize": {"20"}}
	for k, v := range base {
		fixed[k] = v
	}
	if code := post(fixed); code != 303 {
		t.Fatalf("save fixed: %d", code)
	}
	if _, css := get(t, address+"user.css", ""); !strings.Contains(css, "--size: 20px") {
		t.Errorf("fixed stylesheet: %q", css)
	}
	if _, page := get(t, address, ""); !strings.Contains(page, `data-size="fixed"`) {
		t.Errorf("fixed page")
	}
	// The field is not used with "automatic", whatever it holds.
	auto := url.Values{"sizeMode": {"auto"}, "fontSize": {"20"}}
	for k, v := range base {
		auto[k] = v
	}
	if code := post(auto); code != 303 {
		t.Fatalf("save automatic: %d", code)
	}
	data, _ := os.ReadFile(config)
	if !strings.Contains(string(data), `"fontSize": 0`) && !strings.Contains(string(data), `"fontSize":0`) {
		t.Errorf("automatic is not saved as 0: %s", data)
	}
	// A size out of range falls back to automatic.
	if v := (settings{FontSize: 5}).checked(); v.FontSize != 0 {
		t.Errorf("size 5: %d", v.FontSize)
	}
	if v := (settings{FontSize: 28}).checked(); v.FontSize != 28 {
		t.Errorf("size 28: %d", v.FontSize)
	}
}
