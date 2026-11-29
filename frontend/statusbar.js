// Statusleiste unten wie in VS Code. Sie zeigt nur an, was Vim meldet.
import { t } from "./i18n.js";

export function createStatusBar(bar) {
  const eol = { unix: "LF", dos: "CRLF", mac: "CR" };
  const set = (name, text) => { bar.querySelector("#status-" + name).textContent = text; };

  let last = null;
  function update(status) {
    last = status;
    const shown = status.line > 0; // nicht in einem Terminalfenster
    set("position", shown ? t("position", status.line, status.column) : "");
    const encoding = shown ? status.encoding.toUpperCase() : "";
    set("encoding", shown && status.bom ? t("withBom", encoding) : encoding);
    set("eol", shown ? eol[status.format] || status.format : "");
    set("filetype", shown ? status.filetype || t("noFiletype") : "");
  }

  // Vim behält die Tastatur.
  bar.addEventListener("mousedown", e => e.preventDefault());

  // Nach einem Sprachwechsel neu beschriften.
  const refresh = () => { if (last) update(last); };

  return { update, refresh };
}
