# VimFrame: Manual

This manual describes how you work with VimFrame. It does not explain Vim
itself; for that there is `:help` in Vim.

## Contents

- [What VimFrame is](#what-vimframe-is)
- [The first start](#the-first-start)
- [Vim comes first](#vim-comes-first)
- [The window](#the-window)
- [Files and folders](#files-and-folders)
- [Reading view](#reading-view)
- [Vim help in the browser](#vim-help-in-the-browser)
- [Web server](#web-server)
- [Editing in Vim](#editing-in-vim)
- [The settings page](#the-settings-page)
- [Color schemes and language](#color-schemes-and-language)
- [What comes back at the next start](#what-comes-back-at-the-next-start)
- [Settings](#settings)
- [When something does not work](#when-something-does-not-work)

## What VimFrame is

VimFrame shows your installed Vim or Neovim in a window of its own and adds what is useful
around it: a file tree, tabs, a menu, a status bar and a reading view for
Markdown, HTML, images and binary files. There is also a web server for your
pages and a way to print code.

The window runs ordinary Vim or Neovim, the console version. Your vimrc (or init.lua) and your plugins
apply as usual, and VimFrame does not change them. Everything you can do in Vim
you can do here.

VimFrame runs on Windows, Linux and macOS. It is used most on Windows; Linux and
macOS are tested less.

## The first start

Start VimFrame like any program. From a terminal you can also pass files:

```
vimframe.exe notes.md          (Windows)
./vimframe notes.md            (Linux, macOS)
```

Whatever you write after the program name goes to Vim.

At the first start no folder is open. To open one:

- **File → Open Folder …**, or
- click the hint on the left, in the explorer.

Then you see the files on the left. A click opens a file in Vim.

The language is German if your system is set to German, otherwise English. You
can change it under **Settings → Language**.

## Vim comes first

### Keys

VimFrame has no keyboard shortcuts of its own. All keys go to Vim, also `Alt`
with a letter. After a click on the explorer, a tab or the menu, the keyboard
stays with Vim or goes back to it. The only exception is the
[reading view](#reading-view): while it is shown, no key goes to Vim.

### Menu with the keyboard

Press `Alt` alone and let go. Then you choose:

| Key | Effect |
|---|---|
| `F`, `E`, `V`, `S`, `H` | menu **File**, **Edit**, **View**, **Settings** or **Help** |
| arrow keys | move in the menu |
| `Enter` | choose an entry |
| `Esc` | one level back, at the end leave the menu |

In the German user interface the letters are `D`, `B`, `A`, `E` and `H`.

### Vim commands in the menu

To the right of many entries a gray Vim command shows what does the same, for
example `:w` for **Save** or `:set number` for **Line Numbers**. This way you
learn the commands while you work. It is only a hint: entries that exist only in
VimFrame, such as **Open Folder**, have none.

### Mouse

VimFrame turns the mouse on in Vim (`mouse=a`): a click sets the cursor,
dragging selects, the wheel scrolls. This happens before your vimrc, so your
vimrc has the last word. If you do not want the mouse, write `set mouse=` in
your vimrc.

`Shift` with the left button is for Vim as well, not for a selection of the
window: dragging with `Shift` selects just like dragging without it, and a click
with `Shift` selects from the cursor to the place you click (Vim's way to extend
a selection; it needs the mouse model described below, which is the case from
the start). It works the same on Windows, macOS and Linux. Click again with
`Shift` to move the end of the selection.

The mouse works as in Neovim (setting **Mouse as in Neovim**, on from the start). VimFrame also sets `mousemodel=popup_setpos`: a
right click moves the cursor to the click and opens a small menu of the window
there, with Cut, Copy, Paste, Delete and Select All. The entries are those of the
menu **Edit**. Cut, Copy and Delete are grey without a selection; a click inside
a selection keeps it, a click outside ends it. Below them are **Open in
Browser** and **Show as HTML** from the menu **File** and **Reading view** from the
menu **View**: they show the file in another way and are grey if that does
not work for the file. The middle button pastes. Copy and
Paste use the system clipboard if your Vim can reach it, otherwise Vim's own
register. The menu has the language of VimFrame. Your vimrc has the last word,
for example `set mousemodel=extend` if the right button should extend the
selection, or a menu `PopUp` of your own, which Vim then shows itself. Neovim
shows the same menu of the window, in place of its own menu (also one of your
own); the setting **Menu of the Right Mouse Button** can bring Neovim's own menu
back, after a restart. On a tab the middle button still
closes the file.

With **Mouse as in Neovim** off, Vim uses its own mouse model (`popup` on
Windows, `extend` elsewhere) and has no menu for the right button.

With the setting **Block Middle and Right Mouse Button** (see
[The settings page](#the-settings-page)) you keep these two buttons away from Vim. It is off from the start. VimFrame remembers the choice.

## The window

From top to bottom: the title bar, below it the explorer on the left and the tabs
with Vim on the right, and at the very bottom the status bar.

### Title bar

On the left the menu, in the middle the title, on the right the buttons to
minimize, maximize and close. The title shows the active file and which Vim is
running. Dragging moves the window, a double-click maximizes it.

On macOS the three buttons are the round ones at the left, as on a Mac: red
closes, yellow minimizes, green maximizes. The symbols show when the mouse is
over them, and with an inactive window they are grey. The menu moves to the
right to make room.

### Explorer

The explorer shows the open folder as a tree. The active file is marked.

- The narrow strip at the left edge hides (`<`) and shows (`>`) it. **View →
  Explorer** does the same.
- Dragging the divider changes the width, a double-click on it resets it.
- Hidden are the folder `.git` and swap, backup and undo files.
- The tree refreshes itself: when Vim saves a file or runs a shell command
  (`:!…`), and when the VimFrame window gets the focus again, for example after
  a switch to Git Bash or to the file manager. Only what has changed is redrawn;
  opened folders and the selection stay. A program that adds files in the
  background while VimFrame has the focus shows up only then. **View → Refresh**
  reloads the tree at any time.

A right click in the explorer opens a menu for what you clicked. The menu of the
web view never opens there.

| Clicked on | Entries |
|---|---|
| File | **Open**; **Close** if the file is open; **Open in Browser**, **Show as HTML** and **Reading view** (as in the right-click menu of the editor; a file that is not open yet is opened first; **Reading view** exists for Markdown, HTML, SVG and images); **Rename …**; **Delete**; **Copy Path** (full, as the system writes it); **Copy Relative Path** (from the open folder); **Reveal in File Explorer** (**Reveal in Finder** on macOS, **Open Containing Folder** on Linux) |
| Folder | **New File …** and **New Folder …** (created inside the folder you clicked; a new file is empty and opens in Vim at once, existing files are never overwritten); plus **Rename …**, **Delete** and the three entries for the path and the file manager |
| empty part, folder name | **New File …**, **New Folder …** in the open folder, and **Refresh** |

The name is typed into a small window. Names containing `/` or `\`, `.` and `..`,
and names that already exist are refused; the message stays in the window and
the name can be corrected. On Linux the menu opens the folder that holds the
file, without selecting the file.

**Rename** and **Delete** are grey while Vim has the file open (for a folder:
while a file in it is open). Otherwise Vim would not notice that it was moved or
is gone. When renaming, the name without the extension is selected; the entry
stays in the same folder.

**Delete** asks once and then moves the entry to the trash of the system: the
recycle bin on Windows, the Trash through the Finder on macOS (the first time
macOS asks whether VimFrame may control the Finder), `gio trash` or `trash-put`
on Linux. If that fails, VimFrame shows the error and asks whether to delete **for
good** instead. As a Snap or Flatpak, and without one of these tools, there is
no trash that VimFrame can use; the question says so and asks about deleting
for good. Nothing is deleted for good without that question. In the question
**Cancel** has the focus, so the Enter key alone deletes nothing.

### Tabs

The tabs show the files that are open in Vim. They are Vim's **buffers**, not
Vim's tab pages. Files you open with `:e` appear here too.

| Action | Effect |
|---|---|
| Click on the tab | show the file |
| Click on `×` or middle mouse button | close the file |
| Right click on the tab | menu with **Close Others**: shows this file and closes all the others; Vim asks about unsaved changes as usual; grey if only one file is open |
| `●` in the tab | not saved |

If two files have the same name, the folder is shown with them.

### Status bar

On the left it shows Vim's mode, such as Normal, `-- INSERT --` or
`-- VISUAL --`, even if `showmode` is off. On the right are line and column, the
character encoding, the line ending (LF, CRLF or CR) and the file type. Under
**View → Status Bar** you hide it.

### The manual

**Help → Manual** opens this manual in your browser, in the language of the
window. It is the manual of the installed version and needs no internet: it comes
with the program, and VimFrame shows it through its small web server (see
[Web server](#web-server)). The server starts for it if it does not run yet, and
no folder has to be open.

### The website

**Help → VimFrame Website** opens the website of VimFrame in your browser, in the
language of the window.

### Which version is running

**Help → About VimFrame** shows the version number and which build it is: the
date and time of the build and the commit it was built from, for example
`0.4.0 · 2026-12-06 14:32 · b5c8e91+`. A `+` after the commit means that files
were changed since that commit. The build scripts add this (`build-windows.sh`,
`build-windows.ps1`, `build-linux.sh`, `build-macos.sh`). A plain `go build` shows only the version
number.

## Files and folders

### File menu

| Entry | Effect |
|---|---|
| New File | opens an empty file, still without a name |
| New Folder … | creates a folder in the opened folder; the name is typed into a small window. Names containing `/` or `\`, `.` and `..`, and names that already exist are refused. Grey while no folder is open |
| Open File … | opens a file, also outside the folder |
| Open Folder … | shows the folder in the tree, Vim changes to it |
| Open Recent | the last 10 folders, the newest on top |
| Save | saves the active file; without a name it asks for one |
| Save As … | saves under a new name |
| Close File | like `×` on the tab |
| Close Folder | closes all files and the folder |
| Open in Browser | shows the active file in the browser, at its address on the web server ([see below](#web-server)); grey unless the file is in the opened folder, and for files the browser cannot show (programs, archives) |
| Show as HTML | Vim turns the active file into an HTML page with its colors, the browser shows it, to print or as PDF ([see below](#web-server)) |
| Exit | quits VimFrame |

Vim carries out the commands. So you can always use `:w`, `:e` or `:bd` as well.

### Questions

If there are unsaved changes or a swap file, Vim asks as usual. The question
appears in the Vim area; answer it there with the keyboard.

If a file is already visible in a split window, VimFrame jumps there instead of
loading it again.

### Changing folders

If you change from one folder to another, all open files are closed first. If
there are changes, Vim asks. If you cancel there, you stay in the old folder.
Files you have already answered for are closed by then.

**File → Open Recent** changes the same way, without you having to look for the
folder. The open folder is not in the list, and neither is a folder that cannot
be found at the moment, for example on a drive that is not connected. **Clear
List** resets the list.

### Closing the folder

**File → Close Folder** first closes all files, with the same questions as when
changing. After that no folder is open, Vim is in your home folder, and at the
next start no folder is opened either.

### Exit

You quit VimFrame with the `×` at the top right, with **File → Exit** or in Vim
itself, for example with `:qa`. If there are changes, Vim asks. If you cancel,
everything stays open.

### Edit menu

| Entry | Vim command | Effect |
|---|---|---|
| Undo | `u` | undoes the last change |
| Redo | `Ctrl+R` | redoes it |
| Cut | `"+x` | cuts the selection to the clipboard |
| Copy | `"+y` | copies the selection to the clipboard |
| Paste | `"+p` | pastes the clipboard, also in Insert mode |
| Delete | `x` | deletes the selection, the clipboard stays as it is |
| Select All | `ggVG` | selects the whole file |

The entries work in the mode Vim is in now, and they are the same as in the
small menu of the right mouse button. **Cut**, **Copy** and **Delete** need a
selection and are grey without one. If Vim has no access to the system
clipboard, they use its unnamed register.

In the [reading view](#reading-view) only **Copy** works, for text you have
selected there. In a text field of a dialog, the entries work on that text.

There are no keys for these entries in the window, they would take keys from
Vim. On macOS the keys `Cmd+Z`, `Cmd+Shift+Z`, `Cmd+X`, `Cmd+C`, `Cmd+V` and
`Cmd+A` do the same. Vim does not use the `Cmd` key, so nothing is taken from it.
The menu bar of macOS has no menu Edit, only About, Hide and Quit.

## Reading view

The reading view shows a Markdown or HTML file formatted, in the place where Vim
otherwise is, also with changes that are not saved yet. It also shows
[images](#images) and [binary files](#binary-files). It is for reading only;
you write in Vim.

### On and off

For a Markdown, HTML, SVG, image or binary file, **View → Reading view** shows
the reading view (also in the right-click menu of the editor and of the
explorer). It has a check mark while the view is on and is grey for other files.
You get back to Vim with:

- `Esc`,
- **View → Reading view** again, or
- in Markdown, a double-click on a paragraph, a heading or another block. Vim
  then stands with the cursor at that place.

Every tab remembers its view. At the next start all begin with Vim again, except
images and binary files.

### Reading and copying

You scroll with the mouse, the arrow keys, `Page Up`, `Page Down`, `Home` and
`End`. You copy selected text with `Ctrl+C` (macOS: `Cmd+C`). Other keys do
nothing, and none goes to Vim.

### When Vim asks something

If Vim asks something, for example about unsaved changes, the reading view makes
room. After your answer it is back. If a menu command reports an error, you stay
with Vim so that you see the message.

### What it does not show

- Links cannot be clicked.
- Very large files (from about 1 MB) are not shown.
- In Markdown, HTML appears as text, and images are not shown. The
  [web server](#web-server) shows both: there Markdown comes as a finished page
  with images and HTML.

### HTML pages

An HTML page appears with its style sheets, images and fonts, as far as they lie
in the open folder or in the folder of the file (and below). An address that
begins with `/` counts from the open folder.

For your safety, because a page can come from anywhere:

- Scripts do not run, forms cannot be sent.
- Nothing is loaded from the internet. A page that fetches style sheets or fonts
  from there therefore looks different.
- Files over 5 MB are left out.

### Images

If you open an image (PNG, JPEG, GIF, WebP, BMP, ICO, AVIF), the image appears at
once instead of Vim. It is fitted into the window but never enlarged, and below
it is the size in pixels. With `Esc` or **View → Reading view** you get to Vim, and
the tab stays there until you switch the view on again.

An SVG file is text and opens in Vim. **View → Reading view** shows the drawing, also
with changes that are not saved yet.

- The saved file is shown, up to 20 MB.
- It is a pure view. **Save As** writes what Vim has read, and that can differ
  from the original image. To copy an image, better use the file manager.

### Binary files

If you open another binary file, for example a program or a PDF, its content
appears at once as hex and ASCII:

```
00000000  25 50 44 46 2d 31 2e 37  0a 25 e2 e3 cf d3 0a 31  |%PDF-1.7.%.....1|
```

On the left is the position in the file, in the middle 16 bytes, on the right the
same as characters. A dot stands for a byte that is not a readable character.

- The saved file is shown in sections of 64 KB. You page with `«`, `‹`, `›` and
  `»`.
- With `Esc` or **View → Reading view** you get to Vim.
- `Ctrl+A` selects the section shown, `Ctrl+C` copies.
- A file counts as binary if Vim finds null bytes in it. So texts in UTF-16 stay
  text. For ZIP archives (also `.docx`) Vim shows the list of files in them, as
  usual.

With **View → Hex View** you show any file this way, also text and source code.
This helps to find hidden characters that cause problems. Bytes that are not a
plain ASCII character are colored:

- **red:** control characters, for example `0d` (carriage return, CR) and `09`
  (tab). The normal line ending `0a` stays uncolored.
- **orange:** bytes from `80` on, so umlauts and special characters such as the
  byte order mark `ef bb bf`, the no-break space `c2 a0` and the zero-width
  space `e2 80 8b`.

The font is the one of the terminal. The saved file is shown. If Vim has changes
that are not saved yet, a note is shown with it. With `Esc` or the menu entry you
go back to Vim. The file needs a name.

You can change bytes in Vim: `:e ++bin` reads the file unchanged, `:%!xxd`
turns it into the hex form, `:%!xxd -r` back again, then you save.

## Vim help in the browser

**Help → Vim Help** opens the help of your Vim in the browser of your system: the
same help files as with `:help`, as web pages with links between the topics.
`:help` in Vim stays unchanged.

- The input field at the top works like `:help`. Suggestions appear while you
  type, `Enter` jumps to the topic.
- Under **Settings** (top right) you choose the background (automatic, light or
  dark), the language of the page (automatic, German or English), the language of
  the help texts, the font size and the line height. The choice is saved. For the
  page, "automatic" follows the language of the browser.
- The **font size** is **Automatic** or **Fixed**. Automatic measures the font in
  your browser and makes the text as large as a line of 81 characters fits into
  the window, between 10 and 20 pixels. It follows the width of the window and the
  zoom of the page. With Fixed the size you enter (10 to 28) always applies, in
  every window width. A minimum font size that you set in your browser always
  has priority.
- The help comes from the Vim that VimFrame starts, so it fits that version.
- **Help language** exists only if your Vim has a translation, for example the
  German help as a package (`tags-de` in a folder `doc` in `vimfiles` or
  `~/.vim`). "Automatic (as in Vim)" does what `:help` does and follows
  `'helplang'` in Vim. You can also choose English or the translation. A topic
  without a translation stays English. The pages of the translation are named,
  for example, `usr_05.dex`.
- The help only reads: the help files of Vim and the folders `doc` in its search
  path (`runtimepath`) that contain a file `tags-xx`. It writes only its own
  settings, in `help.json`.
- The server starts when you open the help for the first time, and ends with
  VimFrame. It listens on `127.0.0.1` only, mostly on port 8467, so that
  bookmarks keep working. If the port is taken, it uses a free one.

## Web server

A small web server for your own pages, like at a hoster. The first **File →
Open in Browser** starts it, and the message at the bottom gives its address. It
stops when VimFrame quits.

### The folder

- The web server shows the folder that is open in VimFrame. If you open another
  folder, a running web server shows that one at once. With no folder open there
  is no web server, and **Open in Browser** is grey.
- You put your files there: HTML, JS, CSS, images and so on, also in
  sub-folders.

### The addresses

| Folder | Address |
|---|---|
| `<folder>/` | `http://localhost:8080/` |
| `<folder>/shop/` | `http://shop.localhost:8080/` |
| `<folder>/shop/css/style.css` | `http://shop.localhost:8080/css/style.css` |

Every sub-folder is a site of its own. For the browser, `shop` is the root, so
`/css/style.css` points to `<folder>/shop/css/style.css`, exactly as it will later
at the hoster. If port 8080 is taken, VimFrame uses the next free one up to 8099,
and the message at the bottom shows the address.

- A folder shows its `index.html` (or `index.htm`). There is no file list, and
  what is missing gives 404.
- **Open in Browser** shows the active file at its address. It is grey unless the
  file is in the opened folder. A folder name may
  contain only letters, digits, `.`, `_` and `-`, otherwise it does not fit into
  an address. Text files of any kind, for example source code and logs, appear as
  plain text. The entry is grey for binary files that the browser would only
  download (images and PDF are fine).
- The browser shows a Markdown file as a finished page, with its images, also
  with HTML in it, for example `<p align="center"><img …></p>`. A filter lets
  text, images, links, tables and `<details>` through and removes scripts, event
  attributes, styles, forms and frames. With `?raw` at the end of the address you
  get the text.
- The server reads from the disk: you do not see unsaved changes. It keeps
  nothing in a cache, so you see a saved change after a reload.

### Printing code

**File → Show as HTML** makes Vim (or Neovim) convert the active file to HTML. The
page has the colors and line numbers you see in VimFrame, and also changes that
are not saved yet. It opens in the browser, where you print it or save it as PDF.
This works for every file, and no opened folder is needed for it. Long
lines are wrapped.

- For the printer the text is black on white. With a dark color scheme the syntax
  colors are left out too, because they are made for a dark background. A light
  scheme keeps them.
- The page is a copy. After a change you show it again.
- The pages are in a temporary folder that VimFrame removes when it quits. Your
  project stays clean.

### What it is not

No PHP, no `.htaccess`, no HTTPS. Files and folders whose name begins with a dot
(`.git`, `.env`) are never served. It listens on `127.0.0.1` only and answers
only to the names `localhost`, `127.0.0.1` and `*.localhost`.

Chrome, Edge and Firefox know `*.localhost` by themselves. With other browsers it
depends on the system. If it does not work for you, open the folder of the site
itself in VimFrame, then `http://localhost:8080/` is enough.

## Editing in Vim

The most important commands for editing, only for looking up: VimFrame changes
nothing about them, they are Vim's commands. You enter them in Normal mode. With
`Esc` you get back there.

### Command and motion

Vim joins a **command** with a **motion**. You learn a few parts and put them
together.

| Command | Effect |
|---|---|
| `d` | delete |
| `y` | copy (yank) |
| `c` | change (deletes and switches to Insert mode) |

| Motion | Meaning |
|---|---|
| `w` | to the next word |
| `$` | to the end of the line |
| `iw` | the word the cursor is in |
| `i"` | the text in quotation marks |
| `i(` | the text in parentheses |
| `ap` | the paragraph with the empty line after it |

Examples: `dw` deletes a word, `y$` copies to the end of the line, `ciw` changes
the word, `ci"` changes the text in quotation marks. Doubling the command, so
`dd`, `yy` or `cc`, makes it work on the whole line. A number in front repeats:
`3dd` deletes three lines.

### Pasting and undo

| Key | Effect |
|---|---|
| `p`, `P` | paste what was copied or deleted, after or before the cursor |
| `x` | delete one character |
| `D` | delete to the end of the line |
| `u` | undo |
| `Ctrl+R` | redo (after `u`) |
| `.` | repeat the last change |

To type, you switch to Insert mode: `i` before the cursor, `a` after it, `o` a
new line below, `O` above, `I` at the start of the line, `A` at the end of the
line. `Esc` ends it.

### Selecting first

If you prefer to select first, use Visual mode.

| Key | Selects |
|---|---|
| `v` | characters |
| `V` | whole lines |
| `Ctrl+V` | a block (columns) |
| `viw` | the word under the cursor |
| `ggVG` | the whole file |

With the motion keys you enlarge the selection. After that `d` (delete), `y`
(copy) and `c` (change) act on it, `p` replaces it with what was copied, `Esc`
cancels. At the bottom, in the [status bar](#status-bar), you see the mode, for
example `-- VISUAL --`.

This works in a block too: `Ctrl+V`, move down with the arrows, then `I`, type
text, `Esc`. The text appears in all lines of the block. `A` appends it at the
end of the block. If your vimrc has `behave mswin` (often already there on
Windows), `Ctrl+V` is paste, and the block is `Ctrl+Q`.

### Saving and quitting

`:w` saves, `:q` quits, `:wq` does both, `:q!` quits without saving.

### Learning more

- `vimtutor` in the terminal is an exercise of about 30 minutes.
- `:help quickref` is the quick reference, `:help usr_02.txt` the introduction.
  **Help → Vim Help** opens both in the browser as well.

## The settings page

**Settings → Settings …** opens the settings page in a tab of its own, as in
VS Code. It lies over Vim. The `×` of its tab or `Esc` closes it, and so does a
click on a file tab or opening a file from the explorer.

- The search box at the top finds settings by their title, explanation or the
  name of the option. The two names at the left (VimFrame, Vim) jump to their part.
- Each setting has a title, a short explanation and its control, a check box
  or a list.
- A setting you changed has a bar at its left edge and a **Reset** link that
  takes your choice back.
- VimFrame remembers your choices in `settings.json`, and your vimrc stays
  unchanged. **Open configuration** (the button, and **Settings → Open configuration**)
  opens the vimrc (Neovim: `init.lua`) in a tab, so you can edit it yourself. Without a choice the vimrc decides.
- **Settings → Language** is the same list as on the page.

The settings of VimFrame:

| Setting | Effect |
|---|---|
| Language | German or English |
| Help language | the language of the Vim help: automatic (as in Vim), English or a translation that Vim has; greyed out without a translation, the help page has the same setting |
| Color scheme | the scheme of Vim; the frame follows its colors |
| Adjust Contrast | cursor and cursor line easy to see, on from the start |
| Attributes as in gvim | bold, italic and underline of the scheme, on from the start; Vim only, Neovim shows them by itself |
| Cursor | shape: as in vimrc, by mode, block, bar or underline |
| Blink | the cursor blinks (with an own shape) |
| Cursor Color | red, orange, yellow, green, blue or violet |
| Mouse as in Neovim | right click opens a menu, on from the start; Vim only, Neovim behaves this way anyway |
| Ctrl+Click Jumps to Tags | on from the start; off: Ctrl+click and `g` and click on a word do not jump to its tag (without a tags file that only gives the error E433); `Ctrl+]` stays; a mapping in the vimrc has priority |
| Menu of the Right Mouse Button | **The one of VimFrame** (from the start) or **The one of Neovim**, which Neovim draws in the terminal; Neovim only, Vim has no menu of its own in the terminal; applies after a restart |
| Block Middle and Right Mouse Button | off from the start: these buttons go to Vim |
| Scroll Bar in the Explorer | on from the start; off: no vertical bar in the file list, the wheel still scrolls |
| Font | the font of the terminal: a list, or under "Custom …" the name of any installed font; Cascadia Mono from the start |
| Font Size | 10 to 24 pixels, 15 from the start |
| Line Spacing | 1.0 to 1.5 times the line height, 1.0 from the start; with more than 1.0 lines and block characters can show small gaps |

The settings of Vim:

| Setting | Option |
|---|---|
| Line Numbers | `number` |
| Relative Numbers | `relativenumber` |
| Highlight Cursor Line | `cursorline` |
| Line Wrap | `wrap` |
| Invisible Characters | `list` |
| Indent | `tabstop` and `shiftwidth` (2, 4 or 8) |
| Tab as Spaces | `expandtab` |
| Ignore Case | `ignorecase` |
| Smart Case | `smartcase` |
| Highlight Matches | `hlsearch` |
| Spell Checking | `spell` and `spelllang` (off, English, German) |
| Use System Clipboard | `clipboard=unnamedplus`, only if this Vim can use the clipboard |

The settings **Editor** and **Path to the editor** are the first ones in the Vim part. They are not options of Vim but choose the program VimFrame starts; see [Which Vim is used](#which-vim-is-used).

- The check boxes show what Vim does for the active file. `:set` works as usual,
  and the page shows the result.
- A choice applies to all files, not to help windows.

Under **Cursor** there are:

- **As in vimrc**: VimFrame does not interfere.
- **By Mode**: block in Normal mode, vertical bar in Insert mode, underline in
  Replace mode.
- **Block**, **Bar** or **Underline**: this shape in every mode.
- **Blink**, together with one of the two own shapes.

With an own shape, cursor shapes from the vimrc (`t_SI`, `t_EI`) are ignored.

Also under **Cursor** you choose the color: **Red**, **Orange**, **Yellow**,
**Green**, **Blue** or **Violet**. The character under the cursor is shown in a
contrasting color. Violet is dark in light color schemes and light in dark ones.
Yellow is hard to see in light color schemes. **Default Color** cancels the
choice. The color applies to all schemes and every cursor shape.

The colors of the cursor and of the cursor line are described under
[Contrast](#contrast).

## Color schemes and language

### Color schemes

- The setting **Color scheme** lists the schemes your Vim knows, light ones and
  dark ones apart. Schemes with a light and a dark variant are in both groups.
- The scheme `default` comes in a light and a dark look, as in gvim: black on
  white or white on black. The same goes for any scheme that sets no colors for
  `Normal`. In Neovim, `default` is a different scheme: it is Neovim's own, and
  the scheme that looks like the `default` of Vim is called `vim` there.
- VimFrame remembers your choice. It then applies before the scheme from the
  vimrc.
- **Colors as in vimrc** cancels the choice.
- Title bar, explorer, tabs, status bar and menus take their colors from the
  scheme: the surfaces are steps from its background towards its text color, the
  accent (the line over the active tab, links) comes from the scheme too, and
  text is lightened or darkened until it can be read. The active tab and the
  reading view have exactly the background of Vim. Without `termguicolors` the
  frame keeps fixed light and dark colors.

VimFrame starts Vim with `termguicolors`. If you do not want that, write
`set notermguicolors` in your vimrc.

### Contrast

The setting **Adjust Contrast** is on from the start:

- The cursor has the text color of the color scheme. On a light background it is
  dark, on a dark one light.
- The cursor line keeps the color of the scheme if it fits well. If it is too
  weak or too strong, VimFrame adjusts it.

Without the check mark the cursor is white and the cursor line as in the scheme.
Your vimrc stays unchanged. Without `termguicolors` nothing is adjusted.

The setting **Attributes as in gvim** is on from the start as well. Some color
schemes, `default` among them (also when your vimrc chooses none), set some
attributes only for the GUI, for example bold tag names and attributes in HTML. A
terminal with `termguicolors` takes attributes from `cterm=` only. VimFrame copies
the GUI attributes there, so every color scheme looks like in gvim. Your vimrc and
the scheme files stay unchanged. Without the check mark you get the plain terminal
look of Vim.

### Language

The setting **Language** (also **Settings → Language**) switches between German
and English. The choice applies at once and stays saved. The messages and questions of Vim itself follow the
language of Vim, not that of VimFrame.

## What comes back at the next start

- the open folder
- the open files in the order of the tabs (at most 100) and the active file
- the cursor position in every file
- size and place of the window, also maximized
- whether the explorer and the status bar are visible

Not restored are split windows in Vim, expanded sub-folders and the reading view.
Unsaved text is not kept, which is why Vim asks when quitting.

Note:

- If you start VimFrame with files (`vimframe.exe file.txt`), only these are
  opened. The remembered folder and the tabs stay as they were, unless you open a
  folder in this window.
- Files that no longer exist are skipped.
- With several windows of VimFrame, the one closed last wins.

## Settings

### Where they are saved

| System | Folder |
|---|---|
| Windows | `%AppData%\vimframe` |
| Linux | `~/.config/vimframe` |
| macOS | `~/Library/Application Support/vimframe` |

| File | Content |
|---|---|
| `settings.json` | your choices in the menu: colors, numbers, cursor, contrast, mouse buttons, language, editor and its path |
| `session.json` | the last state |
| `recent.json` | the folders for **File → Open Recent** |
| `help.json` | the settings of the help page (background, language of the page, help language, font size, line height) |

If you want to start completely empty, delete `session.json` while VimFrame is
not running.

### Which Vim is used

VimFrame runs Vim or Neovim, as chosen in the setting **Editor**. Both work the
same way in the window; the rest of this manual says "Vim" for either. For Neovim
the search below is the same, with these places: `Program Files\Neovim\bin` and
`%LocalAppData%\Programs\Neovim\bin` (Windows), the Homebrew folders (macOS), and
the search path (`nvim`). Each editor has its own saved path.

VimFrame looks for Vim in this order:

1. the environment variable `VIMFRAME_VIM` (full path to Vim)
2. the path saved on the settings page (setting **Path to the editor**), if the file is
   still there
3. Windows only: `Program Files\Vim`, then `Program Files (x86)\Vim`, each time
   the highest version
4. macOS only: `/opt/homebrew/bin` and `/usr/local/bin` (Homebrew), before
   `PATH`. The Vim of Homebrew is preferred to the one of macOS. A program started from the Dock or the Finder gets
   a short `PATH` without Homebrew.
5. the search path (`PATH`)

Which Vim is running is shown in the window title. For another Vim, enter its
path in the setting **Path to the editor** and restart VimFrame. To change between
Vim and Neovim, choose the **Editor** and restart VimFrame.

The settings **Editor** and **Path to the editor** (**Settings → Settings … → Vim**):

- The field is empty by default and shows what VimFrame finds on its own
  ("Automatic: …"). **Browse …** opens a file dialog.
- A path is checked with `--version` before it is saved. If it is not the chosen
  editor (for example Neovim while Vim is chosen), if the file does not exist or
  the program does not start, a message says so and nothing is saved.
- The line below the field shows the version of the editor. If `VIMFRAME_VIM` is set, it
  wins over the saved path, and the line says so.
- **Reset** (or an empty field) goes back to the automatic search.
- The path applies after the next start of VimFrame; the line below the field
  says so. It is kept in `settings.json`.

### Connection to Vim

VimFrame and Vim talk over a connection that does not leave your computer
(`127.0.0.1`, with a one-time key). The server of the Vim help also listens on
`127.0.0.1` only.

## When something does not work

| Problem | What to do |
|---|---|
| Vim is not found | Install Vim or Neovim or set **Path to the editor** in the settings (or `VIMFRAME_VIM`) |
| The Vim help does not open | Check that your Vim comes with its help (`:help` in Vim) and that VimFrame is connected to Vim. If only the browser did not open, the address is in the message; open it by hand. |
| "Show as HTML" says `:TOhtml` is missing | Your Vim has not loaded the standard plugin (for example it was started with `--noplugin`). Check in Vim whether `:TOhtml` works (only Vim; Neovim loads its converter itself). |
| The browser shows nothing after "Show as HTML" | If the message has an address, open it by hand. Otherwise check that the browser of the system starts. |
| **View → Reading view** is grey | It exists only for Markdown, HTML, images and binary files (for example the ending `.md`, `.html`, `.png`, `.svg` or the matching file type) |
| The mouse is in the way | `set mouse=` in the vimrc |
| The colors look wrong | Choose **Colors as in vimrc** or `set notermguicolors` |
| The tree does not show a new file | **View → Refresh** |
| Vim ended with an error | The window stays open so that you can read the message. Close it afterwards. |

### Known limitations

- `Ctrl+Shift+6` does not reach Vim, use `Ctrl+6`.
- `Ctrl+Tab` arrives as `Tab`.
- On some Linux desktops the position of the window does not come back. Under Wayland a program may not place its own window; the desktop decides.
