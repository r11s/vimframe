// Markdown-Vorschau neben Vim. Bearbeitet wird nur in Vim.
//
// Eine fremde Datei darf hier nichts ausführen und nichts laden: HTML in der
// Datei wird als Text gezeigt, Links haben kein Ziel, Bilder sind nur
// Platzhalter. Zusätzlich gilt die Content-Security-Policy in index.html.
export function createPreview(panel, body, { onDone }) {
  const md = window.markdownit({ html: false, linkify: false });
  const escape = md.utils.escapeHtml;

  // Jeder Block bekommt seine Zeilen aus dem Quelltext, zum Mitscrollen.
  md.core.ruler.push("zeilen", state => {
    for (const token of state.tokens) {
      if (token.map && token.nesting >= 0) {
        token.attrSet("data-line", String(token.map[0]));
        token.attrSet("data-end", String(token.map[1]));
      }
    }
  });
  md.renderer.rules.link_open = (tokens, i) =>
    `<a class="md-link" title="${escape(tokens[i].attrGet("href") || "")}">`;
  md.renderer.rules.image = (tokens, i) =>
    `<span class="md-image">Bild: ${escape(tokens[i].content || tokens[i].attrGet("src") || "")}</span>`;

  let seq = 0;
  let shown = 0;       // Buffer, dessen Text zu sehen ist (0: keiner)
  let cursor = { line: 0, buffer: 0 };

  // Rollt so, dass die Cursorzeile zu sehen ist.
  function follow() {
    if (panel.hidden || !shown || cursor.buffer !== shown || cursor.line < 1) return;
    const line = cursor.line - 1;
    let block = null;
    for (const el of body.querySelectorAll("[data-line]")) {
      if (Number(el.dataset.line) <= line) block = el;
    }
    if (!block) {
      panel.scrollTop = 0;
      return;
    }
    const box = block.getBoundingClientRect();
    const view = panel.getBoundingClientRect();
    // Bei langen Blöcken, z. B. Code, anteilig hineinrechnen.
    const start = Number(block.dataset.line);
    const length = Math.max(Number(block.dataset.end) - start, 1);
    const y = box.top - view.top + box.height * Math.min((line - start) / length, 1);
    if (y < 0 || y > view.height - 40) panel.scrollTop += y - view.height * 0.3;
  }

  function hint(text) {
    const p = document.createElement("p");
    p.className = "md-hint";
    p.textContent = text;
    body.replaceChildren(p);
    shown = 0;
  }

  // Nach einem Klick gehört die Tastatur wieder Vim, ausser man hat Text
  // markiert, um ihn zu kopieren.
  panel.addEventListener("mouseup", () => {
    if (window.getSelection().isCollapsed) onDone();
  });
  new ResizeObserver(follow).observe(panel);

  return {
    update(state) {
      if (state.seq <= seq) return;
      seq = state.seq;
      if (!state.markdown) return hint("Die aktive Datei ist kein Markdown.");
      if (state.tooBig) return hint("Die Datei ist für die Vorschau zu gross.");
      if (shown !== state.buffer) panel.scrollTop = 0;
      shown = state.buffer;
      body.innerHTML = md.render(state.text || "");
      follow();
    },
    setCursor(line, buffer) {
      if (line === cursor.line && buffer === cursor.buffer) return;
      cursor = { line, buffer };
      follow();
    },
    clear() {
      body.replaceChildren();
      shown = 0;
    },
  };
}
