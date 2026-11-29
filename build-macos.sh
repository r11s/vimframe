#!/bin/sh
# vimframe unter macOS bauen.
set -e                # beim ersten Fehler abbrechen
cd "$(dirname "$0")"  # in den Ordner des Skripts
go build -tags production -trimpath -ldflags "-w -s"
echo "Done: ./vimframe"
