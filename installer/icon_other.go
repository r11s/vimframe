//go:build !darwin

package main

// No icon is set from here on Windows and Linux. Windows takes it from the
// resource in rsrc_windows_amd64.syso (the icon of VimFrame). GTK 4 has no way
// to set a window icon from the program.
var appIcon []byte
