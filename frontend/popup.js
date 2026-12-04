// popup.js: a small menu at the mouse pointer (right click on a tab). It looks
// like the menus of the menu bar (menu.js, style.css) but has one level and
// no keyboard use: any key closes it, Esc only that. Vim keeps the focus.
//
// showPopup(x, y, items, onDone): items are { text, run, enabled? }. onDone is
// called before run, so the keyboard goes back to Vim.
let open = null; // the open menu, or null

export function closePopup() {
  if (!open) return;
  const { list, stop } = open;
  open = null;
  list.remove();
  for (const [type, handler, options] of stop) removeEventListener(type, handler, options);
}

export function showPopup(x, y, items, onDone) {
  closePopup();
  const list = document.createElement("div");
  list.className = "menue-liste offen popup";
  list.setAttribute("role", "menu");
  for (const item of items) {
    const enabled = item.enabled !== false;
    const entry = document.createElement("div");
    entry.className = enabled ? "menue-punkt" : "menue-punkt gesperrt";
    entry.setAttribute("role", "menuitem");
    if (!enabled) entry.setAttribute("aria-disabled", "true");
    const text = document.createElement("div");
    text.className = "menue-text";
    text.textContent = item.text;
    entry.append(text);
    if (enabled) {
      entry.addEventListener("pointerenter", () => entry.classList.add("aktiv"));
      entry.addEventListener("pointerleave", () => entry.classList.remove("aktiv"));
      // mousedown, not click: the menu is gone before the next event.
      entry.addEventListener("mousedown", e => {
        if (e.button !== 0) return;
        e.preventDefault();
        e.stopPropagation();
        closePopup();
        onDone?.();
        item.run();
      });
    }
    list.append(entry);
  }
  document.body.append(list);
  // Inside the window, also near the right and the lower edge.
  const box = list.getBoundingClientRect();
  const left = Math.max(0, Math.min(x, document.documentElement.clientWidth - box.width - 4));
  const top = Math.max(0, Math.min(y, document.documentElement.clientHeight - box.height - 4));
  list.style.left = left + "px";
  list.style.top = top + "px";

  // Everything else closes it. The click outside does not arrive anywhere else.
  const outside = e => {
    if (list.contains(e.target)) return;
    e.preventDefault();
    e.stopPropagation();
    closePopup();
  };
  const key = e => {
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
    }
    closePopup();
  };
  const stop = [
    ["mousedown", outside, true],
    ["contextmenu", outside, true],
    ["keydown", key, true],
    ["wheel", () => closePopup(), { capture: true, passive: true }],
    ["resize", () => closePopup(), false],
    ["blur", () => closePopup(), false],
  ];
  for (const [type, handler, options] of stop) addEventListener(type, handler, options);
  open = { list, stop };
}
