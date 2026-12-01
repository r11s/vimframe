// markdown.js: displays Markdown, for the reading view. Editing happens only in
// Vim.
//
// A file from elsewhere must not run or load anything here: HTML in the file is
// shown as text, links have no target, images are only placeholders. The
// Content-Security-Policy in index.html applies in addition.
import { t } from "./i18n.js";

// panel scrolls, body in it gets the text.
export function createMarkdown(panel, body) {
  const md = window.markdownit({ html: false, linkify: false });
  const escape = md.utils.escapeHtml;

  // Every block gets its lines in the source text, for scrolling along.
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
    `<span class="md-image">${escape(t("image", tokens[i].content || tokens[i].attrGet("src") || ""))}</span>`;

  function hint(text) {
    const p = document.createElement("p");
    p.className = "md-hint";
    p.textContent = text;
    body.replaceChildren(p);
  }

  return {
    // doc: { text, tooBig }
    show(doc) {
      if (doc.tooBig) return hint(t("tooBig"));
      body.innerHTML = md.render(doc.text);
    },
    // Scrolls so that the line (from 1) is visible.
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
      // With long blocks, for example code, go a proportional part into them.
      const start = Number(block.dataset.line);
      const length = Math.max(Number(block.dataset.end) - start, 1);
      const y = box.top - view.top + box.height * Math.min((line - start) / length, 1);
      if (y < 0 || y > view.height - 40) panel.scrollTop += y - view.height * 0.3;
    },
  };
}
