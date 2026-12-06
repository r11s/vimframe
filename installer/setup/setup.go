// Package setup does the work of the installer of VimFrame: it finds the
// program, copies it, makes the entry in the menu and, if asked, the shortcut
// on the desktop, and takes it all away again.
//
// It does not know Wails, so it can be tested on its own (go test ./setup). The
// parts that differ between the systems are in shortcut_windows.go,
// shortcut_darwin.go and shortcut_other.go (Linux).
package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Options is what the installer brings along.
type Options struct {
	Icon []byte // PNG of the icon, for the entry in the menu (Linux)
}

// Record is what the installer remembers about an installation, so that it can
// take it away again, also from a folder of the user's own choice.
type Record struct {
	Program string `json:"program"`
	Menu    string `json:"menu,omitempty"`
	Desktop string `json:"desktop,omitempty"`
	Icon    string `json:"icon,omitempty"`
}

// Info is what the window shows at the start.
type Info struct {
	OS          string `json:"os"`
	ProgramName string `json:"programName"` // what is searched for next to the installer
	Source      string `json:"source"`      // full path of the program found, "" if none
	Folder      string `json:"folder"`      // the folder that is proposed
	Installed   string `json:"installed"`   // full path of an installation that exists, or ""
	Desktop     string `json:"desktop"`     // a shortcut on the desktop made earlier, or ""
}

// Step is one thing that was done. The window says it in words; Key says what
// it is, Path where.
type Step struct {
	Key  string `json:"key"`
	Path string `json:"path,omitempty"`
}

// Result is what Install and Remove report: the steps that were done, and the
// error that stopped them, if there was one.
type Result struct {
	OK     bool   `json:"ok"`
	Steps  []Step `json:"steps"`
	Error  string `json:"error,omitempty"`
	Target string `json:"target,omitempty"` // the installed program
}

// ProgramName is the name of the program of VimFrame on this system. On macOS
// it is the app bundle, a folder.
func ProgramName() string {
	return programName(runtime.GOOS)
}

func programName(goos string) string {
	switch goos {
	case "windows":
		return "vimframe.exe"
	case "darwin":
		return "vimframe.app"
	}
	return "vimframe"
}

// isProgram says whether path is the program: a file, on macOS a folder.
func isProgram(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir() == (runtime.GOOS == "darwin")
}

// ExeDir is the folder in which the installer stands. On macOS the installer is
// an app bundle itself, and the folder is the one that contains the bundle.
func ExeDir(exe string) string {
	return exeDir(exe, runtime.GOOS)
}

func exeDir(exe, goos string) string {
	dir := filepath.Dir(exe)
	if goos == "darwin" {
		const inside = ".app/Contents/MacOS"
		if i := strings.LastIndex(dir, inside); i >= 0 && i+len(inside) == len(dir) {
			return filepath.Dir(dir[:i+len(".app")])
		}
	}
	return dir
}

// FindSource looks for the program next to the installer. exe is the path of
// the installer. It returns "" if there is none.
func FindSource(exe string) string {
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	candidate := filepath.Join(ExeDir(exe), ProgramName())
	if isProgram(candidate) {
		return candidate
	}
	return ""
}

// DefaultFolder is where the program goes if the user does not choose another
// place. Everything is for the current user only, so no administrator is needed.
func DefaultFolder() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			return "", errors.New("LOCALAPPDATA is not set")
		}
		return filepath.Join(base, "Programs", "VimFrame"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Applications"), nil
	}
	return filepath.Join(home, ".local", "bin"), nil
}

// Target is where the program stands once it is installed in folder.
func Target(folder string) string {
	return filepath.Join(folder, ProgramName())
}

// recordPath is the file in which the installer remembers its work.
func recordPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "vimframe-installer", "install.json"), nil
}

func loadRecord() (Record, bool) {
	path, err := recordPath()
	if err != nil {
		return Record{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Record{}, false
	}
	var rec Record
	if json.Unmarshal(data, &rec) != nil || rec.Program == "" {
		return Record{}, false
	}
	return rec, true
}

func saveRecord(rec Record) error {
	path, err := recordPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Existing returns what an earlier installation left: the record, if the
// program is still where it says, or else a program in the default place.
func Existing() (Record, bool) {
	if rec, ok := loadRecord(); ok && exists(rec.Program) {
		return rec, true
	}
	if folder, err := DefaultFolder(); err == nil && isProgram(Target(folder)) {
		return Record{Program: Target(folder)}, true
	}
	return Record{}, false
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Describe puts together what the window shows at the start. exe is the path
// of the installer.
func Describe(exe string) (Info, error) {
	folder, err := DefaultFolder()
	if err != nil {
		return Info{}, err
	}
	info := Info{OS: runtime.GOOS, ProgramName: ProgramName(), Source: FindSource(exe), Folder: folder}
	if rec, ok := Existing(); ok {
		info.Installed = rec.Program
		info.Folder = filepath.Dir(rec.Program)
		if exists(rec.Desktop) {
			info.Desktop = rec.Desktop
		}
	}
	return info, nil
}

// Install copies the program from source into folder, makes the entry in the
// menu and, if desktop is true, the shortcut on the desktop. If the program is
// there already, it is replaced.
func Install(opt Options, source, folder string, desktop bool) Result {
	var res Result
	fail := func(err error) Result {
		res.Error = err.Error()
		return res
	}
	if !isProgram(source) {
		return fail(fmt.Errorf("this is not the program of VimFrame: %s", source))
	}
	if !filepath.IsAbs(folder) {
		return fail(errors.New("the folder must be given with its full path"))
	}
	target := Target(folder)
	res.Target = target
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fail(err)
	}

	if same(source, target) {
		res.Steps = append(res.Steps, Step{"alreadyThere", target})
	} else {
		if err := copyProgram(source, target); err != nil {
			return fail(err)
		}
		res.Steps = append(res.Steps, Step{"copied", target})
	}
	rec := Record{Program: target}
	// From here the record is saved even after an error, so that Remove finds
	// what is there.
	defer func() { _ = saveRecord(rec) }()

	menu, icon, err := platformMenu(target, opt)
	rec.Menu, rec.Icon = menu, icon
	if err != nil {
		return fail(err)
	}
	if menu != "" {
		res.Steps = append(res.Steps, Step{"menu", menu})
	}
	if desktop {
		link, err := platformDesktop(target, menu)
		rec.Desktop = link
		if err != nil {
			return fail(err)
		}
		res.Steps = append(res.Steps, Step{"desktop", link})
	} else if old, ok := loadRecord(); ok && old.Program == target {
		// Not asked for this time: an old shortcut stays as it is.
		rec.Desktop = old.Desktop
	}
	res.OK = true
	return res
}

// Remove takes away what Install made: the program, the entry in the menu, the
// icon and the shortcut on the desktop. The settings of VimFrame stay.
func Remove() Result {
	var res Result
	rec, ok := Existing()
	if !ok {
		res.Error = "nothing to remove"
		return res
	}
	var first error
	for _, item := range []struct{ key, path string }{
		{"removedDesktop", rec.Desktop}, {"removedMenu", rec.Menu},
		{"removedIcon", rec.Icon}, {"removedProgram", rec.Program},
	} {
		if item.path == "" || !exists(item.path) {
			continue
		}
		if err := os.RemoveAll(item.path); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		res.Steps = append(res.Steps, Step{item.key, item.path})
	}
	if first != nil {
		res.Error = first.Error()
		return res
	}
	// The folder of the program goes too, if it is the one the installer made.
	if dir := filepath.Dir(rec.Program); runtime.GOOS == "windows" && filepath.Base(dir) == "VimFrame" {
		_ = os.Remove(dir)
	}
	platformRefresh()
	if path, err := recordPath(); err == nil {
		_ = os.Remove(path)
	}
	res.OK = true
	return res
}

// Launch starts the installed program.
func Launch(program string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", program)
	} else {
		cmd = exec.Command(program)
	}
	hide(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// same says whether a and b are the same file.
func same(a, b string) bool {
	infoA, err := os.Stat(a)
	if err != nil {
		return false
	}
	infoB, err := os.Stat(b)
	return err == nil && os.SameFile(infoA, infoB)
}

// copyProgram puts the program at target, instead of what is there.
func copyProgram(source, target string) error {
	if info, err := os.Stat(source); err == nil && info.IsDir() {
		return copyBundle(source, target)
	}
	return copyFile(source, target)
}

// copyFile writes a temporary file beside the target and renames it, so that a
// program that is running (Linux, macOS) can be replaced, and a failed copy
// leaves the old file as it was.
func copyFile(source, target string) (err error) {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(target), ".vimframe-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	// Windows does not replace a program that is running; the message says so.
	return os.Rename(tmp.Name(), target)
}
