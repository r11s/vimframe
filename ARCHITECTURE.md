# How VimFrame is built

This file explains how the parts of VimFrame work together, so you can read the
code. How to use VimFrame is described in [README.md](README.md), how to build
it in [BUILD.md](BUILD.md).

## The three parts

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/en/architecture_dark.svg">
  <img src="docs/en/architecture_light.svg" width="780" alt="The three parts: the user interface, the Go program and Vim or Neovim. The Go program calls and gets events from the interface, and talks to Vim or Neovim over two connections.">
</picture>

- **Vim or Neovim** is the unchanged, installed editor. It runs as if it were in a
  terminal.
  The vimrc stays as it is.
- **The Go program** starts Vim, opens the window, reads folders, shows dialogs
  and remembers settings.
- **The user interface** runs in the window like a web page. xterm.js draws the
  terminal in it. Only `frontend/backend.js` knows Wails.

Wails is the framework that brings Go and the web page together: public methods
of the Go services can be called from JavaScript, and Go can send events to the
page.

## Two connections to Vim

| | Connection 1: terminal | Connection 2: channel |
|---|---|---|
| What goes through it | keys, mouse and Vim's screen | commands ("open this file") and messages ("another file is active") |
| In Go | `terminal.go` | `vimlink.go` |
| In Vim | as in every terminal | `vim/vimframe.vim` |

An important rule: **Vim knows what is true.** Tabs and status bar only show
what Vim reports. A click on a tab changes nothing directly. It asks Vim, and
Vim then reports the new state.

## Six sequences

### Start

1. `main()` in `main.go` creates the services and opens the window.
2. The user interface (`app.js`, at the very bottom) sets the language, gets the
   last state and calls `Start`.
3. `terminal.go` finds the editor (`findEditor`: Vim, or Neovim if the setting
   «Editor» says so) and starts it in a pseudo terminal.
4. `vim/vimframe.vim` connects back (`vimlink.go`) and proves itself with a
   secret word.
5. VimFrame makes Vim open what was open last time (unless VimFrame was started
   with file names).

### Vim and Neovim

One program runs both. `vim/vimframe.vim` is the same script for either; only
the part "The connection" differs (`has('nvim')`). Vim connects with `ch_open`
in JSON mode. Neovim has no `ch_*` functions, so it connects with
`sockconnect('tcp', …)` to the same server in `vimlink.go` and sends the same
JSON, one line per message (`[0, {event}]`); `s:Open`, `s:IsOpen`, `s:Send`,
`s:Received` and `s:Command` hide the difference, and `s:Command` carries out
the three commands of the Go side ("ex", "redraw", "call") itself. Other
differences the script handles: the second invisible editor that finds the color
schemes is started with `jobstart` (Vim: `job_start`); `hlget` and `hlset` do not
exist in Neovim (the cursor line adjustment is skipped); the event
`SafeStateAgain` is only used if it exists; `:TOhtml` lives in an optional
package (`s:LoadNvimTohtml`) and is not used for the page, see below; the
configuration file is `init.lua` (`VimframeVimrc`). Neovim's own `default`
color scheme is used as it is. The setting «Editor» (`settings.Editor`) and one
path per editor (`VimPath`, `NvimPath`) are in `colors.go`; `findvim.go` has
`findEditor`, `findVim` and `findNvim`.

### Pressing a key

```
xterm.js -> app.js -> backend.js -> Write (terminal.go) -> Vim
Vim -> read (terminal.go) -> event "vim:data" -> app.js -> xterm.js
```

VimFrame does not interpret the keys. All of them go to Vim.

The mouse goes the same way and works as in Neovim. At start `terminal.go`
sets `mouse=a` (`vimSetup`) and, unless Settings > Mouse as in Neovim is off,
`mousemodel=popup_setpos` (`mouseSetup`), before the vimrc, so the vimrc can
change both. The switch is `neovimMouse` in the view choice (on unless false);
`s:Mouse` in `vimframe.vim` applies a change at once and goes back to the
`mousemodel` the vimrc left (or Vim's default) and switches the menu off.
The menu of the right button is drawn by the window, not by Vim. Vim defines no
menu `PopUp`: with `popup_setpos` and no such menu it only moves the cursor to the
click (inside a selection it keeps the selection, outside it ends it). A mapping
of `<RightMouse>` in Normal, Visual, Select and Insert mode (`s:MapRightClick`)
then sends the message `popup` with `selecting` (a bool: Vim is in Visual or
Select mode); `vimlink.go` passes it on as `Popup`, `main.go` sends the event
`vim:popup`, and `app.js` shows the menu with `showPopup` at the place of the
mouse down (it notes it in the capture phase) once the button is released: on
Windows the web view sends `contextmenu` then, and `popup.js` closes a menu on
that event. The entries are those of the menu
Edit and call `editEntry`, so `VimframeEdit` does the work (system clipboard `"+`
if Vim has it, else `""`); cut, copy and delete are grey without a selection. Below
them, after a separator, come three entries that do not involve Vim's keys:
Open in Browser and Show as HTML (`browserEntry`, `htmlEntry` in `app.js`, the same
objects as in the menu File) and Reading view (`viewEntry`, also in the menu View:
`reading.toggle`); grey when the file cannot be shown that way. The menu of the
explorer has the same three for a file (`showEntries` in `app.js`): the browser
needs only the full path; the other two work on the active file of Vim, so
`showEntry` first makes Vim show the entry (`showBuffer` or `openFile`) and waits
until the next list of files says it is the active one. A
menu `PopUp` from the vimrc, or a mapping of `<RightMouse>` there, is left alone,
and then Vim shows its menu. Neovim has a menu `PopUp` of its own; at the start
(`s:Mouse(v:true)`, once, it cannot be got back) the script removes it with
everything in it and maps `<RightMouse>` the same way, so the window's menu
appears in place of it. Not if the setting `rightMenu` is "editor" (Settings >
Menu of the Right Mouse Button, applies after a restart) or if the vimrc made
'mousemodel' something other than "popup" or "popup_setpos". The `contextmenu` event of the web view is always stopped, so it opens
no menu of its own.
The menu Edit (undo, redo, cut, copy, paste, delete, select all) in the window
calls `FileService.Edit`, which calls `VimframeEdit` in `vimframe.vim`. That
function does what the right-button menu does (`s:PopupSelection`, `s:PopupPaste`,
`s:PopupAll`, `s:InsertPaste`), for the mode Vim is in. These carry out their keys
at once (`:normal!`) and redraw with `s:Redraw`, a timer: keys typed ahead with
`feedkeys()`, and a direct `:redraw`, show up only at the next key in Vim on
Windows when the call comes in through the channel. Only Insert-mode undo and
select all still use `feedkeys()`. On
macOS the keys Cmd+Z, Cmd+Shift+Z, Cmd+X, Cmd+C, Cmd+V and Cmd+A call the same
`editEntry` in `app.js` (a key handler at the end of the menu code; the menu bar of
macOS has no Edit menu). `editEntry` decides: a text field of a dialog, text selected
in the reading view, or Vim.
The setting Block Middle and Right Mouse Button is off by default. When
it is on, `app.js` stops the middle and the right button (events `mousedown`,
`mouseup`, `auxclick`) in the capture phase, so xterm.js never sees them
(`blockButtons` in the view choice, `view.go`; only `app.js` reads it, Vim does
not). An old `mouseButtons` key in `settings.json` is ignored.

xterm.js keeps Shift+mouse for a selection of its own, so Vim would never see
it. `mouse.js` (`shiftMouse`, called by `app.js` right after `term.open`) takes
that away and sorts the left button with Shift by what follows: a press is held
back until the pointer moves to another character (a drag: Vim gets the press
and all later events without Shift, so it is the same as dragging without Shift)
or the button is released (a click: Vim gets press and release with Shift,
which extends the selection with the mouse model `popup_setpos`). That is how
it works on Windows. Vim on Linux and macOS turns a click with Shift into
`<S-ScrollWheelDown>` (it scrolls a page), so there the click goes to Vim as
Ctrl+Alt+click (`<M-C-LeftMouse>`) and `s:ShiftClick` in `vim/vimframe.vim` maps
that key: it takes the place of the click from `getmousepos()` and selects from
the anchor to there with Visual mode. It does not do a real click, because a
click with Ctrl would jump to a tag (E433). Vim before 8.2.4 has no
`getmousepos()`; there the key does a click without modifiers instead. Neovim understands the click
with Shift itself, but gets the same key. It changes
two internal parts of xterm.js, `_selectionService.shouldForceSelection` and
`coreMouseService.triggerMouseEvent`, and does nothing if they are missing, so
the version in `frontend/vendor/` must be checked again when it is updated.

### Clicking a file in the tree

1. `tree.js` calls the method `Open` in `fileservice.go` through `backend.js`.
2. `Open` checks the path (`filesystem.go`).
3. `vimlink.go` sends `["call", "VimframeOpen", [path]]`.
4. `vim/vimframe.vim` opens the file.
5. Vim reports "file" and "buffers".
6. `vimlink.go` calls the functions that `main.go` has filled in.
7. Events "vim:file" and "vim:buffers": tree and tabs show the new state.

### Closing the window

1. Before closing, `main.go` asks `requestClose` (`terminal.go`).
2. If Vim is still running, it gets `:confirm qall` and the window stays open.
   Vim asks about unsaved changes itself.
3. When quitting, Vim reports the open files ("session").
4. `wait` (`terminal.go`) cleans up, `session.go` saves the state, the app
   quits.

### Settings page, options and cursor

The settings page is `settings.js`. It lies over Vim in `#settings`, and `app.js` gives
it the state (`view`, `vimView`, `colors`) and the ways to change it. It has its own
tab, drawn by `tabs.js` from `state.settings`. A list in `definitions()` describes
each setting: id, category, how to read it, how to set it, how to reset it; the
title and the explanation are in `i18n.js` under the id and `d_` and the id. The
page hides when Vim goes to another file.

1. A change on the page sends the whole choice with `SetView` (`view.go`). It is
   saved in the settings file.
2. `vim/vimframe.vim` sets the options of the choice (line numbers, cursor line,
   wrap, list, indent, spell, search, clipboard) for all files (`VimframeView`)
   and reports the result with "status". The controls show that report, so
   `:set` in Vim shows too. `VimframeVimrc` opens the vimrc.
3. The cursor is drawn by xterm.js, so `app.js` sets its shape, following the
   mode that "status" reports. With an own choice, cursor shapes sent by Vim
   are ignored.
4. Contrast (on unless switched off): after a change of colors
   `s:AdjustCursorLine` changes the color of `CursorLine` if it is hard to see
   or too strong. "status" carries the colors for the cursor (text and
   background of `Normal`), and `app.js` gives them to xterm.js. A cursor color
   from the menu goes the same way: Vim picks the tone for a light or a dark
   background.
5. Attributes as in gvim (on unless switched off, for every color scheme): a
   terminal with `termguicolors` takes colors from `gui` but attributes from
   `cterm=`, and some schemes (`default`) set bold only with `gui=`.
   `s:GuiAttrs` in `vimframe.vim` copies the `gui` attributes to `cterm` for all
   groups that have gui settings, and remembers the old values to put them back.
   It runs after a color scheme, a change of `background` or `termguicolors`,
   at the start and when the menu changes the choice.

After a choice in the menu Vim redraws from a timer (`s:Redraw`). A `:redraw`
directly in a function called through the channel would leave the cursor in the
wrong place until the next key.

### Reading view

1. The menu View > Reading View (`reading.toggle`): `reading.js` remembers that this file shall be
   shown formatted, lays its panel over the terminal and takes the keyboard.
2. It asks for the text (`ReadBuffer` in `reading.go`); `vim/vimframe.vim`
   answers with "reading".
3. Before a command of VimFrame, Vim sends "busy", and "idle" once it waits for
   input again. While Vim asks a question, "idle" does not come. If it takes
   longer than a moment, the panel uncovers Vim and returns after "idle".
4. Markdown is turned into HTML by `markdown.js`.

Image files are switched to the view as soon as Vim reports them (flag "image"),
because Vim's text of them is useless. `picture.js` shows them; Go reads the file
(`image.go`, `ImageFile`), not Vim. An SVG file is text: it stays in Vim until
asked for, and its text comes from Vim like the others. It is shown in an
`<img>`, where no script runs and nothing is loaded.

Other binary files (flag "binary") work like images: `hex.js` shows them, and Go
reads one section at a time (`hex.go`, `FileSection`). A file counts as binary
if its text in Vim has NUL bytes, so that files Vim decodes (UTF-16, `.gz`) stay
text. `vimframe.vim` decides this once after reading, so that editing the bytes
in Vim does not switch the view back on.

The menu entry **View → Hex View** puts any named file into this view
(`reading.toggleHex`, a mode entry with `hex: true`). `hex.js` colors the bytes
and takes font and size from the terminal (CSS variables set in `app.js`).

An HTML file goes into a frame (`page.js`). It may come from anywhere, so
nothing in it must run, load or call anything:

- The frame has no `allow-scripts`. As a consequence it hears no events either:
  `reading.js` takes the keyboard back from it and scrolls it from outside.
- The page gets its own Content-Security-Policy: only styles written into the
  page, and images and fonts as data. `page.js` asks Go (`page.go`,
  `PageResource`) for the files beside the page and puts them into it.
- `index.html` forbids the frame to go to any address (`frame-src 'none'`).
- `guardRuntime` in `page.go` accepts calls of the Go program only as POST.
  Wails would also take them as a plain address, so the address of an image
  could call a method. Keep this guard.

## Vim help in the browser

`HelpService.Open` (`helpservice.go`) is called from the menu. At the first call
`help.Server` asks for the help files of Vim, takes
port 8467 (or any free port) on `127.0.0.1` and starts serving. `OnShutdown` in
`main.go` closes it. This server is separate from the one of Wails, so the guard
in `page.go` does not apply to it. It has its own protection: only pages of the
help index are read, the `Host` header must be our own address (against DNS
rebinding), saving the settings needs a token that changes at every start, and a
strict content security policy is set.

The place of the help files comes from the running Vim. `VimframeHelpInfo` in
`vim/vimframe.vim` sends the message "runtime": `$VIMRUNTIME`, the files
`doc/tags-??` found in `runtimepath` (translations, for example in a package)
and the option `'helplang'`. It runs at `VimEnter`, because the packages are in
`runtimepath` only then, and again every time the help is opened
(`HelpService.refresh` asks and waits up to one second), so a change in Vim
counts at once. `vimlink.go` passes it to `HelpService.setRuntime`, which makes a
`help.Info` of it. Only files called `tags-xx` count. So the help always fits the
Vim that VimFrame runs, and no second Vim has to be started.

The topic index (`docs.go`, `index`) is built like Vim does it: the tags files in
the order of the languages, the first language that has a topic wins, English
comes last. The order is `'helplang'` or the choice in the settings. Every file
is read from the folder of the tags file that names it, and only files that a
tags file names are served. The pages of a translation are named by their file,
for example `/usr_05.dex`.

The language of the help texts has two places to be set, the settings page of the
help and the settings page of VimFrame (`frontend/settings.js`, setting
`helpLanguage`), but only one place where it is kept: `help.json`. VimFrame's page
goes through `HelpService.HelpLanguage` and `SetHelpLanguage`, which call
`help.Server.Language` and `SetLanguage` (they share the `store` of the web server
and change nothing but `helpLanguage`). `HelpLanguage` asks Vim first, so that a
new package counts. Without translation the list is empty and the setting is
greyed out.

## The files

### Go

| File | Purpose |
|---|---|
| `main.go` | program start, window, connects all parts |
| `terminal.go` | start Vim, connection 1 |
| `vimlink.go` | connection 2: commands and messages |
| `fileservice.go` | commands for files and the opened folder |
| `filesystem.go` | read folders for the file tree |
| `fileedit.go`, `trash_*.go` | rename and delete in the file tree: never what Vim has open (`setBuffers` remembers the open files); delete goes to the trash of the system or, only after a second question, for good; the trash is per system in `trash_windows.go`, `trash_darwin.go`, `trash_other.go` |
| `filemenu.go`, `filemenu_*.go` | right-click menu of the tree: full path, show in the file manager (the part that differs per system is in the `_windows`, `_darwin` and `_other` files) |
| `findvim.go` | find the installed editor: `findEditor` chooses Vim or Neovim by the setting; for each `VIMFRAME_VIM`, the saved path, then the usual places (on macOS the Homebrew folders first, before `PATH`) |
| `vimpath.go`, `procattr_*.go` | the settings «Editor» and «Path to the editor»: run `--version` to check that a path is the chosen editor (Vim or Neovim), save it in `settings.json`, the file dialog; `hideWindow` keeps a console window from flashing on Windows |
| `session.go` | save and restore the last state |
| `recent.go` | the folders opened last, for the File menu |
| `windowstate.go` | position and size of the window |
| `reading.go` | reading view: ask for the text, jump to a line |
| `page.go` | HTML view: files beside the page, guard for calls |
| `image.go` | read an image file |
| `hex.go` | read a section of a binary file |
| `helpservice.go` | menu Help > Vim Help: starts the help server, opens the browser; menu Help > VimFrame Website opens the website in the language of the window (`OpenWebsite`); `HelpLanguage` and `SetHelpLanguage` for the setting "Help language" of the settings page |
| `manual.go` | the manual inside the program: `manual/vimframe/de.md` and `en.md` embedded (`go:embed`), `manualTexts`, `manualLanguage` |
| `webservice.go` | menu Help > Manual (`OpenManual`: starts the server without a web folder, opens the manual page); menu File > Open in Browser and Show as HTML: web folder (the opened folder), starting the server at the first use, show a file in the browser, show a file as HTML |
| `colors.go` | color scheme and settings file |
| `view.go` | the choices of the settings page: options of Vim, cursor shape and color, contrast |
| `language.go` | German and English |
| `macos-env.sh`, `test-macos.sh` | macOS only: `macos-env.sh` checks the version of the system (`sw_vers`, at least `minimum`, now 13) and sets `MACOSX_DEPLOYMENT_TARGET` and the CGO flags to that version, so the linker does not warn; `build-macos.sh` and `test-macos.sh` (`go vet`, `go test`) source it. `LSMinimumSystemVersion` in `Info.plist` takes the same `minimum` |
| `appmenu_darwin.go`, `appmenu_other.go` | the menu bar of macOS: About (the window opens its own dialog, event `vim:about`), Hide and Quit; nothing on Windows and Linux |
| `icon_darwin.go`, `icon_other.go` | the icon for the Dock on macOS (`icon/vimframe.png`); nothing on Windows and Linux |

The folder `help/` is its own Go package. It is a small web server that shows
Vim's help files as pages. It uses the standard library only.

| File in `help/` | Purpose |
|---|---|
| `help.go` | `Server`, `Info`: starts at the first call, port 8467 or a free one, ends with `Close` |
| `docs.go`, `topic.go` | read the topic index (`tags` and `tags-xx`) and the help files, find a topic |
| `render.go` | turn a help file into HTML |
| `server.go`, `settings.go` | the pages, security headers, the settings page |
| `config.go` | the settings in `help.json` (`fontSize` 0 means automatic: `web/page.js` measures the font and fits a line of 81 characters into the window, 10 to 20 pixels; otherwise the chosen size applies) |
| `web/` | the page, scripts and style sheet of the help pages |

The folder `web/` is a second Go package: a small file server for the web folder
(`server.go`, standard library only), started by `webservice.go` at the first
"Open in Browser" and stopped with VimFrame. The folder is the opened folder
(`openFolder`, filled in `main.go`), none without one; it is read at every
request. What to keep in mind:

- Every sub-folder is a site under `<name>.localhost`, so that root-relative links
  work as at a hoster. `siteRoot` finds it from the `Host` header; names are
  matched without case, because host names have none. Only `localhost`,
  `127.0.0.1` and `*.localhost` on our own port are answered (against DNS
  rebinding); everything else gets 421.
- `locate` turns a path into a file inside the site: no names with a dot at the
  start, no `\` or `:`, and links are resolved before the check, so none leads
  out. Redirects use the cleaned path, so `//host` never becomes another host.
- A Markdown file is sent as a page (`markdown`): the text sits in a data block
  with `<` escaped, `assets/md.js` renders it with markdown-it (`html: true`) and
  filters the result with DOMPurify (a list of allowed tags and attributes: no
  script, no `on...`, no `style`, no forms or frames, `javascript:` links gone).
  A strict Content-Security-Policy is the second wall: inline script and style
  never run. `?raw` sends the text. markdown-it and DOMPurify are the copies of
  the frontend (`fs.Sub(assets, "frontend/vendor")`).
- The manual (menu Help > Manual): `SetManuals` gets the embedded Markdown texts
  (`manual.go`); `/__vimframe/manual/<language>` serves one as a page, the same
  way as a Markdown file (`writeMarkdown`), on every site and without a web folder.
  `ManualAddress` falls back to English.
- Show as HTML (code files for printing): `webservice.go` makes a temporary folder
  (`vimframe-html-…`, removed at the end) and asks Vim (`VimframeHtml` in
  `vimframe.vim`, `vimlink.go`). Vim runs `:TOhtml` on the active window (Neovim: the Lua module
  `tohtml`, called directly, because its `:TOhtml` does not pass on the line
  numbers), so the
  colors, the line numbers and unsaved changes are the ones on the screen, writes
  `<folder>/<key>/<name>.html` and answers with the message `html`. The key is
  the start of the hash of the path, so files of one name stay apart. The page is
  made UTF-8, gets the file name as title and a print rule (black on white; with
  a dark scheme the syntax colors go black too). `server.go` serves the folder
  under `/__vimframe/export/` on every site, only `.html`, with the rules of
  `locate` and a policy that allows a style block but no script. The web folder
  is not needed for this.
- Types come from our own table first: on Windows the system's one is read from
  the registry and can be wrong. For a name that is not in the table `fileType`
  looks at the first 8 KB: no NUL byte means text, sent as `text/plain` (with
  `charset=utf-8` if it is valid UTF-8), so the browser shows source code and logs
  and `nosniff` keeps them from running. Otherwise the system's type, or a
  download. The menu entry Open in Browser (`inBrowser` in `app.js`) is on for
  text, images and a few binary types (PDF, audio, video).
- The server is separate from the one of Wails and the help server, so a page of
  a site cannot call VimFrame.

### Vim scripts

| File | Purpose |
|---|---|
| `vim/vimframe.vim` | carries out commands and reports what changes |
| `vim/themes.vim` | finds out which color schemes are light or dark |

A scheme without colors for `Normal` (Vim's `default`) would draw white on black
and count as dark. `FillNormal` in both scripts gives it the colors of gvim (black
on white for a light `'background'`, the reverse for a dark one). `default` also
starts with `set background&`, which undoes the choice, so `LoadDefault` does the
same work without that line.

### User interface

The frame around Vim takes its colors from the color scheme. `s:FrameColors` in
`vimframe.vim` sends background and text of `Normal` and an accent (the first of
`StatusLine`, `Title`, `Statement`, `Constant`, `Identifier` that can be seen on the
background) with every status (`Status.Frame`). `frame.js` makes the surfaces of the
frame as steps from the background towards the text, picks the accent, moves text
colors until they can be read, and `app.js` sets the result as CSS variables on the
page (`setFrameColors`, only when something changed). The method is that of the
VS Code theme VimSem. Without `termguicolors` there are no such colors, and the fixed
colors of `style.css` apply.

| File in `frontend/` | Purpose |
|---|---|
| `index.html`, `style.css` | structure and looks (fixed light and dark colors as variables) |
| `frame.js` | the colors of the frame (explorer, tabs, bars, menus) made from the colors of Vim's scheme; see below |
| `settings.js` | the settings page (search, categories, controls); see "Settings page, options and cursor" |
| `terminalfont.js` | font, size and line spacing of the terminal: the lists of the settings, `resolveFont` checks a saved choice (a font name only with harmless characters, numbers within limits) and gives `family`, `size`, `lineHeight` for xterm.js. `app.js` calls it at the start (`useTerminalFont` in `startView`, before Vim starts, so the first measurement of the window uses the chosen font); a change applies after a restart, which `settings.js` says in red by comparing the choice with `state().started` |
| `app.js` | connects all parts of the interface, terminal, menu entries |
| `mouse.js` | `shiftMouse`: the left button with Shift, for Vim (see "Mouse" below) |
| `backend.js` | all calls to and events from the Go program |
| `menu.js`, `titlebar.js` | menu and own title bar. On macOS `app.js` sets the class `mac` on `body` (from `navigator.platform`, at once); `style.css` then moves the window buttons to the left as round red, yellow and green ones (`order` gives close, minimise, maximise), shows a second set of symbols (`.mac-icon`, in `index.html`) on hover, greys the buttons when the window is inactive and moves icon and menu by 67 pixels. The functions in `titlebar.js` are the same on all systems |
| `tree.js`, `sash.js` | file tree (its right-click menu is built in `app.js` from `tree.entryAt`, drawn by `popup.js`; new files, folders and new names go through the name dialog `askName`, deleting through the question `askConfirm`; it remembers the names shown per folder and redraws only changed folders; `app.js` refreshes it on `vim:written`, which Vim sends after `BufWritePost` and `ShellCmdPost`, and when the window gets the focus) and the divider next to it |
| `tabs.js`, `popup.js`, `statusbar.js` | tabs (with the menu of the right button, drawn by `popup.js`; "Close Others" calls `FileService.CloseOtherBuffers`, `VimframeCloseOthers` in Vim) and status bar |
| `reading.js`, `markdown.js`, `page.js`, `picture.js`, `hex.js` | reading view in place of Vim |
| `i18n.js` | texts of the interface |
| `vendor/` | third party libraries, among them xterm.js |

### Licenses of the libraries

The licenses of the libraries (MIT, BSD) say that their text comes with the
program. `LICENSE` and `THIRD-PARTY-LICENSES.md` are in the repository. When a
library is added or changes its version, update `THIRD-PARTY-LICENSES.md`;
`go version -m vimframe.exe` lists the modules that are in the program (checked on
5 December 2026: they match the table for Windows). There are no release packages:
everybody builds VimFrame on the own system with the build script (`release.sh`,
which packed them, was removed on 6 December 2026).

### Website

The website is in `docs/` (GitHub Pages) and has two languages: English in
`docs/en/`, German in `docs/de/`, with the same file names in both. `docs/index.html`
only sends the visitor to the language of the browser (the list `languages` in it
holds the languages that have a website). Style and scripts (`style.css`, `theme.js`,
`copy.js`), the favicon (it is also the icon in the menu) and the picture on the start pages
are shared and stay in `docs/`.

Only the manual is made from Markdown, with markdown-it from `frontend/vendor/` (the
list `jobs` in `node tools/readme-page.mjs`): `manual` from `manual/vimframe/en.md` /
`de.md`. The README, `BUILD.md` and `ROADMAP.md` have no page on the
website; they stay in the repository. The start page of each language shows, at the top, a screenshot of
VimFrame in that language (`docs/de|en/vimframe_light.png` and `vimframe_dark.png`, about 1200 pixels wide; a figure
`.shot` in `index.html`). Both are in the page, `style.css` shows the one that fits the theme (`data-theme`, set by
`theme.js`); the figure is the first thing in the header, in place of the old artwork. `docs/vimframe.jpg` is no longer shown on any page, only named as `og:image` (preview image of search engines and social networks). The pages written by hand are `index`, `windows`, `linux` and `macos` in each
language; the script writes their menu. The menu has the pages that exist
in that language (list `menuItems`) and a link to the same page in the other language,
if there is one. A page that exists in one language only is therefore simply not
offered in the other, and the script prints a warning about it. It also warns when
a page has a different number of sections in the two languages, because the texts
are written by hand in both.

Run it after every change of one of the Markdown files and commit the results.
Nothing on the website leads to GitHub except the link to the repository and the
license texts of the libraries: `THIRD-PARTY-LICENSES.md` is not on the website
(the license texts have to come with the program and the source, not with the
website), a link to it goes to the file in the repository (list `repoFiles`). Any other
link to a file of the project in one of the Markdown files needs a page or an entry
(the lists `pageFiles` and `repoFiles`), otherwise the script stops with an error.
Links in the Markdown files are written relative to the file, as GitHub reads them
(`../LICENSE` in `de/README.md`); the script resolves them the same way. The two
manuals are kept in step by hand (same headings, same tables), and so are the
English and German versions of the other texts.

## Reading order

1. this file
2. `main.go`: first the list of sections above `main`
3. `terminal.go`
4. `vimlink.go`: especially `serve`, all messages arrive there
5. `vim/vimframe.vim`
6. everything else as needed

The explanations in the code can also be shown in the terminal, in the project
folder, for example:

```
go doc -cmd -u TerminalService
go doc -cmd -u TerminalService.wait
go doc -cmd -u vimLink.serve
```

(`-cmd` because VimFrame is a program and not a library, `-u` so internal names
are shown too.)

## A few Go terms

| Term | In short | More |
|---|---|---|
| goroutine | A function that runs alongside. Started with `go`, for example `go s.read(p)`. | [Tour: Goroutines](https://go.dev/tour/concurrency/1) |
| mutex | A lock. Only one goroutine at a time is between `Lock` and `Unlock`. So two do not get in each other's way when they use the same data. | [sync.Mutex](https://pkg.go.dev/sync#Mutex) |
| channel | A way for goroutines to tell each other something. Not the same as the "channel" of Vim. | [Tour: Channels](https://go.dev/tour/concurrency/2) |
| defer | A call that runs only when the function is left, for example `defer s.mu.Unlock()`. | [Effective Go: Defer](https://go.dev/doc/effective_go#defer) |
| embed | Files are built into the program, here the user interface and the Vim scripts. | [Package embed](https://pkg.go.dev/embed) |
