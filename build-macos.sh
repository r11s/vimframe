#!/bin/sh
# build-macos.sh: builds VimFrame on macOS. The results are ./vimframe and
# ./vimframe.app (the same program with its name and icon, for the Dock and
# the Finder).
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
# The oldest macOS that VimFrame is built for. If this Mac is older, say so
# plainly instead of leaving it to an error message of the linker.
minimum=13
current=$(sw_vers -productVersion 2>/dev/null || true)
case "${current%%.*}" in
  ''|*[!0-9]*) ;;   # version not known: build anyway
  *) if [ "${current%%.*}" -lt "$minimum" ]; then
       echo "VimFrame needs macOS $minimum or newer; this Mac has macOS $current." >&2
       exit 1
     fi ;;
esac
# Same minimum version for compiling and linking, otherwise the linker warns.
export MACOSX_DEPLOYMENT_TARGET=$minimum.0
export CGO_CFLAGS="-O2 -g -mmacosx-version-min=$minimum.0"
export CGO_LDFLAGS="-O2 -g -mmacosx-version-min=$minimum.0"
. ./buildinfo.sh     # time and commit for Help > About VimFrame
go build -tags production -trimpath -ldflags "-w -s $BUILDINFO"

# --- vimframe.app ---
# macOS takes the name and the icon of a program from an app bundle: a folder
# with Info.plist, the program itself and the icon as .icns.
version=$(sed -n 's/^const version = "\(.*\)"/\1/p' version.go)
app=vimframe.app
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp vimframe "$app/Contents/MacOS/vimframe"

# The .icns is made from the PNG. iconutil wants the sizes in an .iconset
# (the name of each file says the size).
work=$(mktemp -d)
iconset="$work/vimframe.iconset"
mkdir "$iconset"
for size in 16 32 64 128 256; do
  sips -z $size $size icon/vimframe.png --out "$work/s$size.png" > /dev/null
done
cp "$work/s16.png"  "$iconset/icon_16x16.png"
cp "$work/s32.png"  "$iconset/icon_16x16@2x.png"
cp "$work/s32.png"  "$iconset/icon_32x32.png"
cp "$work/s64.png"  "$iconset/icon_32x32@2x.png"
cp "$work/s128.png" "$iconset/icon_128x128.png"
cp "$work/s256.png" "$iconset/icon_128x128@2x.png"
cp "$work/s256.png" "$iconset/icon_256x256.png"
iconutil -c icns "$iconset" -o "$app/Contents/Resources/vimframe.icns"
rm -rf "$work"

# NSAppleEventsUsageDescription is the text of the question that macOS asks
# the first time VimFrame moves a file to the Trash (through the Finder).
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>VimFrame</string>
  <key>CFBundleDisplayName</key><string>VimFrame</string>
  <key>CFBundleIdentifier</key><string>io.github.r11s.vimframe</string>
  <key>CFBundleExecutable</key><string>vimframe</string>
  <key>CFBundleIconFile</key><string>vimframe</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>LSMinimumSystemVersion</key><string>$minimum.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSAppleEventsUsageDescription</key><string>VimFrame moves files to the Trash through the Finder.</string>
</dict>
</plist>
PLIST

# A signature without a certificate ("ad hoc"): enough to run it on this Mac.
codesign --force --deep --sign - "$app" > /dev/null 2>&1 || true
echo "Done: ./vimframe and ./vimframe.app"
