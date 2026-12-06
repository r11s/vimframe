// titlebar.js: own title bar: title, window buttons and what Windows would
// otherwise have done at the frame. frame contains the functions from
// backend.js.
import { t } from "./i18n.js";

export function createTitleBar(frame, onDone) {
  const $ = id => document.getElementById(id);
  const bar = $("titlebar");

  frame.onTitle(text => { $("title").textContent = text; });

  // A click into the bar does not take the keyboard away from Vim.
  bar.addEventListener("mousedown", e => e.preventDefault());

  $("win-min").addEventListener("click", () => frame.minimise());
  $("win-max").addEventListener("click", () => frame.toggleMaximise());
  $("win-close").addEventListener("click", () => {
    frame.closeWindow();
    onDone(); // Vim may ask about unsaved changes
  });

  // Double click to maximise, in case WebView2 does not do it itself.
  bar.addEventListener("dblclick", e => {
    const drag = getComputedStyle(e.target).getPropertyValue("--wails-draggable").trim();
    if (drag === "drag") frame.toggleMaximise();
  });

  // A click on the window border only changes the size and does not go to Vim as
  // a mouse click. Wails sets the arrow for it on body.
  document.addEventListener("mousedown", e => {
    if (document.body.style.cursor.includes("resize") && !document.body.classList.contains("maximiert")) {
      e.preventDefault();
      e.stopPropagation();
    }
  }, true);

  // Button "Maximise" or "Restore": check after every change of size.
  let timer = null;
  async function update() {
    const max = await frame.isMaximised();
    document.body.classList.toggle("maximiert", max);
    const text = t(max ? "restore" : "maximise");
    // Label it correctly at the next change of language, too.
    $("win-max").dataset.i18nTitle = max ? "restore" : "maximise";
    $("win-max").title = text;
    $("win-max").setAttribute("aria-label", text);
  }
  window.addEventListener("resize", () => {
    clearTimeout(timer);
    timer = setTimeout(update, 100);
  });
  update().catch(err => console.error(err));

  // As on Windows: the bar is greyed out when the window is not active.
  window.addEventListener("blur", () => document.body.classList.add("inaktiv"));
  window.addEventListener("focus", () => document.body.classList.remove("inaktiv"));
}
