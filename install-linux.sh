#!/bin/sh
# install-linux.sh: puts vimframe into the application menu of the current
# user, with its icon. Run it in this folder after build-linux.sh.
# To take it out again: ./install-linux.sh remove
set -e                # stop at the first error
cd "$(dirname "$0")"  # go to the script's folder
data="${XDG_DATA_HOME:-$HOME/.local/share}"
launcher="$data/applications/vimframe.desktop"
icon="$data/icons/hicolor/256x256/apps/vimframe.png"

# Refresh the caches. Not every system has these tools.
refresh() {
    gtk-update-icon-cache -q -f -t "$data/icons/hicolor" 2>/dev/null || true
    update-desktop-database -q "$data/applications" 2>/dev/null || true
}

if [ "$1" = "remove" ]; then
    rm -f "$launcher" "$icon"
    refresh
    echo "Removed."
    exit 0
fi

if [ ! -x ./vimframe ]; then
    echo "./vimframe not found. Run ./build-linux.sh first." >&2
    exit 1
fi

mkdir -p "$(dirname "$launcher")" "$(dirname "$icon")"
cp icon/vimframe.png "$icon"
# The launcher points to the program in this folder. Run the script again if
# the folder is moved. StartupWMClass is the program name that GTK reports.
cat > "$launcher" <<EOF
[Desktop Entry]
Type=Application
Name=vimframe
Comment=Vim in its own window, with a file tree
Exec="$PWD/vimframe" %F
Icon=vimframe
Terminal=false
Categories=Utility;TextEditor;Development;
StartupWMClass=vimframe
EOF
refresh
echo "Done. vimframe is now in the application menu."
