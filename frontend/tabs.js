// Tabs über dem Editor wie in VS Code, einer pro in Vim offener Datei.
// Die Leiste merkt sich selbst nichts: sie zeigt, was Vim meldet.
import { t } from "./i18n.js";

export function createTabs(bar, { show, close, onDone }) {
  const parts = path => path.split(/[\\/]/);
  const nameOf = buffer => parts(buffer.name).pop() || t("untitled");
  let current = 0;

  function element(tag, className, text = "") {
    const el = document.createElement(tag);
    el.className = className;
    el.textContent = text;
    return el;
  }

  function update(state) {
    const list = state.list || [];
    const scroll = bar.scrollLeft;
    bar.replaceChildren(...list.map(buffer => {
      const name = nameOf(buffer);
      const tab = element("div", "tab");
      tab.dataset.nr = buffer.nr;
      tab.title = buffer.name || name;
      tab.setAttribute("role", "tab");
      tab.setAttribute("aria-selected", String(buffer.nr === state.current));
      tab.classList.toggle("active", buffer.nr === state.current);
      tab.classList.toggle("modified", buffer.modified);
      tab.append(element("span", "tab-name", name));
      // Gleiche Dateinamen: den Ordner dazuschreiben.
      if (list.some(other => other !== buffer && nameOf(other) === name)) {
        tab.append(element("span", "tab-hint", parts(buffer.name).at(-2) || ""));
      }
      const button = element("button", "tab-close");
      button.tabIndex = -1;
      button.setAttribute("aria-label", t("closeTab", name));
      tab.append(button);
      return tab;
    }));
    bar.scrollLeft = scroll;
    // Nach einem Wechsel den aktiven Tab ins Bild schieben.
    const active = bar.querySelector(".tab.active");
    if (active && current !== state.current) {
      const box = bar.getBoundingClientRect();
      const own = active.getBoundingClientRect();
      if (own.left < box.left) bar.scrollLeft -= box.left - own.left;
      else if (own.right > box.right) bar.scrollLeft += own.right - box.right;
    }
    current = state.current;
  }

  const numberOf = e => Number(e.target.closest(".tab")?.dataset.nr || 0);
  function run(action, nr) {
    if (!nr) return;
    onDone(); // Vim fragt eventuell nach: die Tastatur gehört ihm
    action(nr);
  }

  // Vim behält die Tastatur; die mittlere Taste soll nicht scrollen.
  bar.addEventListener("mousedown", e => e.preventDefault());
  bar.addEventListener("click", e => run(e.target.closest(".tab-close") ? close : show, numberOf(e)));
  bar.addEventListener("auxclick", e => { if (e.button === 1) run(close, numberOf(e)); });
  bar.addEventListener("wheel", e => { bar.scrollLeft += e.deltaY; }, { passive: true });

  return { update };
}
