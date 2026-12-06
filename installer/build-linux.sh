#!/bin/sh
# build-linux.sh: builds the installer, installer/vimframe-installer, on Linux.
# The build script in the folder above calls this one and moves the result up;
# you can also run it alone.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
# Hides the harmless "deprecated" warnings.
export CGO_CFLAGS="-O2 -g -Wno-deprecated-declarations"
# Change the path if Go is somewhere else.
/usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s" -o vimframe-installer
echo "Done: installer/vimframe-installer"
