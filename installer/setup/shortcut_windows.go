//go:build windows

package setup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// The shortcut is made with PowerShell, which is part of Windows. The paths
// come in through the environment, so that no quotes in them can do harm. The
// icon is the one in the program.
const shortcutScript = `$ErrorActionPreference = 'Stop'
$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:VF_LINK)
$s.TargetPath = $env:VF_TARGET
$s.WorkingDirectory = Split-Path -Parent $env:VF_TARGET
$s.IconLocation = $env:VF_TARGET + ',0'
$s.Description = 'VimFrame'
$s.Save()`

func makeShortcut(link, target string) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", shortcutScript)
	cmd.Env = append(os.Environ(), "VF_LINK="+link, "VF_TARGET="+target)
	hide(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("shortcut: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// shortcutIn makes VimFrame.lnk in a folder of Windows (the folder is asked
// from the system, because the desktop can be somewhere else, for example in
// OneDrive).
func shortcutIn(folder *windows.KNOWNFOLDERID, target string) (string, error) {
	dir, err := windows.KnownFolderPath(folder, 0)
	if err != nil {
		return "", err
	}
	link := filepath.Join(dir, "VimFrame.lnk")
	if err := makeShortcut(link, target); err != nil {
		return "", err
	}
	return link, nil
}

// platformMenu puts VimFrame into the Start menu.
func platformMenu(target string, _ Options) (menu, icon string, err error) {
	menu, err = shortcutIn(windows.FOLDERID_Programs, target)
	return menu, "", err
}

// platformDesktop makes the shortcut on the desktop.
func platformDesktop(target, _ string) (string, error) {
	return shortcutIn(windows.FOLDERID_Desktop, target)
}

func platformRefresh() {}
