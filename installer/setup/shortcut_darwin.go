//go:build darwin

package setup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// platformMenu does nothing on macOS: the app in the Applications folder of the
// user is found by Launchpad and Spotlight.
func platformMenu(string, Options) (menu, icon string, err error) {
	return "", "", nil
}

// An alias made by the Finder: it keeps the icon of the app and works like the
// app itself. The Finder asks the user once to allow this.
const aliasScript = `on run argv
  tell application "Finder" to make new alias file to (POSIX file (item 1 of argv)) at desktop with properties {name:"VimFrame"}
end run`

// platformDesktop puts an alias to the app on the desktop. If the Finder does not
// do it, a symbolic link is made instead.
func platformDesktop(target, _ string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	link := filepath.Join(home, "Desktop", "VimFrame")
	if _, err := os.Lstat(link); err == nil {
		if err := os.RemoveAll(link); err != nil {
			return "", err
		}
	}
	out, err := exec.Command("osascript", "-e", aliasScript, target).CombinedOutput()
	if err == nil && exists(link) {
		return link, nil
	}
	if err := os.Symlink(target, link); err != nil {
		return "", fmt.Errorf("desktop: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return link, nil
}

func platformRefresh() {}
