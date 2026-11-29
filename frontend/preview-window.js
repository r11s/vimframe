// Das Vorschaufenster. Es zeigt nur an, bearbeitet wird in Vim.
// Jede md, zu der man in Vim wechselt, bekommt einen Tab. Er bleibt, bis man
// ihn hier schliesst, auch wenn die Datei in Vim längst zu ist.
import * as backend from "./backend.js";
import { createPreview } from "./preview.js";
import { createTabs } from "./tabs.js";
import { systemLanguage, useLanguage } from "./i18n.js";

useLanguage(systemLanguage());
const $ = id => document.getElementById(id);
const panel = $("preview");
const preview = createPreview(panel, $("preview-body"));
const report = err => console.error(err);
// Nach einem Klick auf Tabs oder Häkchen gehört die Tastatur wieder Vim.
const focusEditor = () => backend.focusEditor().catch(report);

const docs = [];             // die Tabs
const closed = new Set();    // hier geschlossen, bis man wieder zu ihnen wechselt
let shown = null;            // sichtbarer Tab
let active = null;           // md, zu der Vim zuletzt gewechselt hat
let visit = 0;               // zählt diese Wechsel
let lastId = 0;
let pinned = false;
let outdated = 0;            // Texte bis zu dieser Nummer: aus dem alten Ordner
let line = 0;                // Vims Cursorzeile
let buffers = { list: [], current: 0 };
let followed = "";           // Cursorstand, dem schon gefolgt wurde

// Gehört Vims Cursor zu diesem Tab?
function isCurrent(doc) {
  const now = buffers.list?.find(b => b.nr === buffers.current);
  if (!now) return false;
  return doc.path ? now.name === doc.path : now.nr === doc.nr;
}

// Rollt zur Cursorzeile, wenn sich an ihr etwas geändert hat oder always.
function follow(always) {
  if (!shown || !isCurrent(shown)) {
    followed = "";
    return;
  }
  const state = shown.id + ":" + line;
  if (!always && state === followed) return;
  followed = state;
  preview.follow(line);
}

const tabs = createTabs($("preview-tabs"), {
  show: id => select(docs.find(doc => doc.id === id)),
  close: id => remove(docs.find(doc => doc.id === id)),
  onDone: focusEditor,
});
function drawTabs() {
  tabs.update({
    list: docs.map(doc => ({ nr: doc.id, name: doc.path, modified: false })),
    current: shown ? shown.id : 0,
  });
}

function select(doc) {
  if (doc === undefined) return;
  if (shown) shown.scroll = panel.scrollTop;
  shown = doc;
  preview.show(doc);
  panel.scrollTop = doc ? doc.scroll : 0;
  follow(true);
  drawTabs();
}

function remove(doc) {
  if (!doc) return;
  const at = docs.indexOf(doc);
  docs.splice(at, 1);
  closed.add(doc.key);
  if (active === doc) active = null;
  if (shown === doc) {
    shown = null;
    select(docs[at] || docs[at - 1] || null);
  }
  drawTabs();
}

// Anderer Ordner: Vim hat alle Dateien geschlossen, die Tabs verschwinden.
function reset(change) {
  outdated = change.previewSeq;
  docs.length = 0;
  closed.clear();
  shown = active = null;
  preview.show(null);
  panel.scrollTop = 0;
  drawTabs();
}

// Text von Vim
function update(message) {
  if (message.seq <= outdated) return;
  const key = message.path || "#" + message.buffer;
  const entered = message.visit > visit; // Vim hat eben hierher gewechselt
  if (entered) {
    visit = message.visit;
    closed.delete(key);
  }
  if (closed.has(key)) return;

  let doc = docs.find(d => d.key === key);
  if (!doc && message.path) {
    // Eine neue Datei bekam beim Speichern ihren Namen: derselbe Tab.
    doc = docs.find(d => !d.path && d.nr === message.buffer);
    if (doc) Object.assign(doc, { key, path: message.path });
  }
  // Meldungen können sich überholen: Älteres zählt nicht.
  if (doc && message.seq <= doc.seq) return;
  const text = message.text || "";
  const changed = !doc || doc.text !== text || doc.tooBig !== !!message.tooBig;
  if (!doc) {
    doc = { id: ++lastId, key, path: message.path || "", scroll: 0 };
    docs.push(doc);
  }
  Object.assign(doc, { seq: message.seq, nr: message.buffer, text, tooBig: !!message.tooBig });
  if (entered) active = doc;

  if (!shown || (entered && !pinned && doc !== shown)) {
    select(doc);
    return;
  }
  if (doc === shown && changed) {
    preview.show(doc);
    follow(true);
  }
  drawTabs();
}

$("pin").addEventListener("change", e => {
  pinned = e.target.checked;
  // Wieder frei: dorthin, wo Vim gerade ist.
  if (!pinned && active && active !== shown) select(active);
});
$("pin").addEventListener("click", focusEditor);

new ResizeObserver(() => follow(true)).observe(panel);

function setTheme(theme) {
  if (theme) document.documentElement.dataset.theme = theme;
}
try { setTheme(localStorage.getItem("thema")); } catch {}

let received = false;
let gotBuffers = false;
let gotStatus = false;
backend.onPreview(message => { received = true; update(message); });
backend.onFolder(reset);
backend.onBuffers(state => {
  gotBuffers = true;
  buffers = state;
  follow(false);
});
backend.onStatus(status => {
  gotStatus = true;
  line = status.line;
  setTheme(status.theme);
  follow(false);
});

preview.show(null);

// Sprache: die von vimframe, auch wenn sie im Menü gewechselt wird.
function applyLanguage(lang) {
  useLanguage(lang);
  const scroll = panel.scrollTop;
  preview.show(shown);
  panel.scrollTop = scroll;
  drawTabs();
}
backend.onLanguage(applyLanguage);
backend.currentLanguage().then(applyLanguage).catch(report);

// Jetzt hören wir zu: den Stand holen und Vim den Text schicken lassen.
async function ready() {
  const state = await backend.previewReady();
  // Was inzwischen als Meldung kam, ist neuer.
  if (!gotBuffers && state.buffers.list) buffers = state.buffers;
  if (!gotStatus) {
    line = state.line;
    setTheme(state.theme);
  }
  follow(false);
}
ready().catch(report);
// Sicherheitshalber noch einmal, falls die erste Meldung verloren ging.
setTimeout(() => { if (!received) ready().catch(report); }, 1500);

// Beim Öffnen nimmt Windows dem Editor die Tastatur. Sie geht zurück, sobald
// das Fenster zu sehen ist.
window.addEventListener("load", () => setTimeout(focusEditor, 300));
