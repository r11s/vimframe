import * as backend from "./backend.js";
import { createTree } from "./tree.js";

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

// Dateibaum
const $ = id => document.getElementById(id);
const showMessage = text => { $("message").textContent = text; };
const showError = err => showMessage(String(err.message || err));

const tree = createTree($("tree"), {
  list: backend.listFolder,
  open: path => { showMessage(""); backend.openFile(path).catch(showError); },
  onError: showError,
});
backend.onActiveFile(tree.setActive);

$("open-folder").addEventListener("click", async () => {
  showMessage("");
  try {
    const folder = await backend.chooseFolder();
    if (folder) {
      $("folder-name").textContent = folder.name;
      $("folder-name").title = folder.path;
      $("refresh").disabled = false;
      showMessage(folder.warning);
      await tree.load();
    }
  } catch (err) {
    showError(err);
  }
  term.focus();
});
$("refresh").addEventListener("click", () => { showMessage(""); tree.refresh(); });
// Nach jedem Klick links soll die Tastatur wieder bei Vim sein.
$("sidebar").addEventListener("click", () => term.focus());

backend.start(term.cols, term.rows)
  .catch(err => term.write("Fehler: " + (err.message || err) + "\r\n"));
term.focus();
window.addEventListener("focus", () => term.focus());
