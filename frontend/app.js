import * as backend from "./backend.js";
import { createTree } from "./tree.js";
import { createMenuBar } from "./menu.js";
import { createTitleBar } from "./titlebar.js";
import { createSash } from "./sash.js";
import { createTabs } from "./tabs.js";
import { createPreviewPane } from "./preview-pane.js";
import { createStatusBar } from "./statusbar.js";
import { language, languages, systemLanguage, t, useLanguage } from "./i18n.js";

// Zuerst die Sprache des Systems; gilt eine gemerkte, kommt sie gleich.
useLanguage(systemLanguage());

const term = new Terminal({
  fontFamily: '"Cascadia Mono", Consolas, monospace',
  fontSize: 15,
  // Vim scrollt selbst. Ohne eigenen Verlauf entfällt auch der Platz
  // für den Scrollbalken.
  scrollback: 0,
});
const fit = new FitAddon.FitAddon();
term.loadAddon(fit);

const box = document.getElementById("terminal");
term.open(box);
fit.fit();

// Ausgabe kommt als Base64, xterm.js dekodiert die UTF-8-Bytes selbst.
backend.onOutput(data => {
  term.write(Uint8Array.from(atob(data), c => c.charCodeAt(0)));
});
term.onData(backend.write);
term.onResize(size => backend.resize(size.cols, size.rows));
new ResizeObserver(() => fit.fit()).observe(box);
// Neben und unter Vims ganzen Zeilen und Spalten bleibt ein Rand. Ein Klick
// dorthin soll Vim die Tastatur nicht nehmen.
box.addEventListener("mousedown", e => {
  if (e.target.closest(".xterm")) return;
  e.preventDefault();
  term.focus();
});

// Explorer mit Dateibaum
const $ = id => document.getElementById(id);
const showMessage = text => { $("message").textContent = text; };
const showError = err => showMessage(String(err.message || err));

const tree = createTree($("tree"), {
  list: backend.listFolder,
  open: path => { showMessage(""); backend.openFile(path).catch(showError); },
  onError: showError,
});
backend.onActiveFile(tree.setActive);
backend.onWritten(() => { if (folderOpen) tree.refresh(); });
backend.onError(showError);

// Nach jedem Klick links soll die Tastatur wieder bei Vim sein.
$("sidebar").addEventListener("click", () => term.focus());
// Der schmale Streifen links blendet den Explorer ein und aus.
const toggle = $("explorer-toggle");
function showExplorer(shown) {
  $("sidebar").hidden = !shown;
  const text = t(shown ? "hideExplorer" : "showExplorer");
  toggle.textContent = shown ? "<" : ">";
  toggle.title = text;
  toggle.setAttribute("aria-label", text);
  reportLayout();
}
function showStatusBar(shown) {
  $("statusbar").hidden = !shown;
  reportLayout();
}
// Was sichtbar ist, wird gemerkt, aber erst wenn der letzte Stand da ist.
let restored = false;
function reportLayout() {
  if (!restored) return;
  backend.setLayout(!$("sidebar").hidden, !$("statusbar").hidden).catch(showError);
}
showExplorer(true);
toggle.addEventListener("mousedown", e => e.preventDefault());
toggle.addEventListener("click", () => { showExplorer($("sidebar").hidden); term.focus(); });
createSash($("sash"), $("sidebar"));
// Solange kein Ordner offen ist, öffnet ein Klick auf den Hinweis den Dialog.
$("folder-name").addEventListener("click", () => { if (!folderOpen) chooseFolder(); });

let folderOpen = false;

function showFolder(folder) {
  folderOpen = true;
  showExplorer(true);
  $("folder-name").className = "";
  delete $("folder-name").dataset.i18n; // der Hinweis ist weg
  $("folder-name").textContent = folder.name;
  $("folder-name").title = folder.path;
  showMessage(folder.warning);
  return tree.load();
}
backend.onFolder(change => showFolder(change.folder).catch(showError));

async function chooseFolder() {
  showMessage("");
  try {
    // null: abgebrochen, oder Vim schliesst zuerst die Dateien (onFolder).
    const folder = await backend.chooseFolder();
    if (folder) await showFolder(folder);
  } catch (err) {
    showError(err);
  }
  term.focus();
}

// Tabs. Was sie zeigen, kommt immer von Vim.
const tabs = createTabs($("tabs"), {
  show: nr => { showMessage(""); backend.showBuffer(nr).catch(showError); },
  close: nr => { showMessage(""); backend.closeBuffer(nr).catch(showError); },
  onDone: () => term.focus(),
});
let buffers = { list: [] };
// Markdown-Vorschau: rechts, unter dem Editor oder in einem eigenen Fenster.
const previewPlaces = { right: "previewRight", below: "previewBelow", window: "previewOwnWindow" };
let previewPlace = "right";
let previewOpen = false;
let previewPending = false; // vom letzten Mal offen, Vim ist noch nicht da
let isMarkdown = false; // aktive Datei: nur dann lässt sie sich öffnen
const pane = createPreviewPane({
  area: document.querySelector("main"), sash: $("preview-sash"), pane: $("preview-pane"),
  focusEditor: () => term.focus(),
  onResize: () => reportPreview(),
});
// Offen oder zu, Platz und Grösse werden gemerkt.
function reportPreview() {
  if (!restored) return;
  const layout = { open: previewOpen, place: previewPlace, ...pane.sizes() };
  backend.setPreviewLayout(layout).catch(showError);
}
// Die Vorschau im Hauptfenster ist offen.
const inPane = () => previewOpen && previewPlace !== "window";

backend.onBuffers(state => {
  buffers = state;
  tabs.update(state);
  pane.view.setBuffers(state);
});
backend.onPreview(message => { if (inPane()) pane.view.update(message); });
backend.onFolder(change => pane.view.reset(change));
// Das eigene Fenster wurde mit seinem × geschlossen.
backend.onPreviewClosed(() => {
  if (previewPlace !== "window") return;
  previewOpen = false;
  reportPreview();
});

// Wie beim letzten Mal. Der Platz im Hauptfenster steht, bevor Vim startet,
// damit es gleich die richtige Grösse bekommt.
function restorePreview(last) {
  previewPlace = last.place;
  pane.setSizes(last.width, last.height);
  previewOpen = previewPending = last.open;
  if (previewOpen && previewPlace !== "window") pane.show(previewPlace);
}
// Vim ist da: jetzt soll es den Text schicken.
async function startPreview() {
  previewPending = false;
  await backend.setPreview(true);
  if (previewOpen && previewPlace === "window") await backend.openPreviewWindow(true);
}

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
  // Nacheinander: zuerst Vim, dann das Fenster, das den Text abholt.
  await backend.setPreview(true);
  if (previewPlace === "window") await backend.openPreviewWindow();
}

// Wechselt zwischen Hauptfenster und eigenem Fenster die Seite, schickt Vim
// weiter und die neue Vorschau holt sich den Text.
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

// Farbschema: Liste und Wahl kommen von Vim.
let colors = { light: [], dark: [], choice: "" };
let scheme = "";
let theme = "light";
backend.onColors(state => { colors = state; });
// Menüpunkte für die hellen oder die dunklen Schemas.
const schemeItems = look => (colors[look] || []).map(name => ({
  text: name, checked: name === scheme && theme === look,
  run: call(() => backend.setColors(name, look)),
}));

// Rahmen hell oder dunkel, passend zu Vim. Der letzte Stand wird gemerkt,
// damit beim Start nichts aufblitzt.
function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  try { localStorage.setItem("thema", theme); } catch {}
}
try { setTheme(localStorage.getItem("thema") || "light"); } catch {}

const statusBar = createStatusBar($("statusbar"));
backend.onStatus(status => {
  // Der erste Stand heisst: Vim ist verbunden.
  if (previewPending) startPreview().catch(showError);
  statusBar.update(status);
  pane.view.setLine(status.line);
  isMarkdown = !!status.isMarkdown;
  scheme = status.scheme;
  theme = status.theme;
  setTheme(theme);
  // Farbe für den Rest neben Vims Zeilen und Spalten (siehe style.css).
  const root = document.documentElement.style;
  if (status.background) root.setProperty("--vim-background", status.background);
  else root.removeProperty("--vim-background");
});

// Menü. Bewusst ohne Tastenkürzel: alle Tasten gehören Vim.
const call = action => () => { showMessage(""); action().catch(showError); };
const menuBar = createMenuBar($("menubar"), () => [
  { text: t("menuFile"), mnemonic: t("menuFileKey"), items: [
    { text: t("newFile"), run: call(backend.newFile) },
    { text: t("openFile"), run: call(backend.openDialog) },
    { text: t("openFolder"), run: chooseFolder },
    { separator: true },
    { text: t("save"), run: call(backend.save) },
    { text: t("saveAs"), run: call(backend.saveAs) },
    { separator: true },
    // Wie das × im aktiven Tab. Hilfe und Terminal haben keinen.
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
    // Neu öffnen nur bei einer md.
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
    // Häkchen: vimframe hat keine eigene Wahl gemerkt.
    { text: t("vimrcColors"), checked: !colors.choice,
      run: call(() => backend.setColors("", "")) },
    { separator: true },
    // Jede Sprache heisst so, wie sie sich selbst nennt.
    { text: t("language"), items: Object.entries(languages).map(([code, name]) => ({
      text: name, checked: code === language(),
      run: call(() => backend.chooseLanguage(code)),
    })) },
  ] },
  { text: t("menuHelp"), mnemonic: t("menuHelpKey"), items: [
    { text: t("about"), run: () => $("about").showModal() },
  ] },
], { isBlocked: () => $("about").open, onDone: () => term.focus() });
$("about").addEventListener("close", () => term.focus());
createTitleBar(backend, () => term.focus());

let version = "";
const showVersion = () => { $("about-version").textContent = version && t("version", version); };
backend.version()
  .then(number => { version = number; showVersion(); })
  .catch(showError);

// Alles neu beschriften, was nicht fest in der Seite steht.
function applyLanguage(lang) {
  useLanguage(lang);
  showExplorer(!$("sidebar").hidden);
  menuBar.rebuild();
  tabs.update(buffers);
  pane.view.redraw();
  statusBar.refresh();
  showVersion();
}
backend.onLanguage(applyLanguage);

// Vor dem Start von Vim: gemerkte Sprache, sonst die des Systems. Auch der
// Go-Teil und das Vim-Skript richten sich danach.
async function startLanguage() {
  const saved = await backend.savedLanguage();
  applyLanguage(saved || systemLanguage());
  await backend.useLanguage(language());
}

// Vor dem Start von Vim: Fenster, Ordner und Sichtbares wie beim letzten Mal.
async function restoreLast() {
  const last = await backend.restore();
  if (last.folder) await showFolder(last.folder);
  showExplorer(last.explorer);
  showStatusBar(last.statusBar);
  restorePreview(last.preview);
  restored = true;
  fit.fit();
}

startLanguage()
  .catch(showError)
  .then(restoreLast)
  .catch(showError)
  .then(() => backend.start(term.cols, term.rows))
  // Hat sich die Grösse während des Starts geändert (maximiert), gilt sie jetzt.
  .then(() => backend.resize(term.cols, term.rows))
  .catch(err => term.write(t("error", err.message || err) + "\r\n"));
term.focus();
window.addEventListener("focus", () => term.focus());
