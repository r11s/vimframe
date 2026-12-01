// app.js: the main script of the window. It connects all parts of the user
// interface with each other and with the Go program.
//
// The other files each do one thing (tree.js the file tree, tabs.js the tabs,
// menu.js the menu, ...) and get what they need from here. Calls to Go and
// events from Go go through backend.js.
//
// Parts, from top to bottom: terminal, explorer and status bar, folder, tabs and
// reading view, Markdown preview, color schemes, status, menu, language, start.

import * as backend from "./backend.js";
import { createTree } from "./tree.js";
import { createMenuBar } from "./menu.js";
import { createTitleBar } from "./titlebar.js";
import { createSash } from "./sash.js";
import { createTabs } from "./tabs.js";
import { createPreviewPane } from "./preview-pane.js";
import { createReading } from "./reading.js";
import { createStatusBar } from "./statusbar.js";
import { language, languages, systemLanguage, t, useLanguage } from "./i18n.js";

// First the language of the system; a saved one follows shortly (startLanguage).
useLanguage(systemLanguage());

// --- Terminal ---
//
// xterm.js draws what Vim prints and turns keys into what a terminal sends.
const term = new Terminal({
  fontFamily: '"Cascadia Mono", Consolas, monospace',
  fontSize: 15,
  // Vim scrolls by itself. Without own history there is also no space taken for
  // a scroll bar.
  scrollback: 0,
});
const fit = new FitAddon.FitAddon();
term.loadAddon(fit);

const box = document.getElementById("terminal");
term.open(box);
fit.fit();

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
const focusEditor = () => reading.visible() ? reading.focus() : term.focus();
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
const showMessage = text => { $("message").textContent = text; };
// showError shows an error there. Used as .catch(showError) for calls to Go.
const showError = err => showMessage(String(err.message || err));

// The tree itself is in tree.js. It gets the functions it needs from here.
const tree = createTree($("tree"), {
  list: backend.listFolder,
  open: path => { showMessage(""); backend.openFile(path).catch(showError); },
  onError: showError,
});
backend.onActiveFile(tree.setActive);
backend.onWritten(() => { if (folderOpen) tree.refresh(); });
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

// --- Folder ---
//
// showFolder shows the folder name and loads the tree. folder comes from Go
// (name, path, warning).
function showFolder(folder) {
  folderOpen = true;
  showExplorer(true);
  $("folder-name").className = "";
  delete $("folder-name").dataset.i18n; // the hint is gone
  $("folder-name").textContent = folder.name;
  $("folder-name").title = folder.path;
  showMessage(folder.warning);
  return tree.load();
}
// Vim has closed all files and changed to another folder.
backend.onFolder(change => showFolder(change.folder).catch(showError));

// chooseFolder shows the folder dialog (menu and hint).
async function chooseFolder() {
  showMessage("");
  try {
    // null: cancelled, or Vim closes the files first (onFolder).
    const folder = await backend.chooseFolder();
    if (folder) await showFolder(folder);
  } catch (err) {
    showError(err);
  }
  focusEditor();
}

// --- Tabs and reading view ---
//
// What the tabs show always comes from Vim.
const showBuffer = nr => { showMessage(""); backend.showBuffer(nr).catch(showError); };
const tabs = createTabs($("tabs"), {
  show: showBuffer,
  close: nr => { showMessage(""); backend.closeBuffer(nr).catch(showError); },
  view: nr => reading.toggle(nr, showBuffer),
  onDone: () => focusEditor(),
});
let buffers = { list: [] };
// drawTabs adds to Vim's list which files are in the reading view. It draws
// only if something has changed, so no click gets lost on a replaced tab.
let drawn = "";
function drawTabs(always) {
  const list = (buffers.list || []).map(b => ({ ...b, reading: reading.isOn(b.nr) }));
  const state = JSON.stringify([list, buffers.current]);
  if (!always && state === drawn) return;
  drawn = state;
  tabs.update({ list, current: buffers.current });
}
// A Markdown file formatted in place of Vim (reading.js).
const reading = createReading({
  panel: $("reading"), body: $("reading-body"),
  read: nr => backend.read(nr).catch(showError),
  jump: (nr, line) => backend.goToLine(nr, line).catch(showError),
  focusTerminal: () => term.focus(),
  onChange: () => drawTabs(),
});
backend.onReading(message => reading.setText(message));
backend.onBusy(state => reading.setBusy(state));
// --- Markdown preview ---
//
// On the right, below the editor or in its own window. The keys are the places,
// the values the names of the menu texts.
const previewPlaces = { right: "previewRight", below: "previewBelow", window: "previewOwnWindow" };
let previewPlace = "right";
let previewOpen = false;
let previewPending = false; // was open last time, Vim is not there yet
let isMarkdown = false; // active file: only then the preview can be opened
// The preview inside the main window (preview-pane.js).
const pane = createPreviewPane({
  area: document.querySelector("main"), sash: $("preview-sash"), pane: $("preview-pane"),
  focusEditor: () => focusEditor(),
  onResize: () => reportPreview(),
});
// reportPreview: open or closed, place and size are remembered.
function reportPreview() {
  if (!restored) return;
  const layout = { open: previewOpen, place: previewPlace, ...pane.sizes() };
  backend.setPreviewLayout(layout).catch(showError);
}
// inPane: is the preview in the main window open?
const inPane = () => previewOpen && previewPlace !== "window";

// Vim reports the open files: update the tabs and the preview.
backend.onBuffers(state => {
  buffers = state;
  reading.setBuffers(state);
  drawTabs();
  pane.view.setBuffers(state);
});
backend.onPreview(message => { if (inPane()) pane.view.update(message); });
backend.onFolder(change => pane.view.reset(change));
// The separate window was closed with its ×.
backend.onPreviewClosed(() => {
  if (previewPlace !== "window") return;
  previewOpen = false;
  reportPreview();
});

// restorePreview sets the preview as last time. The place in the main window is
// there before Vim starts, so Vim gets the right size at once.
function restorePreview(last) {
  previewPlace = last.place;
  pane.setSizes(last.width, last.height);
  previewOpen = previewPending = last.open;
  if (previewOpen && previewPlace !== "window") pane.show(previewPlace);
}
// startPreview: Vim is there now, it shall send the text.
async function startPreview() {
  previewPending = false;
  await backend.setPreview(true);
  if (previewOpen && previewPlace === "window") await backend.openPreviewWindow(true);
}

// togglePreview opens or closes the preview (menu).
async function togglePreview() {
  previewPending = false;
  if (previewOpen) {
    previewOpen = false;
    reportPreview();
    if (previewPlace === "window") {
      await backend.closePreviewWindow();
      return;
    }
    pane.hide();
    await backend.setPreview(false);
    return;
  }
  previewOpen = true;
  reportPreview();
  if (previewPlace !== "window") pane.show(previewPlace);
  await backend.setPreview(true);
  if (previewPlace === "window") await backend.openPreviewWindow();
}

// placePreview moves the preview to another place. If it moves between the main
// window and the own window, Vim keeps sending and the new preview fetches the
// text.
async function placePreview(place) {
  const before = previewPlace;
  previewPlace = place;
  reportPreview();
  if (!previewOpen || place === before) return;
  if (place === "window") {
    pane.hide();
    await backend.openPreviewWindow();
    return;
  }
  pane.show(place);
  if (before === "window") {
    await backend.dockPreviewWindow();
    await backend.previewReady();
  }
}

// --- Color schemes ---
//
// The list and the choice come from Vim.
let colors = { light: [], dark: [], choice: "" };
let scheme = "";
let theme = "light";
backend.onColors(state => { colors = state; });
// schemeItems: the menu entries for the light or the dark schemes.
const schemeItems = look => (colors[look] || []).map(name => ({
  text: name, checked: name === scheme && theme === look,
  run: call(() => backend.setColors(name, look)),
}));

// setTheme makes the frame around Vim light or dark, to match Vim. The last
// value is remembered, so nothing flashes at the start.
function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  try { localStorage.setItem("thema", theme); } catch {}
}
try { setTheme(localStorage.getItem("thema") || "light"); } catch {}

// --- Status from Vim ---
const statusBar = createStatusBar($("statusbar"));
backend.onStatus(status => {
  // The first status means: Vim is connected.
  if (previewPending) startPreview().catch(showError);
  statusBar.update(status);
  reading.setLine(status.line);
  pane.view.setLine(status.line);
  isMarkdown = !!status.isMarkdown;
  scheme = status.scheme;
  theme = status.theme;
  setTheme(theme);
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
// The menus are built anew every time they open (menu.js), so check marks and
// enabled entries show the current state.
const menuBar = createMenuBar($("menubar"), () => [
  { text: t("menuFile"), mnemonic: t("menuFileKey"), items: [
    { text: t("newFile"), run: call(backend.newFile) },
    { text: t("openFile"), run: call(backend.openDialog) },
    { text: t("openFolder"), run: chooseFolder },
    { separator: true },
    { text: t("save"), run: call(backend.save) },
    { text: t("saveAs"), run: call(backend.saveAs) },
    { separator: true },
    // Like the × in the active tab. Help and terminal have none.
    { text: t("closeFile"), enabled: !!buffers.list?.some(b => b.nr === buffers.current),
      run: call(() => backend.closeBuffer(buffers.current)) },
    { separator: true },
    { text: t("quit"), run: call(backend.quit) },
  ] },
  { text: t("menuView"), mnemonic: t("menuViewKey"), items: [
    { text: t("explorer"), checked: !$("sidebar").hidden,
      run: () => showExplorer($("sidebar").hidden) },
    { text: t("statusBar"), checked: !$("statusbar").hidden,
      run: () => showStatusBar($("statusbar").hidden) },
    // Opening anew only for a Markdown file.
    { text: t("markdownPreview"), checked: previewOpen,
      enabled: previewOpen || isMarkdown, run: call(togglePreview) },
    { text: t("previewPosition"), items: Object.entries(previewPlaces).map(([place, key]) => ({
      text: t(key), checked: place === previewPlace, run: call(() => placePreview(place)),
    })) },
    { separator: true },
    { text: t("refresh"), enabled: folderOpen,
      run: () => { showMessage(""); tree.refresh(); } },
    { separator: true },
    { text: t("lightSchemes"), enabled: !!colors.light?.length, items: schemeItems("light") },
    { text: t("darkSchemes"), enabled: !!colors.dark?.length, items: schemeItems("dark") },
    // Check mark: vimframe has no choice of its own remembered.
    { text: t("vimrcColors"), checked: !colors.choice,
      run: call(() => backend.setColors("", "")) },
    { separator: true },
    // Every language is named as it calls itself.
    { text: t("language"), items: Object.entries(languages).map(([code, name]) => ({
      text: name, checked: code === language(),
      run: call(() => backend.chooseLanguage(code)),
    })) },
  ] },
  { text: t("menuHelp"), mnemonic: t("menuHelpKey"), items: [
    { text: t("about"), run: () => $("about").showModal() },
  ] },
], { isBlocked: () => $("about").open, onDone: () => focusEditor() });
$("about").addEventListener("close", () => focusEditor());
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
  pane.view.redraw();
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

// restoreLast runs before Vim starts: window, folder and what is visible as
// last time.
async function restoreLast() {
  const last = await backend.restore();
  if (last.folder) await showFolder(last.folder);
  showExplorer(last.explorer);
  showStatusBar(last.statusBar);
  restorePreview(last.preview);
  restored = true;
  fit.fit();
}

// The order matters: language, last session, then start Vim.
startLanguage()
  .catch(showError)
  .then(restoreLast)
  .catch(showError)
  .then(() => backend.start(term.cols, term.rows))
  // If the size changed while starting (maximised), the new one applies now.
  .then(() => backend.resize(term.cols, term.rows))
  .catch(err => term.write(t("error", err.message || err) + "\r\n"));
term.focus();
window.addEventListener("focus", () => focusEditor());
