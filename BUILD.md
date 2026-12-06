# Building VimFrame

Step by step for each system:
[Windows](https://r11s.github.io/vimframe/en/windows.html),
[Linux](https://r11s.github.io/vimframe/en/linux.html),
[macOS](https://r11s.github.io/vimframe/en/macos.html).

All systems need [Go](https://go.dev/dl/) 1.26 or newer (stable release) and
the console version of Vim. Node.js is not needed.

## Getting the source

    git clone https://github.com/r11s/vimframe.git
    cd vimframe

Or download the ZIP from GitHub, unpack it and change into the folder.

The first build downloads the required modules from the internet and checks
them against the checksums in `go.sum`. The result is in the same folder.

## Build scripts

One script for each system runs the build command shown below:

    ./build-windows.sh    # Windows, in Git Bash
    ./build-linux.sh      # Linux
    ./build-macos.sh      # macOS

`build-linux.sh` expects Go in `/usr/lib/go-1.26/bin` (change the path in the
script if yours is elsewhere) and hides the deprecation warnings that a newer
GTK causes in a library.

All three scripts source `buildinfo.sh`, which gives the linker the time of the
build and the commit (with a `+` if files were changed since). Help > About
VimFrame shows them after the version number. A plain `go build` works too; it
shows only the number.

Each script also builds the installer (see below) and moves it next to
VimFrame: `vimframe-installer.exe`, `vimframe-installer` or
`vimframe-installer.app`. A plain `go build` builds only VimFrame.

`build-macos.sh` builds for macOS 13 or newer. Setting that one version for
compiling and linking avoids the linker warning about a newer macOS version.

## Windows

Requirements: Windows 10 or 11,
[Vim for Windows](https://www.vim.org/download.php) with `vim.exe` (tested
with 9.2), Microsoft Edge WebView2 (already part of Windows 11). A C compiler
is not needed.

The commands work in PowerShell and in Git Bash:

    go build -tags production -trimpath -ldflags "-w -s -H windowsgui"
    ./vimframe.exe file.txt

Go cannot overwrite the exe while VimFrame is running. Close it first.

## Linux

Ubuntu 24.04 or newer:

    sudo apt update
    sudo apt install git golang-1.26-go build-essential pkg-config \
        libgtk-4-dev libwebkitgtk-6.0-dev vim-gtk3
    /usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s"
    ./vimframe file.txt

The small `vim` that Ubuntu preinstalls is not enough. With Go 1.26 or newer
already on the search path, plain `go build` works too.

To get VimFrame into the application menu, with its icon, use the installer
(see below).

## macOS

Install the Xcode Command Line Tools (`xcode-select --install`), Go and Vim
from Homebrew (`brew install vim`). The built-in Vim of macOS is not
recommended: with it a saved light color scheme was lost at the next start.

    go build -tags production -trimpath -ldflags "-w -s"
    ./vimframe file.txt

`./build-macos.sh` runs the same build and also makes `vimframe.app` (app
bundle with `Info.plist` and the icon as `.icns`, made from `icon/vimframe.png`
with `sips` and `iconutil`, signed ad hoc with `codesign`). Open it with
`open vimframe.app` or a double click. Started that way it gets a short `PATH`
without Homebrew, see below. The menu bar of macOS has only About, Hide and
Quit (`appmenu_darwin.go`).

## Installer

`installer/` is a program of its own, with its own Go module (`installer/go.mod`)
and its own build scripts. It does not contain VimFrame: it looks for
`vimframe.exe`, `vimframe` or `vimframe.app` next to itself, and asks for the
file if it is not there. Run it with a double click; it has a window and no
options:

- It copies VimFrame to a folder of the current user and needs no administrator
  rights: `%LocalAppData%\Programs\VimFrame` on Windows, `~/.local/bin` on
  Linux, `~/Applications` on macOS. You can choose another folder.
- It makes the entry in the Start menu (Windows) or the application menu with
  the icon (Linux), and asks whether to put a shortcut on the desktop.
- Run again, it finds the installation and offers to update or remove it.

After installing, the `vimframe` folder is no longer needed and can be deleted.
What VimFrame needs at runtime is Vim or Neovim, WebView2 (Windows) or GTK 4 and
WebKitGTK 6 (Linux).

The installer is built by the three root build scripts, or alone:

    cd installer
    ./build-windows.sh    # or build-linux.sh, build-macos.sh

The program in `installer/setup/` does the work and does not know Wails; it has
tests (`cd installer && go test ./setup`).

## Which Vim is used

1. Environment variable `VIMFRAME_VIM` (full path to Vim)
2. The path saved on the settings page (`vimPath` in `settings.json`), if the
   file is still there
3. Windows only: `Program Files\Vim`, then `Program Files (x86)\Vim`, highest
   version
4. macOS only: `/opt/homebrew/bin` and `/usr/local/bin`, before `PATH`, so the
   Vim of Homebrew wins over the one of the system (`homebrewVim` in
   `findvim.go`)
5. Search path (`PATH`)

The window title shows which Vim is used.

## Icon

The Windows icon is in `rsrc_windows_amd64.syso`. `go build` picks the file up
automatically. It was created from `icon/vimframe.ico` with `windres` (command
in `icon/vimframe.rc`).

On macOS the app bundle `vimframe.app` carries the icon (`build-macos.sh`). The
program also sets the Dock icon itself, from `icon/vimframe.png`
(`icon_darwin.go`), which is what a plain `./vimframe` uses. On Linux, GTK 4 has no way to do that. There the icon comes
from a launcher file, which the installer writes together with a copy of the
icon into `~/.local/share`.

## Release packages

`./release.sh` makes the file for a release on the system it runs on, because
the program is built on the system it is for: a zip with `vimframe.exe` on
Windows (in Git Bash), a `tar.gz` on Linux, a zip with `vimframe.app` on macOS.
Commit first: the script stops if files were changed since the last commit (or
use `--allow-dirty`).

    ./release.sh                 # build and pack
    ./release.sh --no-build      # pack what is already built

Each package holds the program, `LICENSE` and `THIRD-PARTY-LICENSES.md` (the
licenses of the libraries say that their text comes with the program), and the
installer. Next to it the script writes a `.sha256`
file with the SHA-256 checksum that `sha256sum -c` reads. The files are in
`dist/`, which is not part of the repository. Run the script on each system, then
attach the packages and the `.sha256` files to the release on GitHub.

## Colors and mouse

VimFrame starts Vim with `termguicolors` and `mouse=a`. If you don't want
that, put `set notermguicolors` or `set mouse=` in your vimrc.
