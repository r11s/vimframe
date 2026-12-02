package help

import (
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// vimProgram skips the test if there is no Vim with help on this computer.
func vimProgram(t *testing.T) func() (string, error) {
	t.Helper()
	program, err := exec.LookPath("vim")
	if err != nil {
		t.Skip("no vim in PATH")
	}
	if _, err := docFolder(program); err != nil {
		t.Skip(err)
	}
	return func() (string, error) { return program, nil }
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
	s := New(vimProgram(t), config)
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
	vim := vimProgram(t)
	// Take the fixed port, if it is free; otherwise someone else has it already.
	blocker, err := net.Listen("tcp", "127.0.0.1:8467")
	if err == nil {
		defer blocker.Close()
	}
	s := New(vim, "")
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

func TestNoVim(t *testing.T) {
	s := New(func() (string, error) { return filepath.Join(t.TempDir(), "no-vim"), nil }, "")
	if _, err := s.Address(); err == nil {
		t.Errorf("expected an error without Vim")
	}
	// A new try is possible.
	if _, err := s.Address(); err == nil {
		t.Errorf("expected an error again")
	}
}
