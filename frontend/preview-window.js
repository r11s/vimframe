// Die Vorschau in einem eigenen Fenster. Es zeigt nur an, bearbeitet wird
// in Vim.
import * as backend from "./backend.js";
import { createPreviewView } from "./preview-view.js";
import { systemLanguage, useLanguage } from "./i18n.js";

useLanguage(systemLanguage());
const $ = id => document.getElementById(id);
const report = err => console.error(err);

const view = createPreviewView({
  bar: $("preview-tabs"), panel: $("preview"), body: $("preview-body"),
  onDone: () => backend.focusEditor().catch(report),
});

function setTheme(theme) {
  if (theme) document.documentElement.dataset.theme = theme;
}
try { setTheme(localStorage.getItem("thema")); } catch {}

let received = false;
let gotBuffers = false;
let gotStatus = false;
backend.onPreview(message => { received = true; view.update(message); });
backend.onFolder(change => view.reset(change));
backend.onBuffers(state => {
  gotBuffers = true;
  view.setBuffers(state);
});
backend.onStatus(status => {
  gotStatus = true;
  setTheme(status.theme);
  view.setLine(status.line);
});

// Sprache: die von vimframe, auch wenn sie im Menü gewechselt wird.
function applyLanguage(lang) {
  useLanguage(lang);
  view.redraw();
}
backend.onLanguage(applyLanguage);
backend.currentLanguage().then(applyLanguage).catch(report);

// Jetzt hören wir zu: den Stand holen und Vim den Text schicken lassen.
async function ready() {
  const state = await backend.previewReady();
  // Was inzwischen als Meldung kam, ist neuer.
  if (!gotBuffers && state.buffers.list) view.setBuffers(state.buffers);
  if (!gotStatus) {
    setTheme(state.theme);
    view.setLine(state.line);
  }
}
ready().catch(report);
// Sicherheitshalber noch einmal, falls die erste Meldung verloren ging.
setTimeout(() => { if (!received) ready().catch(report); }, 1500);
