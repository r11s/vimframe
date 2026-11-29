# vimframe

<p align="center">
  <img src="images/vimframe.png" alt="vimframe artwork: a golden frame floating above the clouds" width="420">
</p>

Vim in its own Windows window, with a file tree.

vimframe is an early version. **The user interface is in German.** This README
gives menu names as they appear on screen, with the English meaning in
parentheses.

## Features

- Runs your installed `vim.exe` (the console version) in its own window.
  Vim is not included.
- Your vimrc stays unchanged.
- File tree: open a folder, expand and collapse folders, click a file.
- Tabs for the open files.
- Menu with the usual file actions.
- Color schemes can be picked from a menu.
- Markdown preview in a separate window, with tabs.
- Status bar with line, column, encoding, line ending and file type.
- Window title and file tree show the active file.

The connection between vimframe and Vim stays on your machine (`127.0.0.1`,
with a one-time token).

## Requirements

- Windows 10 or 11
- [Vim for Windows](https://www.vim.org/download.php), tested with 9.2
- Microsoft Edge WebView2 (already part of Windows 11)

## Installation

Build it yourself, see [BUILD.md](BUILD.md), or download a ready-made
`vimframe.exe` from "Releases" once there is one.

### The exe is not signed

Windows (SmartScreen) may therefore warn you on first start, and virus
scanners occasionally raise false alarms for programs like this. If you want to
be sure, build it yourself.

You can compare a downloaded file with the SHA-256 checksum that GitHub shows
for the release (PowerShell):

    Get-FileHash vimframe.exe

## Usage

    ./vimframe.exe [files]

Arguments are passed on to Vim.

### Vim comes first

- vimframe adds no keyboard shortcuts of its own. `Alt` plus a letter goes to
  Vim.
- Open the menu with the mouse, or press and release `Alt` alone, then use `D`,
  `A`, `H` or the arrow keys.

### Datei (File)

| Menu entry | Meaning |
|---|---|
| Neue Datei | New file: creates an empty one |
| Datei öffnen … | Open file |
| Ordner öffnen … | Open folder: shows it in the tree and changes to it in Vim (see below) |
| Speichern | Save the active file; asks for a name if it has none |
| Speichern unter … | Save as |
| Datei schliessen | Close file, same as the `×` on its tab |
| Beenden | Quit |

### Ansicht (View)

| Menu entry | Meaning |
|---|---|
| Explorer | Show or hide the file tree |
| Statusleiste | Show or hide the status bar |
| Markdown-Vorschau | Open or close the Markdown preview |
| Aktualisieren | Refresh the file tree |
| Helle Farbschemas | Light color schemes |
| Dunkle Farbschemas | Dark color schemes |
| Farben wie in der vimrc | Colors as set in your vimrc |

**Hilfe (Help)** has one entry, **Über vimframe** (About), which also shows
the version number.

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

### Color schemes

- The two scheme menus list the schemes your Vim knows. Schemes with both a
  light and a dark variant appear in both lists. To sort them, a second,
  invisible Vim runs for a moment.
- vimframe remembers your choice in `%AppData%\vimframe\settings.json`. It then
  takes precedence over the scheme from your vimrc. **Farben wie in der vimrc**
  undoes this.
- Title bar, explorer, tabs and status bar turn light or dark to match Vim's
  background.
- vimframe starts Vim with `termguicolors`. To turn this off, put
  `set notermguicolors` in your vimrc.

### Markdown preview

- **Ansicht → Markdown-Vorschau** opens a separate window. It is available when
  the active file is a Markdown file. vimframe and the preview are placed side
  by side, each on half of the screen. When you close the preview, vimframe
  gets its previous size and position back.
- Every Markdown file you switch to gets a tab in the preview. The tab stays
  until you close it there, even if the file is closed in Vim. Clicking a tab
  changes only the preview, not Vim.
- With **Festhalten** (pin) checked, the preview no longer follows Vim to other
  files.
- The preview updates while you type and follows the cursor line.
- HTML in the file is shown as text, links cannot be clicked, and images are
  not shown yet.

### Window

- vimframe draws its own title bar: drag it to move the window, double-click it
  to maximize.
- To use a different `vim.exe`, set the environment variable `VIMFRAME_VIM`.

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
