// Eigene Titelleiste: Titel, Fensterknöpfe und was sonst Windows am
// Rahmen erledigt hätte. frame enthält die Funktionen aus backend.js.
import { t } from "./i18n.js";

export function createTitleBar(frame, onDone) {
  const $ = id => document.getElementById(id);
  const bar = $("titlebar");

  frame.onTitle(text => { $("title").textContent = text; });

  // Ein Klick in die Leiste nimmt Vim die Tastatur nicht weg.
  bar.addEventListener("mousedown", e => e.preventDefault());

  $("win-min").addEventListener("click", () => frame.minimise());
  $("win-max").addEventListener("click", () => frame.toggleMaximise());
  $("win-close").addEventListener("click", () => {
    frame.closeWindow();
    onDone(); // Vim fragt eventuell wegen ungespeicherter Änderungen
  });

  // Doppelklick zum Maximieren, falls WebView2 das nicht selbst macht.
  bar.addEventListener("dblclick", e => {
    const drag = getComputedStyle(e.target).getPropertyValue("--wails-draggable").trim();
    if (drag === "drag") frame.toggleMaximise();
  });

  // Ein Klick auf den Fensterrand ändert nur die Grösse und geht nicht
  // als Mausklick an Vim. Den Pfeil dafür setzt Wails auf body.
  document.addEventListener("mousedown", e => {
    if (document.body.style.cursor.includes("resize") && !document.body.classList.contains("maximiert")) {
      e.preventDefault();
      e.stopPropagation();
    }
  }, true);

  // Knopf "Maximieren" oder "Verkleinern": nach jeder Grössenänderung prüfen.
  let timer = null;
  async function update() {
    const max = await frame.isMaximised();
    document.body.classList.toggle("maximiert", max);
    const text = t(max ? "restore" : "maximise");
    // Auch beim nächsten Sprachwechsel richtig beschriften.
    $("win-max").dataset.i18nTitle = max ? "restore" : "maximise";
    $("win-max").title = text;
    $("win-max").setAttribute("aria-label", text);
  }
  window.addEventListener("resize", () => {
    clearTimeout(timer);
    timer = setTimeout(update, 100);
  });
  update().catch(err => console.error(err));

  // Wie bei Windows: Leiste ausgegraut, wenn das Fenster nicht aktiv ist.
  window.addEventListener("blur", () => document.body.classList.add("inaktiv"));
  window.addEventListener("focus", () => document.body.classList.remove("inaktiv"));
}
