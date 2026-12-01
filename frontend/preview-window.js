// preview-window.js: the preview in its own window. It only displays, editing
// happens in Vim.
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

// Language: that of vimframe, also when it is changed in the menu.
function applyLanguage(lang) {
  useLanguage(lang);
  view.redraw();
}
backend.onLanguage(applyLanguage);
backend.currentLanguage().then(applyLanguage).catch(report);

// We are listening now: get the state and make Vim send the text.
async function ready() {
  const state = await backend.previewReady();
  // What has arrived as a message meanwhile is newer.
  if (!gotBuffers && state.buffers.list) view.setBuffers(state.buffers);
  if (!gotStatus) {
    setTheme(state.theme);
    view.setLine(state.line);
  }
}
ready().catch(report);
// Once more to be safe, in case the first message got lost.
setTimeout(() => { if (!received) ready().catch(report); }, 1500);
