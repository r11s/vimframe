// Trennlinie wie in VS Code: Ziehen ändert die Breite des Explorers,
// Doppelklick setzt sie zurück. Die Breite wird gemerkt.
export function createSash(sash, panel) {
  const minimum = 120;  // wie min-width in style.css
  const standard = 230;
  const rest = 200;     // so viel bleibt mindestens für Vim
  const key = "explorerBreite";

  const apply = width => { panel.style.width = width + "px"; };
  function set(width) {
    apply(width);
    try { localStorage.setItem(key, width); } catch { /* dann eben nicht gemerkt */ }
  }

  let saved = 0;
  try { saved = Number(localStorage.getItem(key)); } catch { /* Standardbreite */ }
  apply(saved >= minimum ? saved : standard);

  let offset = null; // Abstand Maus zu rechtem Rand, solange gezogen wird

  // Vim behält die Tastatur.
  sash.addEventListener("mousedown", e => e.preventDefault());
  sash.addEventListener("pointerdown", e => {
    if (e.button !== 0) return;
    sash.setPointerCapture(e.pointerId);
    offset = e.clientX - panel.offsetWidth;
    sash.classList.add("zieht");
  });
  sash.addEventListener("pointermove", e => {
    if (offset === null) return;
    set(Math.round(Math.max(minimum, Math.min(e.clientX - offset, window.innerWidth - rest))));
  });
  // Kommt nach dem Loslassen und auch bei einem Abbruch.
  sash.addEventListener("lostpointercapture", () => {
    offset = null;
    sash.classList.remove("zieht");
  });
  sash.addEventListener("dblclick", () => set(standard));
}
