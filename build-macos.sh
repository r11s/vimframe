#!/bin/sh
# build-macos.sh: builds vimframe on macOS. The result is ./vimframe.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
# Same minimum version for compiling and linking, otherwise the linker warns.
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS="-O2 -g -mmacosx-version-min=13.0"
export CGO_LDFLAGS="-O2 -g -mmacosx-version-min=13.0"
. ./buildinfo.sh     # time and commit for Help > About vimframe
go build -tags production -trimpath -ldflags "-w -s $BUILDINFO"
echo "Done: ./vimframe"
