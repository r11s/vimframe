# VimFrame

[Deutsch](de/README.md)

Vim or Neovim in its own window, with a file tree, tabs, saved sessions and a reading view for Markdown, HTML and images. It runs your installed Vim or Neovim itself, not an emulation: your vimrc (or init.lua), commands and behavior are the editor's own. For Windows, Linux and macOS.

VimFrame is an early version. The user interface is available in English and
German. This README uses the English names. Where it says "Vim", Neovim works the
same, unless it says otherwise.

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/en/architecture_dark.svg">
  <img src="docs/en/architecture_light.svg" width="780" alt="The three parts: the user interface, the Go program and Vim or Neovim. The Go program calls and gets events from the interface, and talks to Vim or Neovim over two connections.">
</picture>

The window is a web page that shows the terminal of your editor. A small Go
program starts Vim or Neovim, and it and the window call each other. Vim or
Neovim itself does the editing. How the parts work together is described in
[ARCHITECTURE.md](ARCHITECTURE.md).

## Features

- Runs your installed Vim or Neovim (the console version) in its own window.
  Neither is included.
- Your vimrc stays unchanged.
- File tree: open a folder, expand and collapse folders, click a file.
- Tabs for the open files.
- Menu with the usual file actions.
- Color schemes can be picked from a menu.
- Line numbers, the cursor line, and shape and color of the cursor too.
- Cursor and cursor line stay easy to see in every color scheme.
- Reading view: shows a Markdown or HTML file formatted in place of Vim.
- Image files are shown as images, other binary files as hex and ASCII.
- Vim's own help in the browser, easy to read and to search.
- A local web server for the files of one folder (the open one): see your HTML and
  Markdown in the browser as on a real server.
- Print code: File > Show as HTML makes a page of the active file with its colors
  and line numbers, to print or save as PDF in the browser.
- Status bar with Vim's mode, line, column, encoding, line ending and file type.
- Window title and file tree show the active file.
- User interface in English and German.
- Folder, open files and window come back on the next start.

The connection between VimFrame and Vim stays on your machine (`127.0.0.1`,
with a one-time token). The help server and the web server (see below) listen
there too; the web server only after the first **Open in Browser**.

## Thanks

VimFrame is not an editor of its own. The editing is done by Vim, and much of
the rest stands on software that other people wrote and gave away. Each of them
deserves to be named, with what they make possible. What VimFrame adds is the
way these parts are put together: the file tree, the tabs, the reading view,
Vim's help and a web server in the browser, the menus, and the many small things
that make Vim feel at home in a window.

**Vim.** Everything you edit is edited by Vim, with its commands, your plugins
and your own vimrc. Thank you to Bram Moolenaar, who created Vim and looked after
it for more than thirty years, and who died in August 2023. Thank you to the
people who carry it on, among them Christian Brabandt and Ken Takata. Vim is
charityware: if it is useful to you, see `:help uganda` in Vim.

**The window.** [Wails](https://github.com/wailsapp/wails), by Lea Anthony and
its contributors, gives a Go program a native window with a web view on Windows,
Linux and macOS. Without it VimFrame would be three separate programs. Wails and
VimFrame are written in [Go](https://go.dev), thank you to The Go Authors.

**The terminal.** [xterm.js](https://github.com/xtermjs/xterm.js), by its
authors, draws Vim's screen in the window and takes your keys. Vim runs in a
terminal that VimFrame provides: [go-pty](https://github.com/aymanbagabas/go-pty)
by Ayman Bagabas does this on all three systems, with
[creack/pty](https://github.com/creack/pty) by Keith Rarick underneath on Linux
and macOS.

**The reading view.** [markdown-it](https://github.com/markdown-it/markdown-it),
by Vitaly Puzrin, Alex Kocharin and contributors, turns Markdown into a page,
together with its small helper libraries (mdurl, linkify-it, entities, uc.micro,
punycode.js; thank you also to Felix Böhm and Mathias Bynens).
[DOMPurify](https://github.com/cure53/DOMPurify), by Cure53 and contributors,
cleans the HTML so that a file you only want to read cannot run anything.

**Behind the scenes.** Smaller libraries do their work quietly:
[go-ole](https://github.com/go-ole/go-ole) (Yasuhiro Matsumoto),
[godbus/dbus](https://github.com/godbus/dbus),
[u-root](https://github.com/u-root/u-root) and the Go packages
`golang.org/x/sys` and `golang.org/x/crypto`.

The names, versions and license texts are in
[THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md).

If VimFrame is useful to you, these projects deserve your thanks first. A kind
bug report or a few words to their authors cost nothing. And the mistakes in
VimFrame are VimFrame's own, not theirs: please report them
[here](https://github.com/r11s/vimframe/issues), not to them.

## Requirements

- **Windows** 10 or 11,
  [Vim for Windows](https://www.vim.org/download.php) (tested with 9.2) or
  Neovim, and Microsoft Edge WebView2 (already part of Windows 11)
- **Linux**, described for Ubuntu 24.04 or newer, with GTK 4, WebKitGTK 6.0
  and Vim or Neovim
- **macOS** 13 or newer. The Vim that comes with macOS is enough; a Vim from
  Homebrew is optional, and VimFrame uses it first if it is
  installed.

VimFrame runs Vim or Neovim, both tested on Windows, Ubuntu and macOS. You install
the one you want yourself. Vim is started until you choose Neovim in the setting
**Editor**.

VimFrame is used most on Windows. Linux and macOS are less tested.

## Installation

Build it yourself. Step by step for each system:
[Windows](https://r11s.github.io/vimframe/en/windows.html),
[Linux](https://r11s.github.io/vimframe/en/linux.html),
[macOS](https://r11s.github.io/vimframe/en/macos.html), or in short in
[BUILD.md](BUILD.md). There is a build script for each system:
`build-windows.sh` (Git Bash), `build-windows.ps1` (PowerShell),
`build-linux.sh` and `build-macos.sh`.
On Windows, `.\install-windows.ps1` (PowerShell) installs VimFrame for the
current user: a folder, the Start menu entry, on request a shortcut on the
desktop. `sh install-linux.sh` and `sh install-macos.sh` do the same on Linux
(with the entry in the application menu and its icon) and on macOS.

## Usage

    ./vimframe.exe [files]     # Windows
    ./vimframe [files]         # Linux, macOS
    open vimframe.app          # macOS: built by build-macos.sh, with Dock icon

Arguments are passed on to Vim.

### Vim comes first

- VimFrame adds no keyboard shortcuts of its own. `Alt` plus a letter goes to
  Vim.
- Open the menu with the mouse, or press and release `Alt` alone, then use `F`,
  `V`, `H` (German: `D`, `A`, `H`) or the arrow keys.

### Mouse

VimFrame turns Vim's mouse support on (`mouse=a`) before your vimrc is read:
click to place the cursor, drag to select, use the wheel to scroll. Your vimrc
has the last word. To turn the mouse off, put `set mouse=` there.

The mouse works as in Neovim (switch: the setting **Mouse as in Neovim**, on by
default; see [Settings page](#settings-page)). VimFrame also sets `mousemodel=popup_setpos`, so
a right click moves the cursor to the click and opens a small menu of the window
(Cut, Copy, Paste, Delete, Select All, then Open in Browser, Show as HTML and
Reading view) there, and the middle button pastes. Cut,
Copy and Delete are grey without a selection. Copy and Paste use the system
clipboard if your Vim can reach it. The menu is in the language of VimFrame.
Your vimrc has the last word here too, for example `set mousemodel=extend` for
the right button to extend the selection, or a menu `PopUp` of your own, which
Vim then shows itself. Neovim shows the same menu of the window in place of its
own (also one of your own); the setting **Menu of the Right Mouse Button** brings
Neovim's own menu back, after a restart. On a tab, the
middle button closes the file.

With **Mouse as in Neovim** off, Vim uses its own mouse model (`popup` on
Windows, `extend` elsewhere) and has no menu of its own for the right button.
With the setting **Block Middle and Right Mouse Button** you can keep these two
buttons away from Vim. VimFrame remembers the choice in `settings.json`.

### File

| Menu entry | Meaning |
|---|---|
| New File | Creates an empty file |
| New Folder … | Creates a folder in the opened folder (also in the right-click menu of the explorer, there inside the folder you clicked); asks for the name in a small window and refuses names that are paths or already exist (grey while no folder is open) |
| Open File … | Opens a file |
| Open Folder … | Shows the folder in the tree and changes to it in Vim (see below) |
| Open Recent | The last 10 folders, newest first; **Clear List** empties it |
| Save | Saves the active file; asks for a name if it has none |
| Save As … | Saves under a new name |
| Close File | Same as the `×` on its tab |
| Close Folder | Closes all files and the folder (see below) |
| Open in Browser | Shows the active file in the browser, at its address on the web server (see below); grey unless the file is in the opened folder, and for files the browser cannot show (programs, archives) |
| Show as HTML | Vim turns the active file into an HTML page with its colors and the browser shows it, to print or save as PDF (see below) |
| Exit | Quits VimFrame |

### Edit

| Menu entry | Vim command | Meaning |
|---|---|---|
| Undo | `u` | Undoes the last change |
| Redo | `Ctrl+R` | Redoes it |
| Cut | `"+x` | Cuts the selection to the clipboard (grey without a selection) |
| Copy | `"+y` | Copies the selection to the clipboard (grey without a selection) |
| Paste | `"+p` | Pastes the clipboard, also in Insert mode |
| Delete | `x` | Deletes the selection without touching the clipboard |
| Select All | `ggVG` | Selects the whole file |

The entries do what the right-click menu does (see [Mouse](#mouse)), in the mode Vim is
in. Without a clipboard in Vim they use its unnamed register. There are no keys
for them in the window; on macOS the keys `Cmd+Z`, `Cmd+Shift+Z`, `Cmd+X`,
`Cmd+C`, `Cmd+V` and `Cmd+A` do the same (the menu bar of macOS has no Edit menu).

### View

| Menu entry | Meaning |
|---|---|
| Explorer | Show or hide the file tree |
| Status Bar | Show or hide the status bar |
| Refresh | Refresh the file tree (it also does this by itself, see Explorer and tabs) |
| Reading View | Show the file of the tab formatted (Markdown, HTML, SVG, images, binary files) and back to Vim; has a check mark while on, grey if the file has no such view |
| Hex View | Show the file as a table of bytes |

**Help** has four entries: **Vim Help** (see [Vim help](#vim-help)), **Manual** (opens the
manual that comes with the program in your browser, in the language of the window),
**VimFrame Website** (opens this website in your browser, in the same language) and
**About VimFrame**,
which also shows the version number and which build it is, for example
`0.4.0 · 2026-12-06 14:32 · b5c8e91+` (time of the build and commit; a `+` means
files were changed since that commit). The build scripts add this; a plain
`go build` shows only the number.

On first start, VimFrame uses German if your system is set to German, otherwise
English. A choice under **Settings → Language** applies at once and is remembered.
Vim's own messages and questions follow Vim's language, not VimFrame's.

When you switch from one folder to another, all open files are closed first.
Vim asks about unsaved changes. If you cancel there, you stay in the old
folder; files you have already answered for are closed.

**Close Folder** asks the same questions. Then no folder is open, Vim is in your
home folder, and the next start opens no folder either.

**Open Recent** works the same way. The open folder is not listed, and neither
are folders that cannot be found at the moment.

### Settings page

The menu **Settings** has three entries: **Settings …** opens the settings page,
**Open configuration** opens your vimrc (Neovim: init.lua) in a tab, and **Language** switches between English
and German.

The settings page opens in a tab of its own, as in VS Code. It has a search box,
and each setting has a title, a short explanation and its control. A setting you
changed has a bar at its left edge and a **Reset** link. Nothing is written to your
vimrc; the choices are kept in `settings.json`.

| Setting | Meaning |
|---|---|
| Color scheme | The scheme of Vim; the frame follows its colors |
| Adjust Contrast | Cursor and cursor line easy to see, on by default |
| Attributes as in gvim | Bold, italic and underline of the scheme, on by default; Vim only, Neovim shows them by itself |
| Cursor, Blink, Cursor Color | Shape, blinking and color of the cursor |
| Mouse as in Neovim | On by default: a right click opens a menu. Vim only, Neovim behaves this way anyway |
| Ctrl+Click Jumps to Tags | On by default. Off: Ctrl+click on a word does not jump to its tag (without a tags file that only gives the error E433). `Ctrl+]` stays |
| Menu of the Right Mouse Button | By default the menu of the window; **The one of Neovim** keeps Neovim's own menu, drawn in the terminal. Neovim only, Vim has no menu of its own there. Applies after a restart |
| Block Middle and Right Mouse Button | Off by default: if on, these buttons do not go to Vim (see [Mouse](#mouse)) |
| Scroll Bar in the Explorer | On by default: if off, the file list has no vertical bar and still scrolls with the wheel |
| Font, Font Size, Line Spacing | The font of the terminal (a list, or any installed font under "Custom …"), its size (10 to 24 pixels, 15 by default) and the line spacing (1.0 to 1.5). They apply after a restart of VimFrame; the page says so in red |
| Language | English or German |
| Help language | Language of the Vim help: automatic (as in Vim), English or a translation that Vim has. Greyed out without a translation; the help page has the same setting |
| Line Numbers, Relative Numbers, Highlight Cursor Line | `number`, `relativenumber`, `cursorline` |
| Line Wrap, Invisible Characters | `wrap`, `list` |
| Indent, Tab as Spaces | `tabstop` and `shiftwidth`, `expandtab` |
| Ignore Case, Smart Case, Highlight Matches | `ignorecase`, `smartcase`, `hlsearch` |
| Spell Checking | `spell` and `spelllang` |
| Use System Clipboard | `clipboard=unnamedplus`, if this Vim can use the clipboard |
| Editor | Vim or Neovim: which one VimFrame starts. Applies after a restart |
| Path to the editor | The program VimFrame starts (Vim or Neovim, as chosen above), checked with `--version`; empty means VimFrame searches for it. Each editor has its own path. Applies after a restart |

### Explorer and tabs

- The narrow strip at the left edge hides (`<`) and shows (`>`) the explorer.
- Drag the divider to change the width of the explorer. Double-click it to
  reset the width.
- `.git` as well as swap, backup and undo files are hidden.
- The tree refreshes itself when Vim saves a file or runs a shell command
  (`:!...`) and when the window gets the focus again, so changes made by Git, a
  build or the file manager show up. Only changed folders are redrawn. **View →
  Refresh** does it at any time.
- A right click in the explorer opens a menu for what you clicked. On a file:
  **Open**, **Close** (if it is open), **Open in Browser**, **Show as HTML**,
  **Reading view**, **Rename …**, **Delete**, **Copy Path**,
  **Copy Relative Path** and **Reveal in File Explorer** (Finder on macOS,
  **Open Containing Folder** on Linux). On a folder: **New File …** and **New
  Folder …** (created inside that folder, a new file is opened in Vim), **Rename
  …**, **Delete** and the same copy and reveal entries. On the empty part: **New
  File …**, **New Folder …** and **Refresh**. The menu of the web view never
  opens there.
- **Rename** and **Delete** are grey while Vim has the file open (for a folder:
  while a file in it is open), because Vim would not know that it moved or
  vanished. **Delete** moves the entry to the trash of the system after one
  question (Windows recycle bin, macOS Trash through the Finder, on Linux `gio
  trash` or `trash-put`). If the trash fails, VimFrame shows the error and asks
  whether to delete for good. As a Snap or Flatpak, or without such a tool, it
  says that there is no trash and asks about deleting for good. Nothing is ever
  deleted for good without that question.
- The tabs show the files open in Vim (buffers, not Vim's tab pages). Click a
  tab to show the file. `×` or the middle mouse button closes it, `●` means
  unsaved. Without `set hidden`, Vim asks as usual when you switch.
- A right click on a tab opens a small menu with **Close Others**: it shows that
  file and closes all the others. Vim asks about unsaved changes as usual. The
  entry is grey if only one file is open.

### Last session

When you close VimFrame, it remembers:

- the open folder
- the open files in the order of their tabs, and the active file
- the cursor position in each file
- size and position of the window, also when maximized
- whether explorer and status bar are visible

The next start restores all of this.

- If you start VimFrame with files (`vimframe.exe file.txt`), only these are
  opened. The remembered folder and tabs stay as they were, unless you open a
  folder in that window.
- Files that no longer exist are skipped.
- Unsaved text is not kept. VimFrame asks when you close it, as before.
- With several VimFrame windows, the one closed last wins.
- Split windows in Vim, expanded subfolders and the reading view are not
  restored.

This is stored in `session.json`, next to `settings.json` (see
[Where settings are stored](#where-settings-are-stored)). Delete it to start
empty.

### Line numbers and cursor

- The check boxes show what Vim does with the active file. `:set` works as
  always.
- VimFrame remembers your choice in `settings.json`, your vimrc stays unchanged.
  The choice applies to all files, not to help windows.
- **By Mode** shows a block in Normal mode, a bar in Insert mode and an
  underline in Replace mode.
- With **By Mode**, **Block**, **Bar** or **Underline**, cursor shapes set in your vimrc
  (`t_SI`, `t_EI`) are ignored.

### Color schemes

- The setting **Color scheme** lists the schemes your Vim knows, light and dark
  apart. Schemes with both a light and a dark variant appear in both groups. To sort them, a second,
  invisible Vim runs for a moment.
- The scheme `default` has a light and a dark look, as in gvim: black on white
  or white on black. (Vim's own file resets `'background'`, so VimFrame loads
  it itself.) The same goes for any scheme that sets no colors for `Normal`.
  In Neovim, `default` is a different scheme: it is Neovim's own, and the
  scheme that looks like the `default` of Vim is called `vim` there.
- VimFrame remembers your choice in `settings.json`. It then takes precedence
  over the scheme from your vimrc. **Colors as in vimrc** undoes this.
- Title bar, explorer, tabs, status bar and menus take their colors from the
  scheme (surfaces as steps from its background towards its text color, the
  accent from the scheme, text lightened or darkened until it can be read).
  The active tab and the reading view have exactly Vim's background. Without
  `termguicolors` the frame keeps fixed light and dark colors.
- VimFrame starts Vim with `termguicolors`. To turn this off, put
  `set notermguicolors` in your vimrc.
- With **Adjust Contrast** the cursor has the text color of the scheme. The
  color of the cursor line is changed if it is hard to see or too strong. This
  needs `termguicolors`; without the check mark the cursor is white and the
  cursor line is as in the scheme.
- With **Attributes as in gvim** every color scheme looks like in gvim. Some
  schemes, `default` among them, set attributes such as bold tag names and
  attributes in HTML only for the GUI, and a terminal with `termguicolors` takes
  attributes from `cterm=` only. VimFrame copies the GUI attributes there. Your
  vimrc and the scheme files stay unchanged; without the check mark you get the
  plain terminal look of Vim.
- Under **Cursor** you can give the cursor a color of its own: red, orange,
  yellow, green, blue or violet. The character under the cursor has a
  contrasting color. Violet is dark on light schemes and light on dark ones.
  Yellow is hard to see on light schemes. **Default Color** goes back.

### Reading view

**View → Reading View** (also in the right-click menu of the editor and of the
explorer) shows a Markdown, HTML, SVG, image or binary file formatted, in place of
Vim, including changes that are not saved yet. This is for reading only; you edit in Vim.

- Back to Vim: `Esc`, or **View → Reading View** again.
- Markdown: double-click a paragraph, heading or other block to go back to Vim
  with the cursor there.
- Scroll with the mouse, the arrow keys, `Page Up`, `Page Down`, `Home` and
  `End`. Select text and copy it with `Ctrl+C` (`Cmd+C`).
- No key reaches Vim while the reading view is shown.
- Every tab keeps its view.
- When Vim has a question, for example about unsaved changes, the reading view
  makes way for it and returns once you have answered. It also makes way for an
  error message of a menu command.
- Links cannot be clicked. Files over about 1 MB are not shown.

In a **Markdown** file, HTML is shown as text and images are not shown yet.

An **image** file (PNG, JPEG, GIF, WebP, BMP, ICO, AVIF) is shown as soon as
you open it, fitted into the window, with its size in pixels. `Esc` or **View →
Reading View** leads to Vim. The image is read from the file, up to 20 MB. An **SVG**
file is text and opens in Vim; **View → Reading View** shows the drawing. Viewing only: **Save
As** writes what Vim has read, which may differ from the original image.

Another **binary** file (one with NUL bytes) is shown as hex and ASCII as soon as
you open it. This is the saved file, in sections of 64 KB with buttons to move
between them. `Esc` or **View → Reading View** leads to Vim, where you can edit bytes with
`:e ++bin`, then `:%!xxd`, and `:%!xxd -r` before writing. Files that Vim itself
shows as text, such as the list of a ZIP archive, stay as they are.

**View → Hex View** shows any file this way, for example to find hidden characters.
Bytes that are no plain ASCII character are colored: control characters in red,
bytes from `80` on (umlauts, byte order mark, no-break space, zero-width space) in
orange. The font is the one of the terminal. A file that is not saved yet is
shown as it is on disk, with a note.

An **HTML** page is shown with its style sheets, images and fonts, as far as
they lie in the opened folder or in the folder of the file (and below). An
address beginning with `/` counts from the opened folder. For safety:

- No script runs, and forms cannot be sent.
- Nothing is loaded from the internet, so a page using style sheets or fonts
  from there looks different.
- Files over 5 MB are left out.

### Vim help

**Help → Vim Help** opens the help of your Vim in the browser of your system:
the same help files that `:help` shows, as web pages with links between the
topics.

- The input field at the top works like `:help`. Suggestions appear while you
  type, and Enter jumps to the topic.
- **Settings** (top right) change the background (automatic, light or dark),
  the language of the page (automatic, German or English), the language of the
  help texts, the font size and the line height. They are saved. For the page,
  automatic follows the language of the browser.
- The **font size** is **Automatic** or **Fixed**. Automatic measures the font in
  your browser and makes the text as large as a line of 81 characters fits into
  the window, between 10 and 20 pixels, so it follows the width of the window and
  the zoom of the page. With Fixed the size you enter (10 to 28) always applies.
- The help comes from the Vim that VimFrame runs, so it fits its version.
- **Help language** appears if your Vim has a translation, for example the German
  help as a package (`tags-de` in a folder `doc` of your `vimfiles` or `~/.vim`).
  Automatic does what `:help` does and follows `'helplang'` in Vim. You can also
  choose English or the translation. A topic that is not translated stays in
  English.
- `:help` inside Vim stays as it is.
- The server starts when you first open the help and ends with VimFrame. It
  listens on `127.0.0.1` only, usually on port 8467, so bookmarks keep working.
  If another program uses that port, a free one is taken.
- It only reads: the help files of Vim and the `doc` folders of its `runtimepath`
  that have a `tags-xx` file. It writes only its settings, `help.json`.

### Web server

A small web server for your own site, like the one at a hoster. The first
**File → Open in Browser** starts it, and the message at the bottom gives its
address. It ends with VimFrame.

- The folder is the one you have open in VimFrame. If you open another folder,
  a running web server shows it at once. With no folder open there is no web
  server, and **Open in Browser** is grey.
- The folder itself is at `http://localhost:8080/`. If that port is taken, the
  next free one up to 8099 is used; the message at the bottom says which.
- Every sub-folder is a site of its own: `shop/` in the folder is at
  `http://shop.localhost:8080/`. For the browser the site is the root, so links
  such as `/css/style.css` work as they will at the hoster.
- A folder gets its `index.html` (or `index.htm`). Nothing is listed, a missing
  file gives 404.
- **Open in Browser** shows the active file at its address. It is grey unless the
  file is in the opened folder, and the name of a sub-folder may contain
  only letters, digits, `.`, `_` and `-`. Text files of any kind, such as source
  code and logs, are shown as plain text; the entry is grey for binary files
  that the browser would only download (images and PDF are fine).
- A Markdown file is shown as a page, with its local images. HTML in the text
  (for example `<p align="center"><img …></p>`) works as far as it is safe: a
  filter keeps text, images, links, tables and `<details>`, and removes scripts,
  event attributes, styles, forms and frames. Add `?raw` to the address to get
  the text.
- The files are read from the disk, so unsaved changes do not show. Nothing is
  cached, so a saved change shows after a reload.

**Print code:** File > **Show as HTML** has Vim (or Neovim) convert the active file to
HTML, so the page has the colors and line numbers you see, and changes that
are not saved yet. The page opens in the browser, where you print it or save it
as PDF. It works for every file, and the web folder is not needed. Long lines
wrap. For the printer the text is black on white; with a dark color scheme the
syntax colors are left out too, because they are made for a dark background (a
light scheme keeps them). The page is a copy: show it again after a change. The
pages are kept in a temporary folder that VimFrame removes when it quits, so
your project stays clean.

It is a file server: no PHP, no `.htaccess`, no HTTPS. Files and folders whose
name begins with a dot (`.git`, `.env`) are never sent. It listens on `127.0.0.1`
only and answers only to the names `localhost`, `127.0.0.1` and `*.localhost`.
Chrome, Edge and Firefox know `*.localhost` themselves; other browsers depend on
the system.

### Window

- VimFrame draws its own title bar: drag it to move the window, double-click it
  to maximize.
- To use a different Vim, or Neovim, choose the **Editor** and enter its path in
  **Settings → Settings … → Vim → Path to the editor** (or set the environment
  variable `VIMFRAME_VIM`). The window title shows which editor is used.
- On some Linux desktops the window position may not be restored.

### Where settings are stored

| System | Folder |
|---|---|
| Windows | `%AppData%\vimframe` |
| Linux | `~/.config/vimframe` |
| macOS | `~/Library/Application Support/vimframe` |

`settings.json` holds the menu choices (colors, numbers, cursor,
contrast, mouse buttons, language, editor and its path),
`session.json` the
last state, `recent.json` the folders for **Open Recent**, `help.json` the
settings of the help page.

## Known limitations

- `Ctrl+Shift+6` does not arrive in Vim, use `Ctrl+6`.
- `Ctrl+Tab` arrives as `Tab`.

## How it was made

Code and images were made with the help of artificial intelligence.
Ideas, decisions and testing: the developer.

## License

MIT, see [LICENSE](LICENSE).

The libraries used have their own licenses. See [Thanks](#thanks) and
[THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md). The copies in
`frontend/vendor/` come with their license texts.
