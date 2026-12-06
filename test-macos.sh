#!/bin/sh
# test-macos.sh: checks and tests VimFrame on macOS (go vet and go test). It sets
# the same minimum macOS version as build-macos.sh (macos-env.sh), so the linker
# does not print warnings about a newer macOS version. Run it with:
#
#   sh test-macos.sh
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
. ./macos-env.sh
go vet ./...
go test ./...
