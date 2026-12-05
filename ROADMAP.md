# Roadmap

What is planned for vimframe, in the order we intend to do it. Nothing here is a
promise; it is a plan, and it can change.

## Next

1. **macOS Dock icon.** The app bundle `vimframe.app` (built by
   `build-macos.sh`) is meant to show the icon in the Dock and the Finder. This
   still has to be confirmed on a Mac.
2. **Acknowledgements.** A chapter in the README that thanks the projects
   vimframe builds on, one by one, and says what each makes possible. A file
   `THIRD-PARTY-LICENSES.md` with the name, version and license text of the
   parts that are included.
3. **Settings page, like the settings in VS Code.** A page with a search box,
   categories (vimframe, Vim), and for each setting a title, a short
   explanation and its control. A setting you changed is marked, and can be set
   back to what your vimrc says. Nothing is written to your vimrc; a button
   opens it. The menu **Settings** becomes small.
4. **Path to the editor** in the settings: the path to `vim` or `nvim`, checked
   with `--version`. Order: `VIMFRAME_VIM`, the saved path, the automatic
   search.
5. **AI and the developer.** A text about the roles: what the AI does in
   vimframe and what the human does, and who is responsible for what. Honest
   about how the project is made.

## Then

6. **vimframe and other editors.** A short, respectful text in the README about
   how vimframe relates to VS Code and other editors. No rivalry, no ranking:
   say what vimframe is for and that other tools suit other people.
7. **Look of the interface.** The UI does not look good enough yet. Compare it
   with vim-semantic (layout, colors, spacing, fonts, controls), write down the
   differences, then decide together what to improve. Best done before or
   together with the settings page, so both share one design.
8. **Neovim.** One program for Vim and Neovim, not a second one. The steps:
   Neovim in the terminal as a first look, a connection through msgpack-RPC
   instead of Vim's channel, the script `vim/vimframe.vim` for Neovim, help,
   `:TOhtml` and colors, and the documentation. We will support the current
   stable release of Neovim.

## Ideas

Not decided.

- Move and copy files by drag and drop in the explorer.
- More entries in the menu of a tab: close all, close to the right, copy path.
- On macOS, `Cmd+,` for the settings.
- Release 0.2.0, after testing on macOS and Ubuntu.
