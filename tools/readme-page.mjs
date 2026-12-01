// readme-page.mjs: makes the web page docs/readme.html from README.md, in the
// look of the other pages of the website. Run it from the project folder:
//
//   node tools/readme-page.mjs
//
// Run it again after every change of README.md, and commit docs/readme.html.
// It uses markdown-it from frontend/vendor/, so nothing has to be installed.

import { createRequire } from "node:module";
import { readFileSync, writeFileSync } from "node:fs";

const require = createRequire(import.meta.url);
const markdownit = require("../frontend/vendor/markdown-it.min.js");

const github = "https://github.com/r11s/vimframe";
const site = "https://r11s.github.io/vimframe/";

let text = readFileSync("README.md", "utf8").replace(/\r\n/g, "\n");
// The title and the centered picture are already on the home page.
text = text.replace(/^# .*\n+/, "").replace(/<p align="center">[\s\S]*?<\/p>\n+/, "");

// The same ids as GitHub makes, so that links like #where-settings-are-stored work.
const used = new Map();
function slug(heading) {
  const base = heading.trim().toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, "").replace(/\s/g, "-");
  const count = used.get(base) || 0;
  used.set(base, count + 1);
  return count ? `${base}-${count}` : base;
}

const md = markdownit({ html: true });
const headings = [];
md.core.ruler.push("heading_ids", state => {
  const tokens = state.tokens;
  tokens.forEach((token, i) => {
    if (token.type !== "heading_open") return;
    const inline = tokens[i + 1];
    const label = inline.children.map(c => c.content).join("");
    token.attrSet("id", slug(label));
    if (token.tag === "h2") headings.push({ id: token.attrGet("id"), label });
  });
  // Links: the website's own pages are relative, files of the project are on GitHub.
  for (const token of tokens) {
    for (const child of token.children || []) {
      if (child.type !== "link_open") continue;
      let href = child.attrGet("href");
      if (href.startsWith(site)) href = href.slice(site.length);
      else if (!/^([a-z][a-z0-9+.-]*:|#|\/\/)/i.test(href)) href = `${github}/blob/main/${href}`;
      child.attrSet("href", href);
    }
  }
});

const body = md.render(text);
const ids = new Set(headings.map(h => h.id));
for (const [, id] of body.matchAll(/href="#([^"]+)"/g)) {
  if (!ids.has(id) && !new RegExp(`id="${id}"`).test(body)) console.warn(`No heading for #${id}`);
}

const contents = headings.map(h => `<a href="#${h.id}">${md.utils.escapeHtml(h.label)}</a>`).join("\n    ");
const nav = ["Home|index.html", "Windows|windows.html", "Linux|linux.html", "macOS|macos.html", "README|readme.html"]
  .map(item => {
    const [name, file] = item.split("|");
    return `    <a href="${file}"${file === "readme.html" ? ' aria-current="page"' : ""}>${name}</a>`;
  }).join("\n");

const page = `<!doctype html>
<html lang="en" data-theme="light">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>vimframe README</title>
<meta name="description" content="How to use vimframe: menus, reading view, color schemes, settings and known limitations.">
<link rel="icon" type="image/png" href="favicon.png">
<link rel="stylesheet" href="style.css">
<script src="theme.js"></script>
</head>
<body>
<button id="theme" type="button" hidden></button>
<main>
  <nav>
${nav}
  </nav>

  <h1 class="page">README</h1>
  <p class="lead">Everything about using vimframe. This page is made from the
    <a href="${github}/blob/main/README.md">README on GitHub</a>.</p>
  <p class="contents">
    ${contents}
  </p>

  <div class="readme">
${body}
  </div>

  <footer>
    MIT license, Copyright (c) 2026 Rainer Strauss
  </footer>
</main>
</body>
</html>
`;
writeFileSync("docs/readme.html", page);
console.log(`docs/readme.html: ${headings.length} sections`);
