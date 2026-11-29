#!/bin/sh
# vimframe unter Windows bauen (Git Bash).
set -e                # beim ersten Fehler abbrechen
cd "$(dirname "$0")"  # in den Ordner des Skripts
go build -tags production -trimpath -ldflags "-w -s -H windowsgui"
echo "Done: vimframe.exe"
