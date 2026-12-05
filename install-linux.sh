#!/bin/sh
# install-linux.sh: puts VimFrame into the application menu of the current
# user, with its icon. Run it in this folder after build-linux.sh.
# To take it out again: ./install-linux.sh remove
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
data="${XDG_DATA_HOME:-$HOME/.local/share}"
# GTK on Wayland names the window "org.wails.vimframe" (the id Wails derives from
# the program name), and the menu matches the window by the name of this file.
launcher="$data/applications/org.wails.vimframe.desktop"
old="$data/applications/vimframe.desktop"  # an earlier version of this script
icon="$data/icons/hicolor/256x256/apps/vimframe.png"

# Refresh the caches. Not every system has these tools.
refresh() {
    gtk-update-icon-cache -q -f -t "$data/icons/hicolor" 2>/dev/null || true
    update-desktop-database -q "$data/applications" 2>/dev/null || true
}

if [ "$1" = "remove" ]; then
    rm -f "$launcher" "$old" "$icon"
    refresh
    echo "Removed."
    exit 0
fi

if [ ! -x ./vimframe ]; then
    echo "./vimframe not found. Run ./build-linux.sh first." >&2
    exit 1
fi

mkdir -p "$(dirname "$launcher")" "$(dirname "$icon")"
rm -f "$old"
cp icon/vimframe.png "$icon"
# The launcher points to the program in this folder. Run the script again if
# the folder is moved. StartupWMClass is the window class that X11 reports.
cat > "$launcher" <<EOF
[Desktop Entry]
Type=Application
Name=VimFrame
Comment=Vim or Neovim in its own window, with a file tree and tabs
Exec="$PWD/vimframe" %F
Icon=vimframe
Terminal=false
Categories=Utility;TextEditor;Development;
StartupWMClass=vimframe
EOF
refresh
echo "Done. VimFrame is now in the application menu."
