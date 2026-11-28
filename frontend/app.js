import * as backend from "./backend.js";
import { createTree } from "./tree.js";
import { createMenuBar } from "./menu.js";
import { createTitleBar } from "./titlebar.js";
import { createSash } from "./sash.js";
import { createTabs } from "./tabs.js";
import { createStatusBar } from "./statusbar.js";
import { createPreview } from "./preview.js";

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
createSash($("sash"), $("sidebar"));
// Solange kein Ordner offen ist, öffnet ein Klick auf den Hinweis den Dialog.
$("folder-name").addEventListener("click", () => { if (!folderOpen) chooseFolder(); });

let folderOpen = false;

async function chooseFolder() {
  showMessage("");
  try {
    const folder = await backend.chooseFolder();
    if (folder) {
      folderOpen = true;
      $("sidebar").hidden = false;
      $("folder-name").className = "";
      $("folder-name").textContent = folder.name;
      $("folder-name").title = folder.path;
      showMessage(folder.warning);
      await tree.load();
    }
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
let cursorLine = 0;
backend.onBuffers(state => {
  buffers = state;
  tabs.update(state);
  preview.setCursor(cursorLine, state.current);
});

// Markdown-Vorschau, rechts neben Vim oder in einem eigenen Fenster
const preview = createPreview($("preview"), $("preview-body"), { onDone: () => term.focus() });
createSash($("preview-sash"), $("preview"),
  { key: "vorschauBreite", standard: "50%", minimum: 150, fromRight: true });
// Die Meldungen gehen an alle Fenster, hier zählen sie nur, wenn offen.
backend.onPreview(state => { if (!$("preview").hidden) preview.update(state); });

let previewWindow = false; // eigenes Fenster offen
backend.onPreviewClosed(() => { previewWindow = false; });

function showSidePreview(on) {
  $("preview").hidden = $("preview-sash").hidden = !on;
  if (!on) preview.clear();
}

// Immer nur eine der beiden Vorschauen. Die Aufrufe nacheinander, sonst
// könnte das Ausschalten der alten die neue treffen.
async function togglePreview() {
  const on = $("preview").hidden;
  if (on && previewWindow) {
    previewWindow = false;
    await backend.closePreviewWindow();
  }
  showSidePreview(on);
  await backend.setPreview(on);
}

async function togglePreviewWindow() {
  if (previewWindow) {
    previewWindow = false;
    await backend.closePreviewWindow();
    return;
  }
  if (!$("preview").hidden) {
    showSidePreview(false);
    await backend.setPreview(false);
  }
  previewWindow = true;
  await backend.openPreviewWindow();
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
  statusBar.update(status);
  cursorLine = status.line;
  preview.setCursor(cursorLine, buffers.current);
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
createMenuBar($("menubar"), () => [
  { text: "Datei", mnemonic: "D", items: [
    { text: "Neue Datei", run: call(backend.newFile) },
    { text: "Datei öffnen …", run: call(backend.openDialog) },
    { text: "Ordner öffnen …", run: chooseFolder },
    { separator: true },
    { text: "Speichern", run: call(backend.save) },
    { text: "Speichern unter …", run: call(backend.saveAs) },
    { separator: true },
    // Wie das × im aktiven Tab. Hilfe und Terminal haben keinen.
    { text: "Datei schliessen", enabled: !!buffers.list?.some(b => b.nr === buffers.current),
      run: call(() => backend.closeBuffer(buffers.current)) },
    { separator: true },
    { text: "Beenden", run: call(backend.quit) },
  ] },
  { text: "Ansicht", mnemonic: "A", items: [
    { text: "Explorer", checked: !$("sidebar").hidden,
      run: () => { $("sidebar").hidden = !$("sidebar").hidden; } },
    { text: "Statusleiste", checked: !$("statusbar").hidden,
      run: () => { $("statusbar").hidden = !$("statusbar").hidden; } },
    { text: "Markdown-Vorschau", checked: !$("preview").hidden, run: call(togglePreview) },
    { text: "Markdown-Vorschau in eigenem Fenster", checked: previewWindow,
      run: call(togglePreviewWindow) },
    { separator: true },
    { text: "Aktualisieren", enabled: folderOpen,
      run: () => { showMessage(""); tree.refresh(); } },
    { separator: true },
    { text: "Helle Farbschemas", enabled: !!colors.light?.length, items: schemeItems("light") },
    { text: "Dunkle Farbschemas", enabled: !!colors.dark?.length, items: schemeItems("dark") },
    // Häkchen: vimframe hat keine eigene Wahl gemerkt.
    { text: "Farben wie in der vimrc", checked: !colors.choice,
      run: call(() => backend.setColors("", "")) },
  ] },
  { text: "Hilfe", mnemonic: "H", items: [
    { text: "Über vimframe", run: () => $("about").showModal() },
  ] },
], { isBlocked: () => $("about").open, onDone: () => term.focus() });
$("about").addEventListener("close", () => term.focus());
createTitleBar(backend, () => term.focus());

backend.start(term.cols, term.rows)
  .catch(err => term.write("Fehler: " + (err.message || err) + "\r\n"));
term.focus();
window.addEventListener("focus", () => term.focus());
