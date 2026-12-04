#!/bin/sh
# build-linux.sh: builds vimframe on Linux. The result is ./vimframe.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
# Hides the harmless "deprecated" warnings.
export CGO_CFLAGS="-O2 -g -Wno-deprecated-declarations"
# Change the path if Go is somewhere else.
. ./buildinfo.sh     # time and commit for Help > About vimframe
/usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s $BUILDINFO"
echo "Done: ./vimframe"
