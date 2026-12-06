#!/bin/sh
# build-linux.sh: builds VimFrame on Linux. The result is ./vimframe.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
# Hides the harmless "deprecated" warnings.
export CGO_CFLAGS="-O2 -g -Wno-deprecated-declarations"
# Change the path if Go is somewhere else.
. ./buildinfo.sh     # time and commit for Help > About VimFrame
/usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s $BUILDINFO"
echo "Done: ./vimframe"

# --- The installer (installer/, a program of its own with its own module) ---
# Built after VimFrame; the result is moved next to vimframe, where the
# installer looks for the program.
(cd installer && sh ./build-linux.sh)
mv -f installer/vimframe-installer .
echo "Done: ./vimframe-installer"
