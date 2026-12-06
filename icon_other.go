//go:build !darwin

package main

// No icon is set from here on Windows and Linux. Windows takes it from the
// resource in rsrc_windows_amd64.syso. On Linux, GTK 4 has no way to set a
// window icon from the program: the launcher file made by the installer
// (installer/) does it.
var appIcon []byte
