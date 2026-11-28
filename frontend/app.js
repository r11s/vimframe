import * as backend from "./backend.js";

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

backend.start(term.cols, term.rows)
  .catch(err => term.write("Fehler: " + (err.message || err) + "\r\n"));
term.focus();
window.addEventListener("focus", () => term.focus());
