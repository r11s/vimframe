// sash.js: divider as in VS Code: dragging changes the width of the explorer, a
// double click resets it. The width is remembered.
export function createSash(sash, panel) {
  const minimum = 120;  // like min-width in style.css
  const standard = 230;
  const rest = 200;     // this much remains for Vim at least
  const key = "explorerBreite";

  const apply = width => { panel.style.width = width + "px"; };
  function set(width) {
    apply(width);
    try { localStorage.setItem(key, width); } catch { /* then it is just not remembered */ }
  }

  let saved = 0;
  try { saved = Number(localStorage.getItem(key)); } catch { /* standard width */ }
  apply(saved >= minimum ? saved : standard);

  let offset = null; // distance mouse to right edge while dragging

  // Vim keeps the keyboard.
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
  // Comes after releasing and also when dragging is cancelled.
  sash.addEventListener("lostpointercapture", () => {
    offset = null;
    sash.classList.remove("zieht");
  });
  sash.addEventListener("dblclick", () => set(standard));
}
