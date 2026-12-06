// statusbar.js: status bar at the bottom as in VS Code. It only shows what Vim
// reports.
import { t } from "./i18n.js";

// The names of the modes (i18n.js) for what Vim's mode() returns. Others, like
// a question of Vim, show nothing.
const modes = {
  n: "modeNormal", i: "modeInsert", R: "modeReplace", c: "modeCommand",
  v: "modeVisual", V: "modeVisualLine", "\x16": "modeVisualBlock",
  s: "modeSelect", S: "modeSelectLine", "\x13": "modeSelectBlock",
  t: "modeTerminal",
};

export function createStatusBar(bar) {
  const eol = { unix: "LF", dos: "CRLF", mac: "CR" };
  const set = (name, text) => { bar.querySelector("#status-" + name).textContent = text; };

  let last = null;
  function update(status) {
    last = status;
    set("mode", modes[status.mode] ? t(modes[status.mode]) : "");
    const shown = status.line > 0; // not in a terminal window
    set("position", shown ? t("position", status.line, status.column) : "");
    const encoding = shown ? status.encoding.toUpperCase() : "";
    set("encoding", shown && status.bom ? t("withBom", encoding) : encoding);
    set("eol", shown ? eol[status.format] || status.format : "");
    set("filetype", shown ? status.filetype || t("noFiletype") : "");
  }

  // Vim keeps the keyboard.
  bar.addEventListener("mousedown", e => e.preventDefault());

  // Label anew after a change of language.
  const refresh = () => { if (last) update(last); };

  return { update, refresh };
}
