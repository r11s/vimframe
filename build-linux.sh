#!/bin/sh
# vimframe unter Linux bauen.
set -e                # beim ersten Fehler abbrechen
cd "$(dirname "$0")"  # in den Ordner des Skripts
# Blendet die harmlosen deprecated-Warnungen aus.
export CGO_CFLAGS="-O2 -g -Wno-deprecated-declarations"
# Pfad anpassen, falls Go woanders liegt.
/usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s"
echo "Done: ./vimframe"
