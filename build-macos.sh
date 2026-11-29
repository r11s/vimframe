#!/bin/sh
# vimframe unter macOS bauen.
set -e                # beim ersten Fehler abbrechen
cd "$(dirname "$0")"  # in den Ordner des Skripts
# Gleiche Mindestversion fürs Übersetzen und Binden, sonst warnt der Linker.
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS="-O2 -g -mmacosx-version-min=13.0"
export CGO_LDFLAGS="-O2 -g -mmacosx-version-min=13.0"
go build -tags production -trimpath -ldflags "-w -s"
echo "Done: ./vimframe"
