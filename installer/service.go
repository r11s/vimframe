package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vimframe-installer/setup"
)

// InstallerService is what the page of the window calls. Its public methods
// can be called from JavaScript (frontend/app.js), by the name
// "main.InstallerService.<Method>". The work itself is in the package setup.
type InstallerService struct {
	opt setup.Options
	app *application.App
	win *application.WebviewWindow
}

// Info says what the window shows at the start: the program that was found next
// to the installer, the folder that is proposed, and an installation that is
// there already.
func (s *InstallerService) Info() (setup.Info, error) {
	exe, err := os.Executable()
	if err != nil {
		return setup.Info{}, err
	}
	return setup.Describe(exe)
}

// ChooseFolder shows the dialog of the system for a folder. The result is "" if
// the user cancels. It starts in start, or in the nearest folder above it that
// exists (the proposed folder may not exist yet).
func (s *InstallerService) ChooseFolder(start string) (string, error) {
	dialog := s.app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		AttachToWindow(s.win)
	if dir := existingFolder(start); dir != "" {
		dialog.SetDirectory(dir)
	}
	return chosen(dialog.PromptForSingleSelection())
}

// ChooseProgram shows the dialog of the system for the program of VimFrame, for
// the case that it is not next to the installer. On macOS the program is a
// folder (vimframe.app), which the dialog treats as a file. It starts in the
// folder of the program chosen so far (current), or else in the folder of the
// installer.
func (s *InstallerService) ChooseProgram(current string) (string, error) {
	dialog := s.app.Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AttachToWindow(s.win)
	start := ""
	if current != "" {
		start = filepath.Dir(current)
	} else if exe, err := os.Executable(); err == nil {
		start = setup.ExeDir(exe)
	}
	if dir := existingFolder(start); dir != "" {
		dialog.SetDirectory(dir)
	}
	return chosen(dialog.PromptForSingleSelection())
}

// Install puts the program in place. See setup.Install.
func (s *InstallerService) Install(source, folder string, desktop bool) setup.Result {
	return setup.Install(s.opt, source, folder, desktop)
}

// Remove takes the installation away. See setup.Remove.
func (s *InstallerService) Remove() setup.Result {
	return setup.Remove()
}

// Launch starts the installed program.
func (s *InstallerService) Launch(program string) error {
	return setup.Launch(program)
}

// Quit ends the installer.
func (s *InstallerService) Quit() {
	s.app.Quit()
}

// chosen turns the answer of a dialog into a path. An empty path means the user
// cancelled.
func chosen(path string, err error) (string, error) {
	if err != nil && strings.Contains(err.Error(), "cancelled by user") {
		return "", nil
	}
	return path, err
}

// existingFolder returns dir, or the nearest folder above it that exists, or "".
func existingFolder(dir string) string {
	for dir != "" {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
	return ""
}
