#!/bin/sh
# release.sh: makes the file for a release of VimFrame on this system, and the
# SHA-256 checksum of that file. It runs on each system for itself, because the
# program is built on the system it is for (Windows in Git Bash, Linux, macOS):
#
#   ./release.sh                 build and pack
#   ./release.sh --no-build      pack the program that is already built
#   ./release.sh --allow-dirty   also when files were changed since the last commit
#
# The files are made in dist/ (not in the repository):
#
#   vimframe-<version>-windows-amd64.zip     vimframe.exe, install-windows.ps1, the two texts
#   vimframe-<version>-linux-amd64.tar.gz    vimframe, install-linux.sh, its icon, the two texts
#   vimframe-<version>-macos-arm64.zip       vimframe.app, install-macos.sh, the two texts
#   <the same name>.sha256                   the checksum, "sha256sum -c" reads it
#
# LICENSE and THIRD-PARTY-LICENSES.md are in every package: the licenses of the
# libraries in the program (MIT, BSD) say that their text must come with it.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder

build=yes
dirty=no
for arg in "$@"; do
  case "$arg" in
    --no-build) build=no ;;
    --allow-dirty) dirty=yes ;;
    *) echo "Unknown option: $arg" >&2; exit 1 ;;
  esac
done

# Which system and which processor.
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) system=windows ;;
  Linux) system=linux ;;
  Darwin) system=macos ;;
  *) echo "Unknown system: $(uname -s)" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64|AMD64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) arch=$(uname -m) ;;
esac

version=$(sed -n 's/^const version = "\(.*\)"/\1/p' version.go)
if [ -z "$version" ]; then
  echo "No version found in version.go." >&2
  exit 1
fi

# A release should come from a commit, so that the build can be found again.
if [ "$dirty" = no ] && [ -n "$(git status --porcelain --untracked-files=no 2>/dev/null)" ]; then
  echo "Files were changed since the last commit. Commit them first," >&2
  echo "or use --allow-dirty." >&2
  exit 1
fi

if [ "$build" = yes ]; then
  "./build-$system.sh"
fi

# The program that the build script made.
case "$system" in
  windows) program=vimframe.exe ;;
  linux) program=vimframe ;;
  macos) program=vimframe.app ;;
esac
if [ ! -e "$program" ]; then
  echo "$program was not found. Run without --no-build." >&2
  exit 1
fi

name="vimframe-$version-$system-$arch"
stage="dist/stage/$name"
rm -rf "dist/stage"
mkdir -p "$stage"

# What goes into the package.
case "$system" in
  windows)
    cp "$program" install-windows.ps1 "$stage/"
    ;;
  linux)
    cp "$program" "$stage/"
    cp install-linux.sh "$stage/"
    mkdir -p "$stage/icon"
    cp icon/vimframe.png "$stage/icon/"
    ;;
  macos)
    cp -R "$program" "$stage/"
    cp install-macos.sh "$stage/"
    ;;
esac
cp LICENSE THIRD-PARTY-LICENSES.md "$stage/"

# The archive: a zip on Windows and macOS, a tar.gz on Linux.
case "$system" in
  windows)
    file="$name.zip"
    rm -f "dist/$file"
    if command -v zip > /dev/null 2>&1; then
      (cd dist/stage && zip -q -r "../$file" "$name")
    else
      # Windows 10 and 11 have a tar that can write zip files (not the one of Git Bash).
      wintar="$(cygpath -u "${SYSTEMROOT:-C:\\Windows}")/System32/tar.exe"
      if [ ! -x "$wintar" ]; then
        echo "Neither zip nor $wintar found." >&2
        exit 1
      fi
      "$wintar" -a -c -f "$(cygpath -w "$PWD/dist/$file")" -C "$(cygpath -w "$PWD/dist/stage")" "$name"
    fi
    ;;
  macos)
    file="$name.zip"
    rm -f "dist/$file"
    # ditto keeps what an app bundle needs (zip would lose some of it).
    ditto -c -k --keepParent "dist/stage/$name" "dist/$file"
    ;;
  linux)
    file="$name.tar.gz"
    rm -f "dist/$file"
    tar -c -z -f "dist/$file" -C dist/stage "$name"
    ;;
esac
rm -rf "dist/stage"

# The checksum, in the form that "sha256sum -c" (and "shasum -a 256 -c") reads.
cd dist
if command -v sha256sum > /dev/null 2>&1; then
  sha256sum "$file" > "$file.sha256"
else
  shasum -a 256 "$file" > "$file.sha256"
fi
echo "Done: dist/$file"
cat "$file.sha256"
