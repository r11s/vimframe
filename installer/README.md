# VimFrame installer

A small program with a window that puts VimFrame in place for the current user.
It is a program of its own with its own Go module; it does not contain VimFrame
and knows nothing about its source.

It looks for `vimframe.exe`, `vimframe` or `vimframe.app` next to itself (and asks
for the file if it is not there), then:

- copies it to a folder of the current user, without administrator rights
  (Windows `%LocalAppData%\Programs\VimFrame`, Linux `~/.local/bin`, macOS
  `~/Applications`; another folder can be chosen),
- makes the Start menu entry (Windows) or the application menu entry with the icon
  (Linux),
- asks whether to put a shortcut on the desktop,
- finds an existing installation when started again and offers to update or
  remove it.

## Build

    ./build-windows.sh    # Git Bash: vimframe-installer.exe
    ./build-linux.sh      # vimframe-installer
    ./build-macos.sh      # vimframe-installer.app

The build scripts in the folder above run these and move the result up, next to
VimFrame. Requirements are the same as for VimFrame (Go 1.26; on Linux also
GTK 4 and WebKitGTK 6 with their headers).

## Tests

    go test ./setup

`setup/` does the work and does not use Wails. The shortcut tests run on Linux;
the Windows and macOS parts need a test on those systems.
