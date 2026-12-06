#!/bin/sh
# build-windows.sh: builds the installer, installer/vimframe-installer.exe, on
# Windows (run in Git Bash). The build script in the folder above calls this one
# and moves the result up; you can also run it alone.
# Close the installer first, otherwise the exe cannot be written.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
go build -tags production -trimpath -ldflags "-w -s -H windowsgui" -o vimframe-installer.exe
echo "Done: installer/vimframe-installer.exe"
