// app.js: the main script of the window. It connects all parts of the user
// interface with each other and with the Go program.
//
// The other files each do one thing (tree.js the file tree, tabs.js the tabs,
// menu.js the menu, ...) and get what they need from here. Calls to Go and
// events from Go go through backend.js.
//
// Parts, from top to bottom: terminal, explorer and status bar, folder, tabs and
// reading view, color schemes, status, menu, language, start.

import * as backend from "./backend.js";
import { createTree } from "./tree.js";
import { createMenuBar } from "./menu.js";
import { createTitleBar } from "./titlebar.js";
import { createSash } from "./sash.js";
import { createTabs } from "./tabs.js";
import { showPopup } from "./popup.js";
import { createReading } from "./reading.js";
import { createStatusBar } from "./statusbar.js";
import { createSettings } from "./settings.js";
import { shiftMouse } from "./mouse.js";
import { frameColors } from "./frame.js";
import { resolveFont } from "./terminalfont.js";
import { language, languages, systemLanguage, t, useLanguage } from "./i18n.js";

// First the language of the system; a saved one follows shortly (startLanguage).
useLanguage(systemLanguage());

// macOS: the window buttons are the three round ones at the left (style.css).
// Set at once, so the bar does not show the other order for a moment.
if (/Mac/.test(navigator.platform)) document.body.classList.add("mac");

// --- Terminal ---
//
// xterm.js draws what Vim prints and turns keys into what a terminal sends.
// The default font; the saved choice follows before Vim starts (startView).
const firstFont = resolveFont({});
const term = new Terminal({
  fontFamily: firstFont.family,
  fontSize: firstFont.size,
  lineHeight: firstFont.lineHeight,
  cursorWidth: 2, // for the bar in Insert mode
  // Vim scrolls by itself. Without own history there is also no space taken for
  // a scroll bar.
  scrollback: 0,
});
const fit = new FitAddon.FitAddon();
term.loadAddon(fit);

const box = document.getElementById("terminal");
term.open(box);
fit.fit();
// Shift+mouse is for Vim, not for a selection of xterm.js (mouse.js).
shiftMouse(term);

// The hex view uses the font of the terminal.
document.documentElement.style.setProperty("--terminal-font", term.options.fontFamily);
document.documentElement.style.setProperty("--terminal-size", term.options.fontSize + "px");

// Output arrives as Base64, xterm.js decodes the UTF-8 bytes itself.
backend.onOutput(data => {
  term.write(Uint8Array.from(atob(data), c => c.charCodeAt(0)));
});
// Keys go to Vim, a new size too.
term.onData(backend.write);
term.onResize(size => backend.resize(size.cols, size.rows));
new ResizeObserver(() => fit.fit()).observe(box);
// The keyboard belongs to Vim, unless the reading view lies over it (see
// below). Everything that hands the keyboard back calls this.
const focusEditor = () => settings.visible() ? settings.focus() : reading.visible() ? reading.focus() : term.focus();
// The middle button pastes and the right button opens Vim's menu (see
// vim/vimframe.vim), so both go to Vim. The menu View can block them
// (view.blockButtons). The web view opens no menu of its own over the terminal
// in any case. The capture phase (true) comes before xterm.js.
const stopOtherButton = e => {
  if (!view.blockButtons || (e.button !== 1 && e.button !== 2)) return;
  e.preventDefault();
  e.stopPropagation();
};
for (const type of ["mousedown", "mouseup", "auxclick"]) {
  box.addEventListener(type, stopOtherButton, true);
}
// Always, also when the buttons go to Vim: the menu would lie over Vim. It can
// also come from the keyboard (menu key), so no button check.
box.addEventListener("contextmenu", e => {
  e.preventDefault();
  e.stopPropagation();
}, true);
// Beside and below Vim's whole lines and columns a margin remains. A click
// there shall not take the keyboard away from Vim.
box.addEventListener("mousedown", e => {
  if (e.target.closest(".xterm")) return;
  e.preventDefault();
  term.focus();
});

// --- Explorer with the file tree, status bar ---
//
// $ is short for document.getElementById.
const $ = id => document.getElementById(id);
// showMessage shows a line of text at the bottom, "" removes it.
// info: a note, not an error (no red).
const showMessage = (text, info = false) => {
  $("message").textContent = text;
  $("message").classList.toggle("info", info);
};
// showError shows an error there. Used as .catch(showError) for calls to Go.
const showError = err => showMessage(String(err.message || err));

// The tree itself is in tree.js. It gets the functions it needs from here.
const tree = createTree($("tree"), {
  list: backend.listFolder,
  open: path => { showMessage(""); backend.openFile(path).catch(showError); },
  onError: showError,
});
backend.onActiveFile(tree.setActive);
// The tree follows what happens: Vim has written a file or run a shell command
// (vim:written), and the window gets the focus again (a program may have changed
// files meanwhile). Several reasons at once give one reading.
let refreshTimer = 0;
const refreshTree = () => {
  clearTimeout(refreshTimer);
  refreshTimer = setTimeout(() => { if (folderOpen) tree.refresh(); }, 150);
};
backend.onWritten(refreshTree);
window.addEventListener("focus", refreshTree);
backend.onError(showError);

// After every click on the left the keyboard shall be back with the editor.
$("sidebar").addEventListener("click", () => focusEditor());
// The narrow strip on the left shows and hides the explorer.
const toggle = $("explorer-toggle");
// showExplorer shows or hides the file tree.
function showExplorer(shown) {
  $("sidebar").hidden = !shown;
  const text = t(shown ? "hideExplorer" : "showExplorer");
  toggle.textContent = shown ? "<" : ">";
  toggle.title = text;
  toggle.setAttribute("aria-label", text);
  reportLayout();
}
// showStatusBar shows or hides the status bar.
function showStatusBar(shown) {
  $("statusbar").hidden = !shown;
  reportLayout();
}
// What is visible is remembered, but only once the last session is restored.
let restored = false;
// reportLayout tells Go what is visible, for the next start.
function reportLayout() {
  if (!restored) return;
  backend.setLayout(!$("sidebar").hidden, !$("statusbar").hidden).catch(showError);
}
showExplorer(true);
toggle.addEventListener("mousedown", e => e.preventDefault());
toggle.addEventListener("click", () => { showExplorer($("sidebar").hidden); focusEditor(); });
createSash($("sash"), $("sidebar"));
// As long as no folder is open, a click on the hint opens the dialog.
$("folder-name").addEventListener("click", () => { if (!folderOpen) chooseFolder(); });

let folderOpen = false;
let folderPath = ""; // of the opened folder

// --- Folder ---
//
// showFolder shows the folder name and loads the tree. folder comes from Go
// (name, path, warning).
function showFolder(folder) {
  folderOpen = true;
  folderPath = folder.path;
  showExplorer(true);
  $("folder-name").className = "";
  delete $("folder-name").dataset.i18n; // the hint is gone
  $("folder-name").textContent = folder.name;
  $("folder-name").title = folder.path;
  showMessage(folder.warning);
  refreshRecent();
  return tree.load();
}
// showNoFolder shows the hint again, as before a folder was opened.
function showNoFolder() {
  folderOpen = false;
  folderPath = "";
  $("folder-name").className = "empty";
  $("folder-name").dataset.i18n = "openFolderHint";
  $("folder-name").textContent = t("openFolderHint");
  $("folder-name").removeAttribute("title");
  tree.clear();
  refreshRecent();
}
// Vim has closed all files and changed to another folder, or the folder is
// closed (no path).
backend.onFolder(folder => {
  if (folder.path) showFolder(folder).catch(showError);
  else showNoFolder();
});

// closeFolder closes the folder (menu).
async function closeFolder() {
  showMessage("");
  try {
    // false: Vim closes the files first (onFolder).
    if (await backend.closeFolder()) showNoFolder();
  } catch (err) {
    showError(err);
  }
  focusEditor();
}

// openFolder opens the folder that ask() returns.
async function openFolder(ask) {
  showMessage("");
  try {
    // null: cancelled, or Vim closes the files first (onFolder).
    const folder = await ask();
    if (folder) await showFolder(folder);
  } catch (err) {
    showError(err);
    refreshRecent(); // the folder may be gone
  }
  focusEditor();
}
// chooseFolder shows the folder dialog (menu and hint).
const chooseFolder = () => openFolder(backend.chooseFolder);

// --- Folders opened last ---
//
// The menu is built at once, so the list is fetched in advance: after a change
// of folder, and when the window gets the focus (another window of VimFrame may
// have changed it).
let recent = [];
function refreshRecent() {
  backend.recentFolders().then(list => { recent = list || []; }).catch(showError);
}
window.addEventListener("focus", refreshRecent);
// recentMenu: the entry "Open Recent" of the File menu.
const recentMenu = () => !recent.length ? { text: t("openRecent"), enabled: false } : {
  text: t("openRecent"),
  items: [
    ...recent.map(path => ({ text: path, run: () => openFolder(() => backend.openRecent(path)) })),
    { separator: true },
    { text: t("clearRecent"), run: call(() => backend.clearRecent().then(refreshRecent)) },
  ],
};

// --- Tabs and reading view ---
//
// What the tabs show always comes from Vim.
const showBuffer = nr => { showMessage(""); settings.hide(); backend.showBuffer(nr).catch(showError); };
const tabs = createTabs($("tabs"), {
  show: showBuffer,
  close: nr => { showMessage(""); backend.closeBuffer(nr).catch(showError); },
  closeOthers: nr => { showMessage(""); backend.closeOtherBuffers(nr).catch(showError); },
  onDone: () => focusEditor(),
  settings: { close: () => settings.hide() },
});
let buffers = { list: [] };
// drawTabs draws only if something has changed, so no click gets lost on a
// replaced tab.
let drawn = "";
function drawTabs(always) {
  const list = buffers.list || [];
  // With the settings page open its tab is the active one.
  const open = settings.visible();
  const state = JSON.stringify([list, buffers.current, open]);
  if (!always && state === drawn) return;
  drawn = state;
  tabs.update({ list, current: open ? 0 : buffers.current, settings: open ? t("menuSettings") : "" });
}
// A formatted Markdown or HTML file, an image or a hex table in place of Vim
// (reading.js).
const reading = createReading({
  panel: $("reading"), body: $("reading-body"), frame: $("reading-page"),
  box: $("reading-image"), image: backend.imageFile,
  table: $("reading-hex"), section: backend.fileSection,
  resource: backend.pageResource,
  copy: text => backend.copy(text).catch(showError),
  read: nr => backend.read(nr).catch(showError),
  jump: (nr, line) => backend.goToLine(nr, line).catch(showError),
  focusTerminal: () => term.focus(),
  onChange: () => drawTabs(),
});
backend.onReading(message => reading.setText(message));
backend.onBusy(state => reading.setBusy(state));

// Vim reports the open files: update the reading view and the tabs. If Vim
// goes to another file (the explorer, :e), the settings page makes room.
backend.onBuffers(state => {
  if (state.current !== buffers.current) settings.hide();
  buffers = state;
  reading.setBuffers(state);
  drawTabs();
});

// --- Color schemes ---
//
// The list and the choice come from Vim.
let colors = { light: [], dark: [], choice: "" };
let scheme = "";
let theme = "light";
backend.onColors(state => { colors = state; settings.refresh(); });

// --- Line numbers and cursor ---
//
// view is the own choice from the menu ({}: as in the vimrc), vimView is what
// Vim reports. Numbers and cursor line are applied by Vim, the cursor here.
let view = {};
let vimView = { number: false, relativeNumber: false, cursorLine: false, mode: "n" };
// applyCursor sets shape and blinking of the own choice. Without one the
// defaults apply, and Vim may change them (escape sequence "CSI n SP q"). The
// colors come from Vim, none means the defaults (a white cursor).
function applyCursor() {
  const mode = view.cursor === "mode" ? vimView.mode : "";
  // A fixed shape of the choice, or the shape of the mode.
  const fixed = ["block", "bar", "underline"].includes(view.cursor) ? view.cursor : "";
  const style = fixed || (mode.startsWith("i") ? "bar" : mode.startsWith("R") ? "underline" : "block");
  const blink = !!view.cursor && !!view.cursorBlink;
  if (term.options.cursorStyle !== style) term.options.cursorStyle = style;
  if (term.options.cursorBlink !== blink) term.options.cursorBlink = blink;
  const colors = vimView.cursorColor
    ? { cursor: vimView.cursorColor, cursorAccent: vimView.cursorText } : {};
  const now = term.options.theme || {};
  if (now.cursor !== colors.cursor || now.cursorAccent !== colors.cursorAccent) {
    term.options.theme = colors;
  }
}
// With an own choice, shapes sent by Vim are ignored. Only "0" passes: it takes
// back what was set before.
term.parser.registerCsiHandler({ intermediates: " ", final: "q" },
  params => !!view.cursor && params[0] !== 0);
// useView takes over a choice.
function useView(choice) {
  view = choice || {};
  // The scroll bar of the explorer (style.css): on unless switched off.
  $("tree").classList.toggle("no-scrollbar", view.explorerScrollbar === false);
  if (view.cursor) term.write("\x1b[0 q");
  applyCursor();
}
// chooseView takes over a click in the menu and saves it.
function chooseView(choice) {
  useView(choice);
  return backend.setView(choice);
}
// --- Settings page ---
//
// settings.js builds it. Every change goes through chooseView or the backend, and
// the page shows what comes back (status, colors).
const settings = createSettings({
  panel: $("settings"),
  state: () => ({ view, vimView, colors, scheme, theme, started: startedView }),
  choose: chooseView,
  setColors: backend.setColors,
  setLanguage: backend.chooseLanguage,
  openVimrc: backend.openVimrc,
  helpLanguage: { info: backend.helpLanguage, set: backend.setHelpLanguage },
  vim: { info: backend.vimInfo, set: backend.setVimPath, choose: backend.chooseVim, setEditor: backend.setEditor },
  run: action => call(action)(),
  onChange: () => { drawTabs(); focusEditor(); },
});

// setTheme makes the frame around Vim light or dark, to match Vim. The last
// value is remembered, so nothing flashes at the start.
function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  try { localStorage.setItem("thema", theme); } catch {}
}
try { setTheme(localStorage.getItem("thema") || "light"); } catch {}

// setFrameColors draws the frame in the colors of Vim's color scheme (frame.js).
// Without them the fixed colors of style.css apply. Status arrives with every
// move of the cursor, so only a change is applied.
let frameKey = "";
let frameNames = [];
function setFrameColors(frame, theme) {
  const key = JSON.stringify([frame, theme]);
  if (key === frameKey) return;
  frameKey = key;
  const root = document.documentElement.style;
  for (const name of frameNames) root.removeProperty(name);
  const colors = frameColors(frame, theme);
  frameNames = colors ? Object.keys(colors) : [];
  for (const [name, value] of Object.entries(colors || {})) root.setProperty(name, value);
  try { localStorage.setItem("rahmen", colors ? key : ""); } catch {}
}
// At the start, until Vim has reported: the colors of the last time.
try {
  const saved = localStorage.getItem("rahmen");
  if (saved) setFrameColors(...JSON.parse(saved));
} catch {}

// --- Status from Vim ---
const statusBar = createStatusBar($("statusbar"));
backend.onStatus(status => {
  statusBar.update(status);
  reading.setLine(status.line);
  scheme = status.scheme;
  theme = status.theme;
  vimView = status;
  applyCursor();
  settings.refresh();
  setTheme(theme);
  setFrameColors(status.frame, theme);
  // Color for the rest beside Vim's lines and columns (see style.css).
  const root = document.documentElement.style;
  if (status.background) root.setProperty("--vim-background", status.background);
  else root.removeProperty("--vim-background");
});

// --- Menu ---
//
// Deliberately without keyboard shortcuts: all keys belong to Vim.
//
// call wraps a menu action: clear the message, run it, show an error.
const call = action => () => { showMessage(""); action().catch(showError); };

// Shows the file of the current tab in the browser. The first time this starts
// the web server; then the message tells its address.
const openInBrowser = (file = currentFile()) => backend.openInBrowser(file).then(opened => {
  if (opened.started) showMessage(`${t("webRunning")} ${opened.root}  (${opened.folder})`, true);
});
// The file in the current tab.
const currentBuffer = () => buffers.list?.find(b => b.nr === buffers.current);
// Its full path, "" if it has none.
const currentFile = () => currentBuffer()?.name || "";
// The browser shows text (the web server sends it as plain text), images, PDF,
// audio and video. Other binary files, such as a program or an archive, would
// only be downloaded.
const inBrowser = b => !!b?.name &&
  (!b.binary || b.image || /\.(pdf|mp3|wav|ogg|mp4|webm)$/i.test(b.name));
// The web server shows the opened folder, so only a file in it can be shown.
const insideFolder = file => {
  const norm = path => path.replace(/\\/g, "/").replace(/\/+$/, "").toLowerCase();
  return folderOpen && !!file && norm(file).startsWith(norm(folderPath) + "/");
};
// Entries of the menu File that the menu of the right mouse button has as well.
// The files of the opened folder as on a web server, see webservice.go.
const browserEntry = () => ({ text: t("openBrowser"),
  enabled: inBrowser(currentBuffer()) && insideFolder(currentFile()), run: call(openInBrowser) });
// Vim makes an HTML page of the active file, with its colors, for printing.
const htmlEntry = () => ({ text: t("showAsHtml"),
  enabled: !!buffers.list?.some(b => b.nr === buffers.current), run: call(backend.showAsHtml) });
// The file has a view of its own (Markdown, HTML, SVG, image, binary file).
const hasView = b => !!(b && (b.markdown || b.html || b.image || b.svg || b.binary));
const viewEntry = () => ({ text: t("readingView"), enabled: hasView(currentBuffer()),
  run: () => reading.toggle() });
// The menus are built anew every time they open (menu.js), so check marks and
// enabled entries show the current state.
// The entries of the menu Edit. In a field of a dialog they work on the text
// there, in the reading view on selected text, otherwise on Vim.
// The settings page and the reading view lie over Vim: its keys are not for Vim then.
const overVim = () => reading.visible() || settings.visible();
const selecting = () => /^[vVsS\x16\x13]/.test(vimView?.mode || "");
const textField = () => {
  const el = document.activeElement;
  return el && (el.tagName === "INPUT" ||
    (el.tagName === "TEXTAREA" && !el.classList.contains("xterm-helper-textarea"))) ? el : null;
};
// Text selected in the web page (reading view, a field is handled separately).
const pageSelection = () => window.getSelection()?.toString() || "";
const copyable = () => overVim() ? !!pageSelection()
  : selecting() || term.hasSelection();
const editEntry = what => {
  showMessage("");
  const field = textField();
  if (field) return fieldEdit(field, what);
  if (overVim()) {
    if (what === "copy" && pageSelection()) backend.copy(pageSelection()).catch(showError);
    return;
  }
  // A dialog is open: the keys must not reach Vim behind it.
  if (document.querySelector("dialog[open]")) return;
  // A selection made in the terminal itself (not Vim's): only copy.
  if (what === "copy" && !selecting() && term.hasSelection()) {
    backend.copy(term.getSelection()).catch(showError);
    return;
  }
  backend.edit(what).catch(showError);
  focusEditor();
};
// The same in a text field of a dialog.
async function fieldEdit(field, what) {
  const selected = field.value.slice(field.selectionStart, field.selectionEnd);
  if (what === "copy" || what === "cut") {
    if (selected) await backend.copy(selected).catch(showError);
    if (what === "cut") document.execCommand("delete");
  } else if (what === "paste") {
    document.execCommand("insertText", false, await backend.paste().catch(() => ""));
  } else if (what === "delete") {
    document.execCommand("delete");
  } else if (what === "all") {
    field.select();
  } else {
    document.execCommand(what);   // undo, redo
  }
}
// On macOS the keys Cmd+Z, Cmd+Shift+Z, Cmd+X, Cmd+C, Cmd+V and Cmd+A do the same as
// the entries of the menu Edit. The menu bar of macOS has no Edit menu, so the window
// takes these keys itself. Vim does not use the Cmd key, so nothing is taken from it.
if (/Mac/.test(navigator.platform)) {
  const cmdEdit = { z: "undo", x: "cut", c: "copy", v: "paste", a: "all" };
  document.addEventListener("keydown", e => {
    if (!e.metaKey || e.ctrlKey || e.altKey) return;
    const key = e.key.toLowerCase();
    if (e.shiftKey && key !== "z") return;
    const what = key === "z" && e.shiftKey ? "redo" : cmdEdit[key];
    if (!what) return;
    e.preventDefault();
    e.stopPropagation();
    if (what === "paste") cmdPaste(); else editEntry(what);
  }, true);
  // Pasting can also arrive as a paste event (the web view does that for Cmd+V
  // without a menu). The terminal would send the text to Vim as typed text, which
  // Vim shows only after Esc in Insert mode. So the text goes the same way as from
  // the menu. Both ways can happen for one key press: the second one is ignored.
  let lastPaste = 0;
  const cmdPaste = () => {
    const now = performance.now();
    if (now - lastPaste < 400) return;
    lastPaste = now;
    editEntry("paste");
  };
  document.addEventListener("paste", e => {
    if (textField()) return;
    e.preventDefault();
    e.stopPropagation();
    cmdPaste();
  }, true);
}
// --- Menu of the right mouse button ---
//
// Vim moves the cursor to the click and then says that a menu is wanted ("popup",
// vim/vimframe.vim). The menu is shown here, at the place of the click, with the
// entries of the menu Edit. Vim says whether it has a selection (the click may just
// have ended it), so cut, copy and delete are grey without one. Below them are
// the entries of the menu File and of the menu View that show the file in
// another way: in the browser, as an HTML page, in the reading view.
//
// While the button is down the menu waits: on Windows the web view sends
// "contextmenu" when the button is released, and popup.js closes a menu on that
// event. So the menu opens just after the release, as menus do on Windows.
let rightClick = { x: 0, y: 0 };
let rightDown = false;
let waiting = null; // a menu that Vim asked for while the button was down
const showEditMenu = menu => {
  if (overVim() || document.querySelector("dialog[open]")) return;
  showPopup(rightClick.x, rightClick.y, [
    { text: t("editCut"), enabled: menu.selecting, run: () => editEntry("cut") },
    { text: t("editCopy"), enabled: menu.selecting, run: () => editEntry("copy") },
    { text: t("editPaste"), run: () => editEntry("paste") },
    { text: t("editDelete"), enabled: menu.selecting, run: () => editEntry("delete") },
    { separator: true },
    { text: t("editAll"), run: () => editEntry("all") },
    { separator: true },
    browserEntry(),
    htmlEntry(),
    viewEntry(),
  ], () => focusEditor());
};
box.addEventListener("mousedown", e => {
  if (e.button !== 2) return;
  rightClick = { x: e.clientX, y: e.clientY };
  rightDown = true;
  waiting = null;
}, true);
window.addEventListener("mouseup", e => {
  if (e.button !== 2 || !rightDown) return;
  rightDown = false;
  const menu = waiting;
  waiting = null;
  // After the "contextmenu" event that follows the release.
  if (menu) setTimeout(() => showEditMenu(menu), 30);
}, true);
window.addEventListener("blur", () => { rightDown = false; waiting = null; });
backend.onPopup(menu => {
  if (rightDown) waiting = menu; else showEditMenu(menu);
});
const menuBar = createMenuBar($("menubar"), () => [
  { text: t("menuFile"), mnemonic: t("menuFileKey"), items: [
    { text: t("newFile"), hint: ":enew", run: call(backend.newFile) },
    { text: t("newFolder"), enabled: folderOpen, run: askNewFolder },
    { text: t("openFile"), hint: ":e", run: call(backend.openDialog) },
    { text: t("openFolder"), run: chooseFolder },
    recentMenu(),
    { separator: true },
    { text: t("save"), hint: ":w", run: call(backend.save) },
    { text: t("saveAs"), hint: ":sav", run: call(backend.saveAs) },
    { separator: true },
    // Like the × in the active tab. Help and terminal have none.
    { text: t("closeFile"), hint: ":bd", enabled: !!buffers.list?.some(b => b.nr === buffers.current),
      run: call(() => backend.closeBuffer(buffers.current)) },
    { text: t("closeFolder"), enabled: folderOpen, run: closeFolder },
    { separator: true },
    browserEntry(),
    htmlEntry(),
    { separator: true },
    { text: t("quit"), hint: ":qa", run: call(backend.quit) },
  ] },
  { text: t("menuEdit"), mnemonic: t("menuEditKey"), items: [
    // The Vim command that does the same is the hint.
    { text: t("editUndo"), hint: "u", enabled: !overVim(), run: () => editEntry("undo") },
    { text: t("editRedo"), hint: "Ctrl+R", enabled: !overVim(), run: () => editEntry("redo") },
    { separator: true },
    { text: t("editCut"), hint: '"+x', enabled: !overVim() && selecting(), run: () => editEntry("cut") },
    { text: t("editCopy"), hint: '"+y', enabled: copyable(), run: () => editEntry("copy") },
    { text: t("editPaste"), hint: '"+p', enabled: !overVim(), run: () => editEntry("paste") },
    { text: t("editDelete"), hint: "x", enabled: !overVim() && selecting(), run: () => editEntry("delete") },
    { separator: true },
    { text: t("editAll"), hint: "ggVG", enabled: !overVim(), run: () => editEntry("all") },
  ] },
  { text: t("menuView"), mnemonic: t("menuViewKey"), items: [
    { text: t("explorer"), checked: !$("sidebar").hidden,
      run: () => showExplorer($("sidebar").hidden) },
    { text: t("statusBar"), checked: !$("statusbar").hidden,
      run: () => showStatusBar($("statusbar").hidden) },
    { separator: true },
    { text: t("refresh"), enabled: folderOpen,
      run: () => { showMessage(""); tree.refresh(); } },
    { separator: true },
    // The check mark shows that the view is on.
    { ...viewEntry(), checked: reading.isOn(buffers.current) && !reading.isHex() },
    { text: t("hexView"), enabled: reading.canHex(), checked: reading.isHex(),
      run: () => { showMessage(""); reading.toggleHex(); } },
  ] },
  { text: t("menuSettings"), mnemonic: t("menuSettingsKey"), items: [
    { text: t("settingsOpen"), run: () => settings.show() },
    { text: t("openVimrc"), run: call(backend.openVimrc) },
    { separator: true },
    // Every language is named as it calls itself.
    { text: t("language"), items: Object.entries(languages).map(([code, name]) => ({
      text: name, checked: code === language(),
      run: call(() => backend.chooseLanguage(code)),
    })) },
  ] },
  { text: t("menuHelp"), mnemonic: t("menuHelpKey"), items: [
    { text: t("vimHelp"), hint: ":help", run: call(backend.openHelp) },
    { text: t("manual"), run: call(() => backend.openManual(language())) },
    { text: t("website"), run: call(() => backend.openWebsite(language())) },
    { separator: true },
    { text: t("about"), run: () => $("about").showModal() },
  ] },
], { isBlocked: () => $("about").open || $("name-dialog").open || $("confirm-dialog").open, onDone: () => focusEditor() });
$("about").addEventListener("close", () => focusEditor());
// The same dialog from the macOS menu bar.
backend.onAbout(() => { if (!$("about").open) $("about").showModal(); });

// --- Dialog asking for a name ---
//
// askName(label, run): run(name) does the work and throws if Go refuses. Then
// the message stays in the dialog and the name can be corrected. Esc and
// "Cancel" close it.
let nameAction = null;
// value is the name to start with; select is how much of it is selected (the
// name without the extension when renaming a file).
function askName(label, run, value = "", select = value.length) {
  showMessage("");
  nameAction = run;
  $("name-label").textContent = label;
  $("name-input").value = value;
  $("name-error").textContent = "";
  $("name-dialog").showModal();
  $("name-input").focus();
  $("name-input").setSelectionRange(0, select);
}
// New folder in the opened folder (menu).
function askNewFolder() {
  askName(t("newFolderName"), async name => {
    await backend.newFolder("", name);
    await tree.expand("");
  });
}
$("name-form").addEventListener("submit", async e => {
  e.preventDefault();
  try {
    await nameAction($("name-input").value);
  } catch (err) {
    $("name-error").textContent = String(err.message || err);
    $("name-input").select();
    return;
  }
  $("name-dialog").close();
});
$("name-cancel").addEventListener("click", () => $("name-dialog").close());
$("name-input").addEventListener("input", () => { $("name-error").textContent = ""; });
$("name-dialog").addEventListener("close", () => focusEditor());

// --- Dialog asking before something is deleted ---
//
// askConfirm({ text, button, run }): run() does it. If it throws, the message
// stays in the dialog. If it returns another { text, button, run }, the dialog
// asks that next (the trash did not work: delete for good?). Cancel has the
// focus at first, so Enter alone deletes nothing.
let confirmAction = null;
function setConfirm(spec) {
  confirmAction = spec.run;
  $("confirm-text").textContent = spec.text;
  $("confirm-error").textContent = "";
  $("confirm-ok").textContent = spec.button;
  $("confirm-cancel").focus();
}
function askConfirm(spec) {
  showMessage("");
  setConfirm(spec);
  $("confirm-dialog").showModal();
  $("confirm-cancel").focus();
}
$("confirm-form").addEventListener("submit", async e => {
  e.preventDefault();
  $("confirm-ok").disabled = true; // a second click shall not delete twice
  try {
    const next = await confirmAction();
    if (next) setConfirm(next);
    else $("confirm-dialog").close();
  } catch (err) {
    $("confirm-error").textContent = String(err.message || err);
  } finally {
    $("confirm-ok").disabled = false;
  }
});
$("confirm-cancel").addEventListener("click", () => $("confirm-dialog").close());
$("confirm-dialog").addEventListener("close", () => focusEditor());

// --- Right click in the explorer ---
//
// The menu belongs to what was clicked: a file, a folder, or the empty part
// (the opened folder itself). The menu of the web view never opens here.
let platformName = "linux";
backend.platform().then(name => { platformName = name; }).catch(() => {});
const slash = path => path.replace(/\\/g, "/");
// The open file in Vim that is this entry of the tree, or undefined. Upper and
// lower case do not matter, as in the tree.
function openBuffer(path) {
  const start = slash(folderPath).replace(/\/$/, "").toLowerCase() + "/";
  return buffers.list.find(buffer => slash(buffer.name || "").toLowerCase() === start + path.toLowerCase());
}
// Whether Vim has this entry open, or for a folder a file in it.
function isOpenEntry(entry) {
  const own = slash(folderPath).replace(/\/$/, "").toLowerCase() + "/" + entry.path.toLowerCase();
  return buffers.list.some(buffer => {
    const name = slash(buffer.name || "").toLowerCase();
    return name === own || (entry.dir && name.startsWith(own + "/"));
  });
}
// The entries that show a file of the explorer in another way: in the browser, as
// an HTML page, in the reading view. The browser needs only the file. The other
// two work on the active file of Vim, so a file that is not shown yet is shown
// first (the answer comes with the next list of files: waitForFile).
const viewable = /\.(md|markdown|html?|svg|png|jpe?g|gif|webp|bmp|ico)$/i;
function showEntries(entry, buffer) {
  return [
    { text: t("openBrowser"), enabled: !buffer || inBrowser(buffer),
      run: call(() => backend.fullPath(entry.path).then(file => openInBrowser(file))) },
    { text: t("showAsHtml"), run: call(async () => {
      await showEntry(entry);
      await backend.showAsHtml();
    }) },
    { text: t("readingView"), enabled: buffer ? hasView(buffer) : viewable.test(entry.path),
      run: call(async () => {
        await showEntry(entry);
        // Images come in the reading view at once: not to be switched off here.
        if (hasView(currentBuffer()) && !reading.isOn(buffers.current)) reading.toggle();
      }) },
  ];
}
// Makes Vim show the file of the entry (opens it if need be) and waits until it
// is the active one.
async function showEntry(entry) {
  const buffer = openBuffer(entry.path);
  if (buffer?.nr === buffers.current) return;
  settings.hide();
  await (buffer ? backend.showBuffer(buffer.nr) : backend.openFile(entry.path));
  for (let waited = 0; waited < 3000; waited += 50) {
    if (openBuffer(entry.path)?.nr === buffers.current) return;
    await new Promise(done => setTimeout(done, 50));
  }
  throw new Error(t("vimNoAnswer"));
}
const parentOf = path => path.slice(0, Math.max(0, path.lastIndexOf("/")));
const nameOf = path => path.slice(path.lastIndexOf("/") + 1);

// Rename: the name is asked for in the name dialog.
function renameEntry(entry) {
  const name = nameOf(entry.path);
  // Files: the extension is not selected.
  const dot = name.lastIndexOf(".");
  const select = !entry.dir && dot > 0 ? dot : name.length;
  askName(t("renameName"), async newName => {
    await backend.rename(entry.path, newName);
    const parent = parentOf(entry.path);
    tree.rename(entry.path, (parent ? parent + "/" : "") + newName.trim());
    await tree.expand(parent);
  }, name, select);
}

// Delete: one question. To the trash of the system; if there is none here, or
// it fails, the question says so and asks about deleting for good. Never
// silently for good.
async function deleteEntry(entry) {
  const name = nameOf(entry.path);
  const done = async () => {
    tree.forget(entry.path);
    await tree.refresh();
  };
  const forever = note => ({
    text: (note ? note + "\n\n" : "") + t(entry.dir ? "foreverFolder" : "foreverFile", name),
    button: t("foreverButton"),
    run: async () => { await backend.deleteEntry(entry.path, true); await done(); },
  });
  let mode = "trash";
  try { mode = await backend.deleteMode(); } catch { /* try the trash */ }
  if (mode !== "trash") {
    askConfirm(forever(t("noTrashNote")));
    return;
  }
  askConfirm({
    text: t(entry.dir ? "trashFolder" : "trashFile", name),
    button: t("trashButton"),
    run: async () => {
      try {
        await backend.deleteEntry(entry.path, false);
      } catch (err) {
        return forever(t("trashFailed", String(err.message || err)));
      }
      await done();
    },
  });
}

// A path as the system writes it.
const nativePath = path => (platformName === "windows" ? path.replace(/\//g, "\\") : path);

$("sidebar").addEventListener("contextmenu", e => {
  e.preventDefault();
  e.stopPropagation();
  if (!folderOpen) return;
  const entry = tree.entryAt(e.target);
  const items = [];
  if (entry && !entry.dir) {
    const buffer = openBuffer(entry.path);
    items.push({ text: t("treeOpen"), run: () => { showMessage(""); backend.openFile(entry.path).catch(showError); } });
    if (buffer) {
      items.push({ text: t("close"), run: () => { showMessage(""); backend.closeBuffer(buffer.nr).catch(showError); } });
    }
    items.push({ separator: true }, ...showEntries(entry, buffer));
  } else {
    // In the folder that was clicked, or in the opened folder.
    const dir = entry ? entry.path : "";
    items.push(
      { text: t("newFileIn"), run: () => askName(t("newFileName"), async name => {
        await backend.newFileIn(dir, name);
        await tree.expand(dir);
      }) },
      { text: t("newFolder"), run: () => askName(t("newFolderName"), async name => {
        await backend.newFolder(dir, name);
        await tree.expand(dir);
      }) },
    );
  }
  if (entry) {
    // Not while Vim has it open: Vim would not know that it is gone.
    const busy = isOpenEntry(entry);
    items.push(
      { separator: true },
      { text: t("rename"), enabled: !busy, run: () => renameEntry(entry) },
      { text: t("deleteEntry"), enabled: !busy, run: () => deleteEntry(entry) },
    );
  }
  items.push({ separator: true });
  if (entry) {
    const copy = text => backend.copy(text).catch(showError);
    const revealText = t({ windows: "revealWindows", darwin: "revealMac" }[platformName] || "revealLinux");
    items.push(
      { text: t("copyPath"), run: () => backend.fullPath(entry.path).then(copy).catch(showError) },
      { text: t("copyRelativePath"), run: () => copy(nativePath(entry.path)) },
      { text: revealText, run: () => { showMessage(""); backend.reveal(entry.path).catch(showError); } },
    );
  } else {
    items.push({ text: t("refresh"), run: () => { showMessage(""); tree.refresh(); } });
  }
  showPopup(e.clientX, e.clientY, items, () => focusEditor(), () => tree.setTarget(null));
  tree.setTarget(entry ? entry.path : null);
});
createTitleBar(backend, () => focusEditor());

// --- "About" dialog and language ---
let version = "";
// showVersion writes the version number into the dialog.
const showVersion = () => { $("about-version").textContent = version && t("version", version); };
backend.version()
  .then(number => { version = number; showVersion(); })
  .catch(showError);

// applyLanguage labels everything anew that is not fixed text in the page.
function applyLanguage(lang) {
  useLanguage(lang);
  showExplorer(!$("sidebar").hidden);
  menuBar.rebuild();
  drawTabs(true);
  reading.redraw();
  settings.rebuild();
  statusBar.refresh();
  showVersion();
}
backend.onLanguage(applyLanguage);

// --- Start ---
//
// startLanguage runs before Vim starts: the saved language, otherwise that of
// the system. The Go part and the Vim script follow it too.
async function startLanguage() {
  const saved = await backend.savedLanguage();
  applyLanguage(saved || systemLanguage());
  await backend.useLanguage(language());
}

// useTerminalFont sets font, size and line spacing of the terminal and of what
// uses its font. Only the start does this: the settings page tells that a
// change applies after a restart. The size of the window in characters is
// measured anew, so Vim starts with the right number of lines and columns.
function useTerminalFont(choice) {
  const font = resolveFont(choice);
  term.options.fontFamily = font.family;
  term.options.fontSize = font.size;
  term.options.lineHeight = font.lineHeight;
  document.documentElement.style.setProperty("--terminal-font", font.family);
  document.documentElement.style.setProperty("--terminal-size", font.size + "px");
  fit.fit();
}

// startView takes over the saved choice for the cursor, the menu and the font.
// startedView keeps what applied at the start, the settings page compares with
// it to tell what needs a restart.
let startedView = {};
async function startView() {
  const saved = await backend.savedView();
  startedView = saved || {};
  useView(saved);
  useTerminalFont(startedView);
}

// restoreLast runs before Vim starts: window, folder and what is visible as
// last time.
async function restoreLast() {
  const last = await backend.restore();
  if (last.folder) await showFolder(last.folder);
  else refreshRecent(); // showFolder does it too
  showExplorer(last.explorer);
  showStatusBar(last.statusBar);
  restored = true;
  fit.fit();
}

// The order matters: language, view, last session, then start Vim.
startLanguage()
  .catch(showError)
  .then(startView)
  .catch(showError)
  .then(restoreLast)
  .catch(showError)
  .then(() => backend.start(term.cols, term.rows))
  // If the size changed while starting (maximised), the new one applies now.
  .then(() => backend.resize(term.cols, term.rows))
  .catch(err => term.write(t("error", err.message || err) + "\r\n"));
term.focus();
window.addEventListener("focus", () => focusEditor());
