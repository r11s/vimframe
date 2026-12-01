#!/bin/sh
# build-windows.sh: builds vimframe.exe on Windows (run in Git Bash).
# Close vimframe first, otherwise the exe cannot be written.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
go build -tags production -trimpath -ldflags "-w -s -H windowsgui"
echo "Done: vimframe.exe"
