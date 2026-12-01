// tabs.js: tabs above the editor as in VS Code, one per file open in Vim. The
// bar remembers nothing itself: it shows what Vim reports.
// The preview uses the same tabs (preview-view.js).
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
      // Same file names: add the folder.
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
    // After a switch, move the active tab into view.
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
    onDone(); // Vim may ask a question: the keyboard belongs to it
    action(nr);
  }

  // Vim keeps the keyboard; the middle button shall not scroll.
  bar.addEventListener("mousedown", e => e.preventDefault());
  bar.addEventListener("click", e => run(e.target.closest(".tab-close") ? close : show, numberOf(e)));
  bar.addEventListener("auxclick", e => { if (e.button === 1) run(close, numberOf(e)); });
  bar.addEventListener("wheel", e => { bar.scrollLeft += e.deltaY; }, { passive: true });

  return { update };
}
