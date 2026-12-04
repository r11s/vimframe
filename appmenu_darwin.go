// appmenu_darwin.go: the menu bar of macOS.
//
// macOS always shows a menu with the name of the program at the top of the
// screen. Wails fills it with its default menus (File, Edit, View, Window,
// Help), most of which do nothing useful here: vimframe draws its own menu in
// the window. So this is the smallest menu that macOS expects: About, Hide and
// Quit, with their usual keys, and Edit.
//
// Edit has the same entries as the menu Edit in the window. Cmd+C, Cmd+V and
// the others belong to the menu bar: without an entry for them the web view
// would not get them. A click only tells the user interface (event "vim:edit"),
// which decides what to do: Vim, a text field, or text selected in a page.

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// setAppMenu sets the menu bar. It is called again when the language changes,
// the texts come from tr.
func setAppMenu(app *application.App) {
	menu := application.NewMenu()
	sub := menu.AddSubmenu("vimframe")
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
	edit := menu.AddSubmenu(tr("macEdit"))
	for _, entry := range []struct{ what, text, keys string }{
		{"undo", "macUndo", "CmdOrCtrl+Z"},
		{"redo", "macRedo", "CmdOrCtrl+Shift+Z"},
		{"", "", ""},
		{"cut", "macCut", "CmdOrCtrl+X"},
		{"copy", "macCopy", "CmdOrCtrl+C"},
		{"paste", "macPaste", "CmdOrCtrl+V"},
		{"delete", "macDelete", ""},
		{"", "", ""},
		{"all", "macAll", "CmdOrCtrl+A"},
	} {
		if entry.what == "" {
			edit.AddSeparator()
			continue
		}
		what := entry.what
		item := edit.Add(tr(entry.text)).OnClick(func(*application.Context) {
			app.Event.Emit("vim:edit", what)
		})
		if entry.keys != "" {
			item.SetAccelerator(entry.keys)
		}
	}
	app.Menu.Set(menu)
}
