// Trennlinie wie in VS Code: Ziehen ändert die Breite des Feldes daneben,
// Doppelklick setzt sie zurück. Die Breite wird gemerkt.
// standard: Zahl (Pixel) oder z. B. "50%". fromRight: Feld rechts der Linie.
// minimum wie min-width in style.css.
export function createSash(sash, panel,
  { key = "explorerBreite", standard = 230, minimum = 120, fromRight = false } = {}) {
  const rest = 200; // so viel bleibt mindestens für Vim

  const apply = width => {
    panel.style.width = typeof width === "number" ? width + "px" : width;
  };
  function set(width) {
    apply(width);
    try { localStorage.setItem(key, width); } catch { /* dann eben nicht gemerkt */ }
  }

  let saved = 0;
  try { saved = Number(localStorage.getItem(key)); } catch { /* Standardbreite */ }
  apply(saved >= minimum ? saved : standard);

  let offset = null; // Abstand Maus zum festen Rand, solange gezogen wird

  // Vim behält die Tastatur.
  sash.addEventListener("mousedown", e => e.preventDefault());
  sash.addEventListener("pointerdown", e => {
    if (e.button !== 0) return;
    sash.setPointerCapture(e.pointerId);
    offset = fromRight ? e.clientX + panel.offsetWidth : e.clientX - panel.offsetWidth;
    sash.classList.add("zieht");
  });
  sash.addEventListener("pointermove", e => {
    if (offset === null) return;
    const width = fromRight ? offset - e.clientX : e.clientX - offset;
    set(Math.round(Math.max(minimum, Math.min(width, window.innerWidth - rest))));
  });
  // Kommt nach dem Loslassen und auch bei einem Abbruch.
  sash.addEventListener("lostpointercapture", () => {
    offset = null;
    sash.classList.remove("zieht");
  });
  sash.addEventListener("dblclick", () => {
    apply(standard);
    try { localStorage.removeItem(key); } catch { /* war nie gemerkt */ }
  });
}
