// Statusleiste unten wie in VS Code. Sie zeigt nur an, was Vim meldet.
export function createStatusBar(bar) {
  const eol = { unix: "LF", dos: "CRLF", mac: "CR" };
  const set = (name, text) => { bar.querySelector("#status-" + name).textContent = text; };

  function update(status) {
    const shown = status.line > 0; // nicht in einem Terminalfenster
    set("position", shown ? `Zeile ${status.line}, Spalte ${status.column}` : "");
    set("encoding", shown ? status.encoding.toUpperCase() + (status.bom ? " mit BOM" : "") : "");
    set("eol", shown ? eol[status.format] || status.format : "");
    set("filetype", shown ? status.filetype || "Kein Dateityp" : "");
  }

  // Vim behält die Tastatur.
  bar.addEventListener("mousedown", e => e.preventDefault());

  return { update };
}
