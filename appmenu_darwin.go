// appmenu_darwin.go: the menu bar of macOS.
//
// macOS always shows a menu with the name of the program at the top of the
// screen. Wails fills it with its default menus (File, Edit, View, Window,
// Help), most of which do nothing useful here: VimFrame draws its own menu in
// the window. So this is the smallest menu that macOS expects: About, Hide and
// Quit, with their usual keys.
//
// There is no Edit menu here: it made trouble. Cmd+C, Cmd+V and the other keys
// of Edit are taken by the window itself (see "Cmd" in frontend/app.js).

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// setAppMenu sets the menu bar. It is called again when the language changes,
// the texts come from tr.
func setAppMenu(app *application.App) {
	menu := application.NewMenu()
	sub := menu.AddSubmenu("VimFrame")
	// The dialog is part of the window, so the user interface opens it.
	sub.Add(tr("macAbout")).OnClick(func(*application.Context) {
		app.Event.Emit("vim:about")
	})
	sub.AddSeparator()
	sub.Add(tr("macHide")).SetAccelerator("CmdOrCtrl+H").OnClick(func(*application.Context) {
		app.Hide()
	})
	sub.AddSeparator()
	sub.Add(tr("macQuit")).SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) {
		app.Quit()
	})
	app.Menu.Set(menu)
}
