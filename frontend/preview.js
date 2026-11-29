// Stellt Markdown dar. Bearbeitet wird nur in Vim.
//
// Eine fremde Datei darf hier nichts ausführen und nichts laden: HTML in der
// Datei wird als Text gezeigt, Links haben kein Ziel, Bilder sind nur
// Platzhalter. Zusätzlich gilt die Content-Security-Policy in preview.html.
export function createPreview(panel, body) {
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

  function hint(text) {
    const p = document.createElement("p");
    p.className = "md-hint";
    p.textContent = text;
    body.replaceChildren(p);
  }

  return {
    // doc: { text, tooBig } oder null
    show(doc) {
      if (!doc) return hint("Keine Markdown-Datei.");
      if (doc.tooBig) return hint("Die Datei ist für die Vorschau zu gross.");
      body.innerHTML = md.render(doc.text);
    },
    // Rollt so, dass die Zeile (ab 1) zu sehen ist.
    follow(cursor) {
      if (cursor < 1) return;
      const line = cursor - 1;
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
    },
  };
}
