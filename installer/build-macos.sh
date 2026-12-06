#!/bin/sh
# build-macos.sh: builds the installer on macOS. The result is
# installer/vimframe-installer.app (an app bundle, so that it has a name and an
# icon and starts with a double click). The build script in the folder above
# calls this one and moves the result up; you can also run it alone.
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
# Same minimum version for compiling and linking, otherwise the linker warns.
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS="-O2 -g -mmacosx-version-min=13.0"
export CGO_LDFLAGS="-O2 -g -mmacosx-version-min=13.0"
go build -tags production -trimpath -ldflags "-w -s" -o vimframe-installer

# --- vimframe-installer.app ---
# A folder with Info.plist, the program and the icon as .icns (made from the PNG
# in the same way as for VimFrame itself).
app=vimframe-installer.app
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp vimframe-installer "$app/Contents/MacOS/vimframe-installer"
work=$(mktemp -d)
iconset="$work/vimframe.iconset"
mkdir "$iconset"
for size in 16 32 64 128 256; do
  sips -z $size $size vimframe.png --out "$work/s$size.png" > /dev/null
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

# NSAppleEventsUsageDescription is the text of the question that macOS asks the
# first time the installer has the Finder make the alias on the desktop.
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>VimFrame Installer</string>
  <key>CFBundleDisplayName</key><string>VimFrame Installer</string>
  <key>CFBundleIdentifier</key><string>io.github.r11s.vimframe-installer</string>
  <key>CFBundleExecutable</key><string>vimframe-installer</string>
  <key>CFBundleIconFile</key><string>vimframe</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSAppleEventsUsageDescription</key><string>The installer has the Finder make the shortcut to VimFrame on the desktop.</string>
</dict>
</plist>
PLIST

# A signature without a certificate ("ad hoc"): enough to run it on this Mac.
codesign --force --deep --sign - "$app" > /dev/null 2>&1 || true
echo "Done: installer/vimframe-installer.app"
