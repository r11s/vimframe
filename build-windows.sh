#!/bin/sh
# build-windows.sh: builds vimframe.exe on Windows (run in Git Bash).
# Close VimFrame first, otherwise the exe cannot be written.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
. ./buildinfo.sh     # time and commit for Help > About VimFrame
go build -tags production -trimpath -ldflags "-w -s -H windowsgui $BUILDINFO"
echo "Done: vimframe.exe"

# --- The installer (installer/, a program of its own with its own module) ---
# Built after VimFrame; the result is moved next to vimframe.exe, where the
# installer looks for the program.
(cd installer && sh ./build-windows.sh)
mv -f installer/vimframe-installer.exe .
echo "Done: vimframe-installer.exe"
