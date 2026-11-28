// Das Vorschaufenster. Es zeigt nur an, bearbeitet wird in Vim.
import * as backend from "./backend.js";
import { createPreview } from "./preview.js";

const $ = id => document.getElementById(id);
// Hier bleibt die Tastatur: ein Klick wechselt bewusst in dieses Fenster.
const preview = createPreview($("preview"), $("preview-body"), { onDone: () => {} });

function setTheme(theme) {
  if (theme) document.documentElement.dataset.theme = theme;
}
try { setTheme(localStorage.getItem("thema")); } catch {}

let line = 0;
let buffer = 0;
let received = false;
let gotBuffers = false;
let gotStatus = false;
backend.onPreview(state => { received = true; preview.update(state); });
backend.onBuffers(state => {
  gotBuffers = true;
  buffer = state.current;
  preview.setCursor(line, buffer);
});
backend.onStatus(status => {
  gotStatus = true;
  line = status.line;
  setTheme(status.theme);
  preview.setCursor(line, buffer);
});

// Jetzt hören wir zu: den Stand holen und Vim den Text schicken lassen.
async function ready() {
  const state = await backend.previewReady();
  // Was inzwischen als Meldung kam, ist neuer.
  if (!gotBuffers) buffer = state.buffer;
  if (!gotStatus) {
    line = state.line;
    setTheme(state.theme);
  }
  preview.setCursor(line, buffer);
}
const report = err => console.error(err);
ready().catch(report);
// Sicherheitshalber noch einmal, falls die erste Meldung verloren ging.
setTimeout(() => { if (!received) ready().catch(report); }, 1500);

// Beim Öffnen nimmt Windows dem Editor die Tastatur. Sie geht zurück, sobald
// das Fenster zu sehen ist.
window.addEventListener("load", () =>
  setTimeout(() => backend.focusEditor().catch(report), 300));
