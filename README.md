# vimframe

<p align="center">
  <img src="images/vimframe.png" alt="vimframe artwork: a golden frame floating above the clouds" width="420">
</p>

Vim in its own window, with a file tree. For Windows, Linux and macOS.

vimframe is an early version. The user interface is available in English and
German. This README uses the English names.

## Features

- Runs your installed Vim (the console version) in its own window.
  Vim is not included.
- Your vimrc stays unchanged.
- File tree: open a folder, expand and collapse folders, click a file.
- Tabs for the open files.
- Menu with the usual file actions.
- Color schemes can be picked from a menu.
- Markdown preview on the right, below the editor or in its own window, with
  tabs.
- Reading view: shows a Markdown file formatted in place of Vim.
- Status bar with line, column, encoding, line ending and file type.
- Window title and file tree show the active file.
- User interface in English and German.
- Folder, open files, window and preview come back on the next start.

The connection between vimframe and Vim stays on your machine (`127.0.0.1`,
with a one-time token).

## Requirements

- **Windows** 10 or 11,
  [Vim for Windows](https://www.vim.org/download.php) (tested with 9.2) and
  Microsoft Edge WebView2 (already part of Windows 11)
- **Linux**, described for Ubuntu 24.04 or newer, with GTK 4, WebKitGTK 6.0
  and Vim
- **macOS** 13 or newer, with the built-in Vim or the one from Homebrew

vimframe is used most on Windows. Linux and macOS are less tested.

## Installation

Build it yourself. Step by step for each system:
[Windows](https://r11s.github.io/vimframe/windows.html),
[Linux](https://r11s.github.io/vimframe/linux.html),
[macOS](https://r11s.github.io/vimframe/macos.html), or in short in
[BUILD.md](BUILD.md). There is a build script for each system:
`build-windows.sh` (Git Bash), `build-linux.sh` and `build-macos.sh`.
A ready-made `vimframe.exe` for Windows will be under
"Releases" once there is one.

### The exe is not signed

Windows (SmartScreen) may therefore warn you on first start, and virus
scanners occasionally raise false alarms for programs like this. If you want to
be sure, build it yourself.

You can compare a downloaded file with the SHA-256 checksum that GitHub shows
for the release (PowerShell):

    Get-FileHash vimframe.exe

## Usage

    ./vimframe.exe [files]     # Windows
    ./vimframe [files]         # Linux, macOS

Arguments are passed on to Vim.

### Vim comes first

- vimframe adds no keyboard shortcuts of its own. `Alt` plus a letter goes to
  Vim.
- Open the menu with the mouse, or press and release `Alt` alone, then use `F`,
  `V`, `H` (German: `D`, `A`, `H`) or the arrow keys.

### Mouse

vimframe turns Vim's mouse support on (`mouse=a`) before your vimrc is read:
click to place the cursor, drag to select, use the wheel to scroll. Your vimrc
has the last word. To turn the mouse off, put `set mouse=` there.

### File

| Menu entry | Meaning |
|---|---|
| New File | Creates an empty file |
| Open File … | Opens a file |
| Open Folder … | Shows the folder in the tree and changes to it in Vim (see below) |
| Save | Saves the active file; asks for a name if it has none |
| Save As … | Saves under a new name |
| Close File | Same as the `×` on its tab |
| Exit | Quits vimframe |

### View

| Menu entry | Meaning |
|---|---|
| Explorer | Show or hide the file tree |
| Status Bar | Show or hide the status bar |
| Markdown Preview | Open or close the Markdown preview |
| Preview Position | Right, below the editor or in its own window |
| Refresh | Refresh the file tree |
| Light Color Schemes | Pick a light color scheme |
| Dark Color Schemes | Pick a dark color scheme |
| Colors as in vimrc | Colors as set in your vimrc |
| Language | English or German |

**Help** has one entry, **About vimframe**, which also shows the version number.

On first start, vimframe uses German if your system is set to German, otherwise
English. A choice under **View → Language** applies at once and is remembered.
Vim's own messages and questions follow Vim's language, not vimframe's.

When you switch from one folder to another, all open files are closed first,
and the preview loses its tabs. Vim asks about unsaved changes. If you cancel
there, you stay in the old folder; files you have already answered for are
closed.

### Explorer and tabs

- The narrow strip at the left edge hides (`<`) and shows (`>`) the explorer.
- Drag the divider to change the width of the explorer. Double-click it to
  reset the width.
- `.git` as well as swap, backup and undo files are hidden.
- The tabs show the files open in Vim (buffers, not Vim's tab pages). Click a
  tab to show the file. `×` or the middle mouse button closes it, `●` means
  unsaved. Without `set hidden`, Vim asks as usual when you switch.

### Last session

When you close vimframe, it remembers:

- the open folder
- the open files in the order of their tabs, and the active file
- the cursor position in each file
- size and position of the window, also when maximized
- whether explorer and status bar are visible
- whether the Markdown preview is open, its position and its size, separately
  for Right and Below Editor
- size and place of the preview's own window, also when maximized

The next start restores all of this.

- If you start vimframe with files (`vimframe.exe file.txt`), only these are
  opened. The remembered folder and tabs stay as they were, unless you open a
  folder in that window. The preview settings apply and are remembered as
  usual.
- Files that no longer exist are skipped.
- Unsaved text is not kept. vimframe asks when you close it, as before.
- With several vimframe windows, the one closed last wins.
- Split windows in Vim, expanded subfolders and the tabs of the preview are not
  restored. A restored preview shows the active file if it is a Markdown file.

This is stored in `session.json`, next to `settings.json` (see
[Where settings are stored](#where-settings-are-stored)). Delete it to start
empty.

### Color schemes

- The two scheme menus list the schemes your Vim knows. Schemes with both a
  light and a dark variant appear in both lists. To sort them, a second,
  invisible Vim runs for a moment.
- vimframe remembers your choice in `settings.json`. It then takes precedence
  over the scheme from your vimrc. **Colors as in vimrc** undoes this.
- Title bar, explorer, tabs and status bar turn light or dark to match Vim's
  background.
- vimframe starts Vim with `termguicolors`. To turn this off, put
  `set notermguicolors` in your vimrc.

### Markdown preview

- **View → Markdown Preview** opens or closes the preview. It can be opened
  when the active file is a Markdown file.
- **View → Preview Position** puts it on the **Right** (the default), **Below
  Editor** or into its **Own Window**.
- vimframe remembers all of this, see [Last session](#last-session).
- On the right and below, drag the divider to change the size. Double-click it
  to split in half again.
- Its own window opens in front. Put it where you like, then click into
  vimframe to go on typing; vimframe does not move or resize other windows for
  it. It comes back where you left it; on Wayland only its size is restored.
  When it opens with vimframe's start, the keyboard stays with Vim.
- Switching between its own window and the other two positions starts with
  fresh tabs.
- The keyboard stays with Vim. When you select text in the preview to copy it,
  copy with `Ctrl+C` (`Cmd+C` on macOS); the keyboard then returns to Vim.
- The preview stays with the file it shows, also when you switch to another
  file in Vim.
- Every Markdown file you switch to gets a tab in the preview. Click a tab to
  show that file; this changes only the preview, not Vim. A tab stays until
  you close it there, even if the file is closed in Vim.
- The shown file updates while you type in it and follows the cursor line.
- HTML in the file is shown as text, links cannot be clicked, and images are
  not shown yet.

### Reading view

The tab of a Markdown file has a small page sign behind the name. A click on it
shows the file formatted, in place of Vim. This is for reading only; you edit
in Vim.

- Back to Vim: `Esc`, or the sign again.
- Double-click a paragraph, heading or other block to go back to Vim with the
  cursor there.
- Scroll with the mouse, the arrow keys, `Page Up`, `Page Down`, `Home` and
  `End`. Select text and copy it with `Ctrl+C` (`Cmd+C`).
- No key reaches Vim while the reading view is shown.
- Every tab keeps its view. It is not remembered for the next start.
- When Vim has a question, for example about unsaved changes, the reading view
  makes way for it and returns once you have answered. It also makes way for an
  error message of a menu command.
- It shows the same things as the preview: HTML as text, links that cannot be
  clicked, no images.

### Window

- vimframe draws its own title bar: drag it to move the window, double-click it
  to maximize.
- To use a different Vim, set the environment variable `VIMFRAME_VIM` to its
  full path. The window title shows which Vim is used.
- On some Linux desktops the window position may not be restored.

### Where settings are stored

| System | Folder |
|---|---|
| Windows | `%AppData%\vimframe` |
| Linux | `~/.config/vimframe` |
| macOS | `~/Library/Application Support/vimframe` |

`settings.json` holds the color scheme and the language, `session.json` the
last state.

## Known limitations

- `Ctrl+Shift+6` does not arrive in Vim, use `Ctrl+6`.
- `Ctrl+Tab` arrives as `Tab`.

## How it was made

Code written with the help of AI (Claude), images and icons with the help of AI
(OpenAI or Copilot).
Ideas, decisions and testing on Windows: Rainer Strauss.

## License

MIT, see [LICENSE](LICENSE).

The libraries used have their own licenses, among them:

- [Wails](https://github.com/wailsapp/wails)
- [go-pty](https://github.com/aymanbagabas/go-pty)
- [xterm.js](https://github.com/xtermjs/xterm.js)
  ([license](frontend/vendor/LICENSE.xterm.txt))
- [markdown-it](https://github.com/markdown-it/markdown-it)
  ([license](frontend/vendor/LICENSE.markdown-it.txt))
