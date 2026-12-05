// tabs.js: tabs above the editor as in VS Code, one per file open in Vim. The
// bar remembers nothing itself: it shows what Vim reports.
// Markdown, HTML, image and other binary files get a sign that switches the
// reading view on and off. While the settings page is open, it has a tab of its
// own at the end (state.settings is its title); it belongs to no file of Vim.
import { t } from "./i18n.js";
import { showPopup } from "./popup.js";

// The sign: a page with lines of text.
const article = '<svg viewBox="0 0 16 16" aria-hidden="true">'
  + '<rect x="2.5" y="1.5" width="11" height="13" rx="2"/>'
  + '<path d="M5 5h6M5 8h6M5 11h4"/></svg>';

export function createTabs(bar, { show, close, closeOthers, view, onDone, settings }) {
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
    const tabs = list.map(buffer => {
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
      if (buffer.markdown || buffer.html || buffer.image || buffer.svg || buffer.binary) {
        const sign = element("button", "tab-view");
        sign.innerHTML = article;
        sign.tabIndex = -1;
        sign.title = t(buffer.reading ? "backToVim" : "readingView");
        sign.setAttribute("aria-label", t("readingView") + ": " + name);
        sign.setAttribute("aria-pressed", String(!!buffer.reading));
        tab.append(sign);
      }
      const button = element("button", "tab-close");
      button.tabIndex = -1;
      button.setAttribute("aria-label", t("closeTab", name));
      tab.append(button);
      return tab;
    });
    if (state.settings) {
      const tab = element("div", "tab settings-tab active");
      tab.dataset.settings = "1";
      tab.setAttribute("role", "tab");
      tab.setAttribute("aria-selected", "true");
      tab.append(element("span", "tab-name", state.settings));
      const button = element("button", "tab-close");
      button.tabIndex = -1;
      button.setAttribute("aria-label", t("closeTab", state.settings));
      tab.append(button);
      tabs.push(tab);
    }
    bar.replaceChildren(...tabs);
    bar.scrollLeft = scroll;
    // After a switch, move the active tab into view.
    const active = bar.querySelector(".tab.active");
    if (active && (current !== state.current || state.settings)) {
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
  bar.addEventListener("click", e => {
    // The tab of the settings page: its × closes it, a click on it does nothing.
    if (e.target.closest(".settings-tab")) {
      if (e.target.closest(".tab-close")) settings.close();
      return;
    }
    const action = e.target.closest(".tab-close") ? close
      : e.target.closest(".tab-view") ? view : show;
    run(action, numberOf(e));
  });
  bar.addEventListener("auxclick", e => {
    if (e.button !== 1) return;
    if (e.target.closest(".settings-tab")) settings.close();
    else run(close, numberOf(e));
  });
  // Right click: a small menu for the tab. The menu of the web view never opens
  // over the tabs (also not from the menu key).
  bar.addEventListener("contextmenu", e => {
    e.preventDefault();
    e.stopPropagation();
    const nr = numberOf(e);
    if (!nr) return;
    showPopup(e.clientX, e.clientY, [
      { text: t("closeOthers"), enabled: bar.querySelectorAll(".tab").length > 1,
        run: () => closeOthers(nr) },
    ], onDone);
  });
  bar.addEventListener("wheel", e => { bar.scrollLeft += e.deltaY; }, { passive: true });

  return { update };
}
