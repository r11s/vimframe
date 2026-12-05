// readme-page.mjs: makes the web pages of the website that come from Markdown
// files, in the look of the other pages:
//
//   docs/readme.html    from README.md
//   docs/manual.html    from manual/vimframe/en.md
//   docs/handbuch.html  from manual/vimframe/de.md
//   docs/essay.html     from essay/wer-programmiert-hier.md
//   docs/ai.html        from AI.md
//   docs/build.html     from BUILD.md
//   docs/roadmap.html   from ROADMAP.md
//   docs/licenses.html  from THIRD-PARTY-LICENSES.md
//
// It also copies LICENSE and the license texts of the libraries into docs/ (the
// list "copies" below). Nothing on the website leads to GitHub except the link to
// the repository itself: a link in a Markdown file to another file of the project
// must have a page or a copy here, otherwise the script stops with an error.
//
// Run it from the project folder:
//
//   node tools/readme-page.mjs
//
// Run it again after every change of one of these files, and commit the pages.
// It uses markdown-it from frontend/vendor/, so nothing has to be installed.
// (The name is from the time when README.md was the only one.)

import { createRequire } from "node:module";
import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";

const require = createRequire(import.meta.url);
const markdownit = require("../frontend/vendor/markdown-it.min.js");

const site = "https://r11s.github.io/vimframe/";

// The pages in the menu of the website, in this order.
const menu = [
  ["Home", "index.html"], ["Windows", "windows.html"], ["Linux", "linux.html"],
  ["macOS", "macos.html"], ["README", "readme.html"], ["Manual", "manual.html"],
  ["Handbuch", "handbuch.html"], ["Essay", "essay.html"],
];

// What is made. "drop" is a part of the text that the page does not need: the
// title and the centered picture are already on the home page (README), the
// contents list is made again from the headings (manuals).
const jobs = [
  {
    source: "README.md", out: "readme.html", lang: "en", title: "VimFrame README",
    heading: "README",
    description: "How to use VimFrame: menus, reading view, color schemes, settings and known limitations.",
    lead: "Everything about using VimFrame.",
    drop: [/^# .*\n+/, /<p align="center">[\s\S]*?<\/p>\n+/],
  },
  {
    source: "manual/vimframe/en.md", out: "manual.html", lang: "en", title: "VimFrame manual",
    heading: "Manual",
    description: "The VimFrame manual: windows, files and folders, reading view, web server, printing code, settings.",
    lead: `How you work with VimFrame, step by step.
    The same in German: <a href="handbuch.html">Handbuch</a>.`,
    drop: [/^# .*\n+/, /^## Contents\n+(- .*\n)+\n/m],
  },
  {
    source: "manual/vimframe/de.md", out: "handbuch.html", lang: "de", title: "VimFrame Handbuch",
    heading: "Handbuch",
    description: "Das Handbuch von VimFrame: Fenster, Dateien und Ordner, Leseansicht, Webserver, Code drucken, Einstellungen.",
    lead: `Die Arbeit mit VimFrame, Schritt für Schritt.
    Dasselbe auf Englisch: <a href="manual.html">Manual</a>.`,
    drop: [/^# .*\n+/, /^## Inhalt\n+(- .*\n)+\n/m],
  },
  {
    source: "essay/wer-programmiert-hier.md", out: "essay.html", lang: "de", title: "Wer programmiert hier?",
    heading: "Wer programmiert hier?",
    description: "Eine Abhandlung über KI, Mensch und das Schreiben von Programmen: Urheberschaft, Absicht, Verstehen, Verantwortung.",
    lead: `Die kurze Fassung, wer was tut, steht auf der Seite
    <a href="ai.html">AI and the developer</a> (englisch).`,
    drop: [/^# .*\n+/],
  },
  {
    source: "AI.md", out: "ai.html", lang: "en", title: "AI and the developer",
    heading: "AI and the developer",
    description: "Who does what in VimFrame, the human or the AI, and who is responsible.",
    drop: [/^# .*\n+/],
  },
  {
    source: "BUILD.md", out: "build.html", lang: "en", title: "Building VimFrame",
    heading: "Building VimFrame",
    description: "How to build VimFrame from the source, step by step for each system.",
    drop: [/^# .*\n+/],
  },
  {
    source: "ROADMAP.md", out: "roadmap.html", lang: "en", title: "VimFrame roadmap",
    heading: "Roadmap",
    description: "What is planned for VimFrame, in the order we intend to do it.",
    drop: [/^# .*\n+/],
  },
  {
    source: "THIRD-PARTY-LICENSES.md", out: "licenses.html", lang: "en", title: "VimFrame third-party licenses",
    heading: "Third-party licenses",
    description: "The licenses of the software VimFrame uses.",
    drop: [/^# .*\n+/],
  },
];

// Files of the project that a page of the website may link to: Markdown files that
// have a page here, and files that are copied into docs/.
const pages = {
  "README.md": "readme.html", "AI.md": "ai.html", "BUILD.md": "build.html",
  "ROADMAP.md": "roadmap.html", "THIRD-PARTY-LICENSES.md": "licenses.html",
  "essay/wer-programmiert-hier.md": "essay.html",
  "manual/vimframe/en.md": "manual.html", "manual/vimframe/de.md": "handbuch.html",
};
const copies = {
  "LICENSE": "LICENSE.txt",
  "frontend/vendor/LICENSE.dompurify.txt": "licenses/LICENSE.dompurify.txt",
  "frontend/vendor/LICENSE.markdown-it.txt": "licenses/LICENSE.markdown-it.txt",
  "frontend/vendor/LICENSE.xterm.txt": "licenses/LICENSE.xterm.txt",
};
mkdirSync("docs/licenses", { recursive: true });
for (const [from, to] of Object.entries(copies)) copyFileSync(from, `docs/${to}`);

function build(job) {
  let text = readFileSync(job.source, "utf8").replace(/\r\n/g, "\n");
  for (const part of job.drop) text = text.replace(part, "");

  // The same ids as GitHub makes, so that links like #where-settings-are-stored work.
  const used = new Map();
  const slug = heading => {
    const base = heading.trim().toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, "").replace(/\s/g, "-");
    const count = used.get(base) || 0;
    used.set(base, count + 1);
    return count ? `${base}-${count}` : base;
  };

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
    // Links: the website's own pages are relative; a link to a file of the project
    // goes to its page or its copy in docs/. Only the repository itself is on GitHub.
    for (const token of tokens) {
      for (const child of token.children || []) {
        if (child.type !== "link_open") continue;
        let href = child.attrGet("href");
        if (href.startsWith(site)) href = href.slice(site.length);
        else if (!/^([a-z][a-z0-9+.-]*:|#|\/\/)/i.test(href)) {
          const [file, fragment] = href.split("#");
          const target = pages[file] || copies[file];
          if (!target) throw new Error(`${job.out}: the link to ${href} has no page or copy in docs/`);
          href = fragment ? `${target}#${fragment}` : target;
        }
        child.attrSet("href", href);
      }
    }
  });

  const body = md.render(text);
  const ids = new Set(headings.map(h => h.id));
  // markdown-it writes non-ASCII characters in a link as %XX, the browser reads them back.
  for (const [, raw] of body.matchAll(/href="#([^"]+)"/g)) {
    const id = decodeURIComponent(raw);
    if (!ids.has(id) && !body.includes(`id="${id}"`)) console.warn(`${job.out}: no heading for #${id}`);
  }

  const contents = headings.map(h => `<a href="#${h.id}">${md.utils.escapeHtml(h.label)}</a>`).join("\n    ");
  const nav = menu.map(([name, file]) =>
    `    <a href="${file}"${file === job.out ? ' aria-current="page"' : ""}>${name}</a>`).join("\n");

  const page = `<!doctype html>
<html lang="${job.lang}" data-theme="light">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${job.title}</title>
<meta name="description" content="${job.description}">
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

  <h1 class="page">${job.heading}</h1>
${job.lead ? `  <p class="lead">${job.lead}</p>\n` : ""}
  <p class="contents">
    ${contents}
  </p>

  <div class="readme">
${body}
  </div>

  <footer>
    <a href="LICENSE.txt">MIT license</a>, Copyright (c) 2026 Rainer Strauss
  </footer>
</main>
</body>
</html>
`;
  writeFileSync(`docs/${job.out}`, page);
  console.log(`docs/${job.out}: ${headings.length} sections`);
}

for (const job of jobs) build(job);
