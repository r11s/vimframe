# Building vimframe

The commands work in PowerShell and in Git Bash.

## Requirements

- Windows 10 or 11
- [Go](https://go.dev/dl/) 1.26 or newer, stable release
- [Vim for Windows](https://www.vim.org/download.php) with `vim.exe`
  (tested with 9.2)
- Microsoft Edge WebView2 (already part of Windows 11)

Node.js and a C compiler are not needed.

## Getting the source

    git clone https://github.com/r11s/vimframe.git
    cd vimframe

Or download the ZIP from GitHub, unpack it and change into the folder.

## Building

    go build -tags production -trimpath -ldflags "-w -s -H windowsgui"

The first time, Go downloads the required modules from the internet and checks
them against the checksums in `go.sum`. The result is `vimframe.exe` in the
same folder.

Go cannot overwrite the exe while vimframe is running. Close it first.

## Icon

The icon is in `rsrc_windows_amd64.syso`. `go build` picks the file up
automatically. It was created from `icon/vimframe.ico` with `windres` (command
in `icon/vimframe.rc`).

## Running

    ./vimframe.exe file.txt

vimframe looks for Vim in this order:

1. Environment variable `VIMFRAME_VIM` (full path to `vim.exe`)
2. `Program Files\Vim`, then `Program Files (x86)\Vim`, highest version
3. Search path (`PATH`)

The window title shows which `vim.exe` is used.

## Colors

vimframe starts Vim with `termguicolors`. If you don't want that, put
`set notermguicolors` in your vimrc.
