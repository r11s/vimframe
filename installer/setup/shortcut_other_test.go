//go:build !windows && !darwin

package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecQuote(t *testing.T) {
	cases := map[string]string{
		"/home/u/.local/bin/vimframe":  `"/home/u/.local/bin/vimframe"`,
		"/home/u/my programs/vimframe": `"/home/u/my programs/vimframe"`,
		"/home/u/100%/vimframe":        `"/home/u/100%%/vimframe"`,
		`/home/u/$x/vimframe`:          `"/home/u/\\$x/vimframe"`,
	}
	for in, want := range cases {
		if got := execQuote(in); got != want {
			t.Errorf("execQuote(%q) = %s, want %s", in, got, want)
		}
	}
}

// isolate points everything the installer writes to a temporary folder, so that
// a test never touches the real menu or desktop.
func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DESKTOP_DIR", "")
	if err := os.MkdirAll(filepath.Join(home, "Desktop"), 0o755); err != nil {
		t.Fatal(err)
	}
	return home
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The whole way: install, install again, install without the desktop, remove.
// Only for Linux: Windows and macOS need PowerShell and the Finder, which a test
// does not have.
func TestInstallAndRemove(t *testing.T) {
	home := isolate(t)
	source := makeProgram(t, t.TempDir(), "program one")
	folder := filepath.Join(home, "my programs", "bin")
	opt := Options{Icon: []byte("PNG")}

	res := Install(opt, source, folder, true)
	if !res.OK {
		t.Fatalf("install failed: %+v", res)
	}
	target := Target(folder)
	if got := read(t, target); got != "program one" {
		t.Errorf("program = %q", got)
	}
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v", info.Mode())
	}
	launcher := filepath.Join(home, "data", "applications", launcherName)
	if !strings.Contains(read(t, launcher), `Exec="`+target+`" %F`) {
		t.Errorf("launcher does not start %s:\n%s", target, read(t, launcher))
	}
	if got := read(t, filepath.Join(home, "data", "icons", "hicolor", "256x256", "apps", "vimframe.png")); got != "PNG" {
		t.Errorf("icon = %q", got)
	}
	desktop := filepath.Join(home, "Desktop", "VimFrame.desktop")
	if info, err := os.Stat(desktop); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("desktop launcher: %v %v", info, err)
	}
	keys := []string{}
	for _, step := range res.Steps {
		keys = append(keys, step.Key)
	}
	if strings.Join(keys, ",") != "copied,menu,desktop" {
		t.Errorf("steps = %v", keys)
	}

	// The record finds the installation, also in a folder of the user's own.
	rec, ok := Existing()
	if !ok || rec.Program != target || rec.Desktop != desktop {
		t.Errorf("Existing = %+v %v", rec, ok)
	}
	info, err := Describe(filepath.Join(t.TempDir(), "vimframe-installer"))
	if err != nil || info.Installed != target || info.Folder != folder || info.Desktop != desktop || info.Source != "" {
		t.Errorf("Describe = %+v %v", info, err)
	}

	// Again with a new program, without the desktop: the program is replaced,
	// the shortcut that is there stays in the record.
	source = makeProgram(t, t.TempDir(), "program two")
	if res := Install(opt, source, folder, false); !res.OK {
		t.Fatalf("second install failed: %+v", res)
	}
	if got := read(t, target); got != "program two" {
		t.Errorf("program after the second install = %q", got)
	}
	if rec, _ := Existing(); rec.Desktop != desktop {
		t.Errorf("record lost the desktop: %+v", rec)
	}
	leftovers, _ := filepath.Glob(filepath.Join(folder, ".vimframe-*"))
	if len(leftovers) > 0 {
		t.Errorf("temporary files left: %v", leftovers)
	}

	if res := Remove(); !res.OK {
		t.Fatalf("remove failed: %+v", res)
	}
	for _, path := range []string{target, launcher, desktop} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s is still there", path)
		}
	}
	if _, ok := Existing(); ok {
		t.Error("Existing finds something after Remove")
	}
	if res := Remove(); res.OK || res.Error == "" {
		t.Errorf("a second Remove should say that there is nothing: %+v", res)
	}
}

func TestInstallSameFile(t *testing.T) {
	home := isolate(t)
	folder := filepath.Join(home, "bin")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	source := makeProgram(t, folder, "x")
	res := Install(Options{}, source, folder, false)
	if !res.OK || len(res.Steps) == 0 || res.Steps[0].Key != "alreadyThere" {
		t.Errorf("result = %+v", res)
	}
	if got := read(t, source); got != "x" {
		t.Errorf("program changed: %q", got)
	}
}
