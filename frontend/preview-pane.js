// Die Vorschau im Hauptfenster: rechts neben dem Editor oder darunter, mit
// einem Trennstrich zum Ziehen. Ein Doppelklick darauf teilt wieder hälftig.
import { createPreviewView } from "./preview-view.js";

// Kleinste Grösse der Vorschau, und was für Vim mindestens bleibt.
const sides = {
  right: { size: "width", end: "right", mouse: "clientX", offset: "offsetWidth", min: 150, rest: 200 },
  below: { size: "height", end: "bottom", mouse: "clientY", offset: "offsetHeight", min: 80, rest: 120 },
};

// area enthält Editor, Trennstrich (sash) und Vorschau (pane). onResize: der
// Benutzer hat die Grösse geändert.
export function createPreviewPane({ area, sash, pane, focusEditor, onResize }) {
  const find = selector => pane.querySelector(selector);
  const view = createPreviewView({
    bar: find("#preview-tabs"), panel: find("#preview"), body: find("#preview-body"),
    onDone: focusEditor,
  });

  let side = "right";
  const sizes = {}; // gezogene Grösse je Seite, ohne: die Hälfte

  // Ohne eigene Grösse gilt die aus style.css.
  function apply() {
    pane.style.width = "";
    pane.style.height = "";
    if (sizes[side]) pane.style[sides[side].size] = sizes[side] + "px";
  }

  let offset = null; // Abstand Maus zu Kante, solange gezogen wird
  // Vim behält die Tastatur.
  sash.addEventListener("mousedown", e => e.preventDefault());
  sash.addEventListener("pointerdown", e => {
    if (e.button !== 0) return;
    const s = sides[side];
    sash.setPointerCapture(e.pointerId);
    offset = area.getBoundingClientRect()[s.end] - e[s.mouse] - pane[s.offset];
    sash.classList.add("zieht");
  });
  sash.addEventListener("pointermove", e => {
    if (offset === null) return;
    const s = sides[side];
    const box = area.getBoundingClientRect();
    const wanted = box[s.end] - e[s.mouse] - offset;
    sizes[side] = Math.round(Math.max(s.min, Math.min(wanted, box[s.size] - s.rest)));
    apply();
  });
  // Kommt nach dem Loslassen und auch bei einem Abbruch.
  sash.addEventListener("lostpointercapture", () => {
    offset = null;
    sash.classList.remove("zieht");
    onResize();
  });
  sash.addEventListener("dblclick", () => {
    delete sizes[side];
    apply();
    onResize();
  });

  // Nach einem Klick in die Vorschau gehört die Tastatur wieder Vim. Ist Text
  // markiert, bleibt sie, bis er kopiert ist oder eine andere Taste kommt.
  const selected = () => !window.getSelection().isCollapsed;
  find("#preview").addEventListener("pointerdown", () => {
    window.addEventListener("pointerup", () => setTimeout(() => {
      if (!selected()) focusEditor();
    }), { once: true });
  });
  document.addEventListener("copy", () => {
    if (!pane.hidden && selected()) setTimeout(focusEditor);
  });
  document.addEventListener("keydown", e => {
    if (pane.hidden || e.target !== document.body || !selected()) return;
    // Strg+C, Cmd+C und die Zusatztasten selbst bleiben hier.
    if (["Control", "Meta", "Shift", "Alt"].includes(e.key)) return;
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "c") return;
    focusEditor();
  });

  return {
    view,
    // Gezogene Grössen, 0: die Hälfte.
    sizes: () => ({ width: sizes.right || 0, height: sizes.below || 0 }),
    setSizes(width, height) {
      sizes.right = width;
      sizes.below = height;
      apply();
    },
    // where: "right" oder "below"
    show(where) {
      side = where;
      area.dataset.preview = where;
      apply();
      pane.hidden = false;
      sash.hidden = false;
    },
    hide() {
      pane.hidden = true;
      sash.hidden = true;
      delete area.dataset.preview;
      view.clear();
    },
  };
}
