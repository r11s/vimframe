//go:build !windows && !darwin

package setup

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The name of the launcher is the one that GTK on Wayland derives from the name
// of the program ("org.wails.vimframe"); the menu matches the window to the
// launcher by this name.
const launcherName = "org.wails.vimframe.desktop"

// dataHome is the folder for the data of the user (XDG_DATA_HOME).
func dataHome() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

// execQuote writes a path as the Exec line of a launcher wants it: in double
// quotes, with the special characters escaped (twice for the backslash, as the
// specification says).
func execQuote(path string) string {
	quoted := strings.NewReplacer(`\`, `\`+`\`, `"`, `\"`, "`", "\\`", "$", `\$`).Replace(path)
	quoted = strings.ReplaceAll(quoted, `\`, `\\`)
	return `"` + strings.ReplaceAll(quoted, "%", "%%") + `"`
}

// launcherText is the content of the launcher file.
func launcherText(target string) string {
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=VimFrame\n" +
		"Comment=Vim or Neovim in its own window, with a file tree and tabs\n" +
		"Exec=" + execQuote(target) + " %F\n" +
		"Icon=vimframe\n" +
		"Terminal=false\n" +
		"Categories=Utility;TextEditor;Development;\n" +
		"StartupWMClass=vimframe\n"
}

// platformMenu puts the icon and the launcher where the application menu looks.
func platformMenu(target string, opt Options) (menu, icon string, err error) {
	data, err := dataHome()
	if err != nil {
		return "", "", err
	}
	if len(opt.Icon) > 0 {
		icon = filepath.Join(data, "icons", "hicolor", "256x256", "apps", "vimframe.png")
		if err = os.MkdirAll(filepath.Dir(icon), 0o755); err != nil {
			return "", "", err
		}
		if err = os.WriteFile(icon, opt.Icon, 0o644); err != nil {
			return "", "", err
		}
	}
	menu = filepath.Join(data, "applications", launcherName)
	if err = os.MkdirAll(filepath.Dir(menu), 0o755); err != nil {
		return "", icon, err
	}
	if err = os.WriteFile(menu, []byte(launcherText(target)), 0o644); err != nil {
		return "", icon, err
	}
	platformRefresh()
	return menu, icon, nil
}

// desktopDir is the folder of the desktop: the one the system names, or Desktop
// in the home folder.
func desktopDir() (string, error) {
	if out, err := exec.Command("xdg-user-dir", "DESKTOP").Output(); err == nil {
		if dir := strings.TrimSpace(string(out)); dir != "" {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				return dir, nil
			}
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Desktop")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", errors.New("there is no folder for the desktop")
	}
	return dir, nil
}

// platformDesktop copies the launcher to the desktop. GNOME shows it as an icon
// only if it is marked as trusted, and starts it only if it can be executed.
func platformDesktop(target, _ string) (string, error) {
	dir, err := desktopDir()
	if err != nil {
		return "", err
	}
	link := filepath.Join(dir, "VimFrame.desktop")
	if err := os.WriteFile(link, []byte(launcherText(target)), 0o755); err != nil {
		return "", err
	}
	if err := os.Chmod(link, 0o755); err != nil {
		return "", err
	}
	// Not every system has gio; without it the icon asks once ("Allow Launching").
	_ = exec.Command("gio", "set", link, "metadata::trusted", "true").Run()
	return link, nil
}

// platformRefresh updates the caches of icons and launchers. Not every system
// has these tools.
func platformRefresh() {
	data, err := dataHome()
	if err != nil {
		return
	}
	_ = exec.Command("gtk-update-icon-cache", "-q", "-f", "-t", filepath.Join(data, "icons", "hicolor")).Run()
	_ = exec.Command("update-desktop-database", "-q", filepath.Join(data, "applications")).Run()
}
