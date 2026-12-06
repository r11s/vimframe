#!/bin/sh
# build-windows.sh: builds vimframe.exe on Windows (run in Git Bash).
# Close VimFrame first, otherwise the exe cannot be written.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
. ./buildinfo.sh     # time and commit for Help > About VimFrame
go build -tags production -trimpath -ldflags "-w -s -H windowsgui $BUILDINFO"
echo "Done: vimframe.exe"
