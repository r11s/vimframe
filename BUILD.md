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
    .\build-windows.ps1   # Windows, in PowerShell
    ./build-linux.sh      # Linux
    ./build-macos.sh      # macOS

`build-linux.sh` expects Go in `/usr/lib/go-1.26/bin` (change the path in the
script if yours is elsewhere) and hides the deprecation warnings that a newer
GTK causes in a library.

All three scripts source `buildinfo.sh`, which gives the linker the time of the
build and the commit (with a `+` if files were changed since). Help > About
VimFrame shows them after the version number. A plain `go build` works too; it
shows only the number.

`build-macos.sh` builds for macOS 13 or newer. Setting that one version for
compiling and linking avoids the linker warning about a newer macOS version. The
script first asks the system for its version (`sw_vers`) and stops with a clear
message if this Mac has an older macOS. That check and the version settings are in
`macos-env.sh`, which `test-macos.sh` uses too: `sh test-macos.sh` runs
`go vet ./...` and `go test ./...` with the same settings. A plain `go test ./...`
works as well, but prints the linker warnings.

## Windows

Requirements: Windows 10 or 11,
[Vim for Windows](https://www.vim.org/download.php) with `vim.exe` (tested
with 9.2), Microsoft Edge WebView2 (already part of Windows 11). A C compiler
is not needed.

The commands work in PowerShell and in Git Bash:

    go build -tags production -trimpath -ldflags "-w -s -H windowsgui"
    ./vimframe.exe file.txt

Go cannot overwrite the exe while VimFrame is running. Close it first.

To install it for the current user, run this in PowerShell in the `vimframe`
folder (see the Windows guide):

    .\install-windows.ps1

It asks for the folder (by default `%LocalAppData%\Programs\VimFrame`, no
administrator rights needed), copies `vimframe.exe`, makes the Start menu entry
and, if you want, a shortcut on the desktop. Run it again to update or remove.
Afterwards the `vimframe` folder is no longer needed.

## Linux

Ubuntu 24.04 or newer:

    sudo apt update
    sudo apt install git golang-1.26-go build-essential pkg-config \
        libgtk-4-dev libwebkitgtk-6.0-dev vim-gtk3
    /usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s"
    ./vimframe file.txt

The small `vim` that Ubuntu preinstalls is not enough. With Go 1.26 or newer
already on the search path, plain `go build` works too.

To install it for the current user, run this in the `vimframe` folder after the
build (see the Linux guide):

    sh install-linux.sh

It asks for the folder (by default `~/.local/bin`), copies `vimframe`, puts it
into the application menu with its icon and, if you want, a launcher on the
desktop. Run it again to update or remove. Afterwards the `vimframe` folder is no
longer needed.

## macOS

Install the Xcode Command Line Tools (`xcode-select --install`) and Go. The Vim
that comes with macOS is enough; a Vim from Homebrew is
optional, and VimFrame prefers it when it is installed.

    go build -tags production -trimpath -ldflags "-w -s"
    ./vimframe file.txt

`./build-macos.sh` runs the same build and also makes `vimframe.app` (app
bundle with `Info.plist` and the icon as `.icns`, made from `icon/vimframe.png`
with `sips` and `iconutil`, signed ad hoc with `codesign`). Open it with
`open vimframe.app` or a double click. Started that way it gets a short `PATH`
without Homebrew, see below. The menu bar of macOS has only About, Hide and
Quit (`appmenu_darwin.go`).

To install it for the current user, run this in the `vimframe` folder after the
build (see the macOS guide):

    sh install-macos.sh

It asks for the folder (by default `~/Applications`), copies `vimframe.app` and, if
you want, puts an alias on the desktop. Run it again to update or remove.
Afterwards the `vimframe` folder is no longer needed.

## After installing

Start VimFrame from the Start menu (Windows), the application menu (Linux) or
Launchpad and Spotlight (macOS), or with the shortcut on the desktop. The
`vimframe` folder (the clone) can then be deleted: `cd ..`, then
`Remove-Item -Recurse -Force vimframe` in PowerShell or `rm -rf vimframe`. To update or remove you need the source again: `git pull` in the folder, or clone it again if you deleted it.

## Removing

The install scripts also remove VimFrame: they find the installation and ask
Update, Remove or Cancel. Without the `vimframe` folder, download only the script
for your system; removing needs no build:

    irm https://raw.githubusercontent.com/r11s/vimframe/main/install-windows.ps1 -OutFile install-windows.ps1   # Windows, PowerShell
    curl -O https://raw.githubusercontent.com/r11s/vimframe/main/install-linux.sh                              # Linux
    curl -O https://raw.githubusercontent.com/r11s/vimframe/main/install-macos.sh                              # macOS

Then run it as shown in the guide of your system. The settings of VimFrame stay;
the guides say where they are.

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
from a launcher file, which `install-linux.sh` writes together with a copy of
the icon into `~/.local/share`.

## Release packages

`./release.sh` makes the file for a release on the system it runs on, because
the program is built on the system it is for: a zip with `vimframe.exe` on
Windows (in Git Bash), a `tar.gz` on Linux, a zip with `vimframe.app` on macOS.
Commit first: the script stops if files were changed since the last commit (or
use `--allow-dirty`).

    ./release.sh                 # build and pack
    ./release.sh --no-build      # pack what is already built

Each package holds the program, `LICENSE` and `THIRD-PARTY-LICENSES.md` (the
licenses of the libraries say that their text comes with the program), and on
the installation script of the system (`install-windows.ps1`, `install-linux.sh` with its icon, `install-macos.sh`). Next to it the script writes a `.sha256`
file with the SHA-256 checksum that `sha256sum -c` reads. The files are in
`dist/`, which is not part of the repository. Run the script on each system, then
attach the packages and the `.sha256` files to the release on GitHub.

## Colors and mouse

VimFrame starts Vim with `termguicolors` and `mouse=a`. If you don't want
that, put `set notermguicolors` or `set mouse=` in your vimrc.
