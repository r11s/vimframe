# Roadmap

What is planned for vimframe, in the order we intend to do it. Nothing here is a
promise; it is a plan, and it can change.

## Next

1. **Look of the interface.** The interface does not look inviting enough yet.
   The colors of the frame now follow the color scheme (first step done, being
   tested). Next: the colors of selections, menus and errors, then layout, fonts
   and spacing. The method comes from the VS Code theme VimSem.
2. **Settings page, like the settings in VS Code.** A page with a search box,
   categories (vimframe, Vim), and for each setting a title, a short
   explanation and its control. A setting you changed is marked, and can be set
   back to what your vimrc says. Nothing is written to your vimrc; a button
   opens it. The menu **Settings** becomes small.
3. **Path to the editor** in the settings: the path to `vim` or `nvim`, checked
   with `--version`. Order: `VIMFRAME_VIM`, the saved path, the automatic
   search.
4. **AI and the developer.** A text about the roles: what the AI does in
   vimframe and what the human does, and who is responsible for what. Honest
   about how the project is made.

## Then

5. **vimframe and other editors.** A short, respectful text in the README about
   how vimframe relates to VS Code and other editors. No rivalry, no ranking:
   say what vimframe is for and that other tools suit other people.
6. **Neovim.** One program for Vim and Neovim, not a second one. The steps:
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
