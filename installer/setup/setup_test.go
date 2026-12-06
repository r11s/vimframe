package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExeDir(t *testing.T) {
	cases := []struct{ exe, goos, want string }{
		{"/home/u/build/vimframe-installer", "linux", "/home/u/build"},
		{"/Users/u/build/vimframe-installer.app/Contents/MacOS/vimframe-installer", "darwin", "/Users/u/build"},
		{"/Users/u/build/vimframe-installer", "darwin", "/Users/u/build"},
		// A folder that only happens to be called like this is not a bundle.
		{"/Users/u/x.app/Contents/MacOS/other/vimframe-installer", "darwin", "/Users/u/x.app/Contents/MacOS/other"},
	}
	for _, c := range cases {
		if got := exeDir(c.exe, c.goos); got != c.want {
			t.Errorf("exeDir(%q, %q) = %q, want %q", c.exe, c.goos, got, c.want)
		}
	}
}

func TestProgramName(t *testing.T) {
	for goos, want := range map[string]string{"windows": "vimframe.exe", "darwin": "vimframe.app", "linux": "vimframe", "freebsd": "vimframe"} {
		if got := programName(goos); got != want {
			t.Errorf("programName(%q) = %q, want %q", goos, got, want)
		}
	}
}

// makeProgram makes something that looks like the program in dir: a file, on
// macOS a folder.
func makeProgram(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, ProgramName())
	if runtime.GOOS == "darwin" {
		if err := os.MkdirAll(filepath.Join(path, "Contents", "MacOS"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "Contents", "MacOS", "vimframe"), []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFindSource(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "vimframe-installer")
	if got := FindSource(exe); got != "" {
		t.Errorf("found %q in an empty folder", got)
	}
	program := makeProgram(t, dir, "x")
	if got := FindSource(exe); got != program {
		t.Errorf("FindSource = %q, want %q", got, program)
	}
}

func TestInstallRefusesWrongInput(t *testing.T) {
	if res := Install(Options{}, filepath.Join(t.TempDir(), "nothing"), t.TempDir(), false); res.OK || res.Error == "" {
		t.Errorf("a missing program was accepted: %+v", res)
	}
	source := makeProgram(t, t.TempDir(), "x")
	if res := Install(Options{}, source, "relative/folder", false); res.OK || res.Error == "" {
		t.Errorf("a relative folder was accepted: %+v", res)
	}
}
