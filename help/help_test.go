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
	"strings"
	"testing"
)

// helpFolder skips the test if there is no Vim with help on this computer. It
// asks Vim for $VIMRUNTIME, as vim/vimframe.vim does.
func helpFolder(t *testing.T) func() (string, error) {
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
	return func() (string, error) { return dir, nil }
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
	s := New(func() (string, error) { return "", errors.New("not reported") }, "")
	if _, err := s.Address(); err == nil {
		t.Errorf("expected an error without a folder")
	}
	s = New(func() (string, error) { return t.TempDir(), nil }, "")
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
