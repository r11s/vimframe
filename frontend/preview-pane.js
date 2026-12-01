// preview-pane.js: the preview in the main window: right of the editor or below
// it, with a divider to drag. A double click on it splits in half again.
import { createPreviewView } from "./preview-view.js";

// Smallest size of the preview, and what remains for Vim at least.
const sides = {
  right: { size: "width", end: "right", mouse: "clientX", offset: "offsetWidth", min: 150, rest: 200 },
  below: { size: "height", end: "bottom", mouse: "clientY", offset: "offsetHeight", min: 80, rest: 120 },
};

// area contains editor, divider (sash) and preview (pane). onResize: the user
// has changed the size.
export function createPreviewPane({ area, sash, pane, focusEditor, onResize }) {
  const find = selector => pane.querySelector(selector);
  const view = createPreviewView({
    bar: find("#preview-tabs"), panel: find("#preview"), body: find("#preview-body"),
    onDone: focusEditor,
  });

  let side = "right";
  const sizes = {}; // dragged size per side, without: half

  // Without an own size the one from style.css applies.
  function apply() {
    pane.style.width = "";
    pane.style.height = "";
    if (sizes[side]) pane.style[sides[side].size] = sizes[side] + "px";
  }

  let offset = null; // distance mouse to edge while dragging
  // Vim keeps the keyboard.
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
  // Comes after releasing and also when dragging is cancelled.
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

  // After a click into the preview the keyboard belongs to Vim again. If text is
  // selected, it stays here until it is copied or another key arrives.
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
    // Ctrl+C, Cmd+C and the modifier keys themselves stay here.
    if (["Control", "Meta", "Shift", "Alt"].includes(e.key)) return;
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "c") return;
    focusEditor();
  });

  return {
    view,
    // Dragged sizes, 0: half.
    sizes: () => ({ width: sizes.right || 0, height: sizes.below || 0 }),
    setSizes(width, height) {
      sizes.right = width;
      sizes.below = height;
      apply();
    },
    // where: "right" or "below"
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
