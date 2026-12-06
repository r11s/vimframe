package main

import _ "embed"

// The Dock icon on macOS. Wails sets it from application.Options.Icon.
//
//go:embed vimframe.png
var appIcon []byte
