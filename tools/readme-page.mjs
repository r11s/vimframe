// readme-page.mjs: makes the generated pages of the website, in the look of the
// other pages. The website has two languages, English in docs/en/ and German in
// docs/de/, with the same file names in both. Made from Markdown files:
//
//   en/readme.html     README.md                         de/readme.html    de/README.md
//   en/manual.html     manual/vimframe/en.md             de/manual.html    manual/vimframe/de.md
//   en/essay.html      essay/who-programs-here.md        de/essay.html     essay/wer-programmiert-hier.md
//   en/ai.html         AI.md                             de/ai.html        de/AI.md
//   en/build.html      BUILD.md                          de/build.html     de/BUILD.md
//   en/roadmap.html    ROADMAP.md                        de/roadmap.html   de/ROADMAP.md
//
// (A page is made when its entry is in the list "jobs" below; the German pages that
// are not written yet are not in it.) It also
//
//   - writes the menu (<nav>) and the footer of the pages written by hand
//     (index, windows, linux, macos in each language): the menu has the pages that
//     exist, and a link to the same page in the other language, if there is one;
//   - copies LICENSE into docs/ (list "copies"). The license is English only, the
//     German pages link to it. The texts of the libraries are not on the website:
//     a link to THIRD-PARTY-LICENSES.md goes to the file in the repository (list
//     "repoFiles");
//   - writes the lines for search engines and link previews into the head of every
//     page (between "<!-- seo -->" and "<!-- /seo -->"): the address of the page
//     itself (canonical), its other language (hreflang) and the Open Graph and
//     Twitter tags; the same for the start page docs/index.html, and the file
//     docs/sitemap.xml;
//   - writes the small pages at the old addresses (docs/windows.html and so on) that
//     send the visitor to the new place (list "moved");
//   - compares the two languages and warns about a page that exists in one language
//     only, and about a page that has a different number of sections in the two
//     languages (the texts are written by hand in both, so this is how a missing
//     paragraph shows up).
//
// Nothing on the website leads to GitHub except the link to the repository itself
// and the files in it that are listed in "repoFiles": a link in a Markdown file to
// another file of the project must have a page, a copy or an entry there, otherwise
// the script stops with an error.
//
// Run it from the project folder:
//
//   node tools/readme-page.mjs
//
// Run it again after every change of one of these files, and commit the pages.
// It uses markdown-it from frontend/vendor/, so nothing has to be installed.
// (The name is from the time when README.md was the only one.)

import { createRequire } from "node:module";
import { copyFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { posix } from "node:path";

const require = createRequire(import.meta.url);
const markdownit = require("../frontend/vendor/markdown-it.min.js");

const site = "https://r11s.github.io/vimframe/";
const langs = ["en", "de"];
// The name of each language, in that language (the link to switch to it).
const langName = { en: "English", de: "Deutsch" };
const licenseText = { en: "MIT license", de: "MIT-Lizenz (englisch)" };

// The pages in the menu, in this order, with their name in each language.
const menuItems = [
  ["index", { en: "Home", de: "Home" }], ["windows", { en: "Windows", de: "Windows" }],
  ["linux", { en: "Linux", de: "Linux" }], ["macos", { en: "macOS", de: "macOS" }],
  ["readme", { en: "README", de: "README" }], ["manual", { en: "Manual", de: "Handbuch" }],
  ["essay", { en: "Essay", de: "Essay" }],
];
// The pages written by hand.
const handwritten = ["index", "windows", "linux", "macos"];

// What is made. "drop" is a part of the text that the page does not need: the
// title and the centered picture are already on the home page (README), the
// contents list is made again from the headings (manuals).
const jobs = [
  {
    id: "readme", lang: "en", source: "README.md", title: "VimFrame README",
    heading: "README",
    description: "How to use VimFrame: menus, reading view, color schemes, settings and known limitations.",
    lead: "Everything about using VimFrame.",
    drop: [/^# .*\n+/, /^\[(Deutsch|English)\]\([^)]*\)\n+/],
  },
  {
    id: "manual", lang: "en", source: "manual/vimframe/en.md", title: "VimFrame manual",
    heading: "Manual",
    description: "The VimFrame manual: windows, files and folders, reading view, web server, printing code, settings.",
    lead: "How you work with VimFrame, step by step.",
    drop: [/^# .*\n+/, /^## Contents\n+(- .*\n)+\n/m],
  },
  {
    id: "manual", lang: "de", source: "manual/vimframe/de.md", title: "VimFrame Handbuch",
    heading: "Handbuch",
    description: "Das Handbuch von VimFrame: Fenster, Dateien und Ordner, Leseansicht, Webserver, Code drucken, Einstellungen.",
    lead: "Die Arbeit mit VimFrame, Schritt für Schritt.",
    drop: [/^# .*\n+/, /^## Inhalt\n+(- .*\n)+\n/m],
  },
  {
    id: "essay", lang: "en", source: "essay/who-programs-here.md", title: "Who programs here?",
    heading: "Who programs here?",
    description: "An essay on AI, humans and the writing of programs: authorship, intention, understanding, responsibility.",
    lead: `The short version, who does what, is on the page
    <a href="ai.html">AI and the developer</a>.`,
    drop: [/^# .*\n+/],
  },
  {
    id: "essay", lang: "de", source: "essay/wer-programmiert-hier.md", title: "Wer programmiert hier?",
    heading: "Wer programmiert hier?",
    description: "Eine Abhandlung über KI, Mensch und das Schreiben von Programmen: Urheberschaft, Absicht, Verstehen, Verantwortung.",
    lead: `Die kurze Fassung, wer was tut, steht auf der Seite
    <a href="ai.html">KI und Entwickler</a>.`,
    drop: [/^# .*\n+/],
  },
  {
    id: "readme", lang: "de", source: "de/README.md", title: "VimFrame README",
    heading: "README",
    description: "So benutzt du VimFrame: Menüs, Leseansicht, Farbschemas, Einstellungen und bekannte Einschränkungen.",
    lead: "Alles zur Benutzung von VimFrame.",
    drop: [/^# .*\n+/, /^\[(Deutsch|English)\]\([^)]*\)\n+/],
  },
  {
    id: "ai", lang: "en", source: "AI.md", title: "AI and the developer",
    heading: "AI and the developer",
    description: "Who does what in VimFrame, the human or the AI, and who is responsible.",
    drop: [/^# .*\n+/],
  },
  {
    id: "ai", lang: "de", source: "de/AI.md", title: "KI und Entwickler",
    heading: "KI und Entwickler",
    description: "Wer in VimFrame was tut, der Mensch oder die KI, und wer die Verantwortung trägt.",
    drop: [/^# .*\n+/],
  },
  {
    id: "build", lang: "en", source: "BUILD.md", title: "Building VimFrame",
    heading: "Building VimFrame",
    description: "How to build VimFrame from the source, step by step for each system.",
    drop: [/^# .*\n+/],
  },
  {
    id: "build", lang: "de", source: "de/BUILD.md", title: "VimFrame bauen",
    heading: "VimFrame bauen",
    description: "Wie du VimFrame aus dem Quellcode baust, Schritt für Schritt für jedes System.",
    drop: [/^# .*\n+/],
  },
  {
    id: "roadmap", lang: "en", source: "ROADMAP.md", title: "VimFrame roadmap",
    heading: "Roadmap",
    description: "What is planned for VimFrame, in the order we intend to do it.",
    drop: [/^# .*\n+/],
  },
  {
    id: "roadmap", lang: "de", source: "de/ROADMAP.md", title: "VimFrame Roadmap",
    heading: "Roadmap",
    description: "Was für VimFrame geplant ist, in der Reihenfolge, in der wir es angehen wollen.",
    drop: [/^# .*\n+/],
  },
];

// A page exists if it is made here or written by hand.
const exists = (lang, id) =>
  jobs.some(job => job.lang === lang && job.id === id) || existsSync(`docs/${lang}/${id}.html`);

// Files of the project that a page of the website may link to: Markdown files that
// have a page here (language, page), and files that are copied into docs/.
const pageFiles = {
  "README.md": ["en", "readme"], "de/README.md": ["de", "readme"],
  "AI.md": ["en", "ai"], "de/AI.md": ["de", "ai"],
  "BUILD.md": ["en", "build"], "de/BUILD.md": ["de", "build"],
  "ROADMAP.md": ["en", "roadmap"], "de/ROADMAP.md": ["de", "roadmap"],
  "essay/who-programs-here.md": ["en", "essay"], "essay/wer-programmiert-hier.md": ["de", "essay"],
  "manual/vimframe/en.md": ["en", "manual"], "manual/vimframe/de.md": ["de", "manual"],
};
const copies = { "LICENSE": "LICENSE.txt" };
// Files that stay on GitHub, with the address (the license texts of the libraries).
const repoFiles = {
  "THIRD-PARTY-LICENSES.md": "https://github.com/r11s/vimframe/blob/main/THIRD-PARTY-LICENSES.md",
};
// The addresses from before the two languages: page -> where it is now.
const moved = {
  windows: "en/windows", linux: "en/linux", macos: "en/macos", readme: "en/readme",
  manual: "en/manual", ai: "en/ai", build: "en/build", roadmap: "en/roadmap",
  handbuch: "de/manual", essay: "de/essay",
};

for (const lang of langs) mkdirSync(`docs/${lang}`, { recursive: true });
for (const [from, to] of Object.entries(copies)) copyFileSync(from, `docs/${to}`);

// The menu of a page, with the link to the same page in the other language.
function nav(lang, id) {
  const items = menuItems.filter(([page]) => exists(lang, page)).map(([page, names]) =>
    `    <a href="${page}.html"${page === id ? ' aria-current="page"' : ""}>${names[lang]}</a>`);
  // The icon stands first and leads to the start page.
  items.unshift(`    <a class="logo" href="index.html" aria-label="VimFrame"><img src="../favicon.png" alt="" width="28" height="28"></a>`);
  const other = langs.find(l => l !== lang);
  if (exists(other, id)) {
    items.push(`    <a class="lang" href="../${other}/${id}.html" lang="${other}" hreflang="${other}">${langName[other]}</a>`);
  }
  return `<nav>\n${items.join("\n")}\n  </nav>`;
}

// Lines for search engines and link previews. "alternates" are the pages in the
// other languages, [language, address], "fallback" is the address for x-default.
const seoStart = "<!-- seo -->";
const seoEnd = "<!-- /seo -->";
function seo({ title, description, url, alternates, fallback, locale }) {
  return [
    seoStart,
    `<link rel="canonical" href="${url}">`,
    ...alternates.map(([lang, href]) => `<link rel="alternate" hreflang="${lang}" href="${href}">`),
    `<link rel="alternate" hreflang="x-default" href="${fallback}">`,
    `<meta property="og:type" content="website">`,
    `<meta property="og:site_name" content="VimFrame">`,
    `<meta property="og:title" content="${title}">`,
    `<meta property="og:description" content="${description}">`,
    `<meta property="og:url" content="${url}">`,
    `<meta property="og:image" content="${site}vimframe.jpg">`,
    ...(locale ? [`<meta property="og:locale" content="${locale}">`] : []),
    `<meta name="twitter:card" content="summary">`,
    seoEnd,
  ].join("\n");
}
const ogLocale = { en: "en_US", de: "de_CH" };
// The lines of a page in a language. The start page "index" of each language
// belongs to the language switch at the top, which is the default.
const seoFor = (lang, id, title, description) => seo({
  title, description, url: `${site}${lang}/${id}.html`,
  alternates: langs.filter(l => exists(l, id)).map(l => [l, `${site}${l}/${id}.html`]),
  fallback: id === "index" ? site : `${site}en/${id}.html`,
  locale: ogLocale[lang],
});
// Puts the lines behind the description of a page, instead of the ones that are there.
function withSeo(page, block) {
  page = page.replace(/<!-- seo -->[\s\S]*?<!-- \/seo -->\n/, "");
  const found = page.match(/<meta name="description"[^>]*>\n/);
  if (!found) throw new Error("no description to put the lines for search engines behind");
  return page.replace(found[0], () => found[0] + block + "\n");
}

const footer = lang =>
  `<footer>\n    <a href="../LICENSE.txt">${licenseText[lang]}</a>, Copyright (c) 2026 Rainer Strauss\n  </footer>`;

// A link in a Markdown file: to a page or copy of the website, relative to this page.
function link(href, job) {
  if (href.startsWith(site)) {
    const rest = href.slice(site.length);
    const m = rest.match(/^(en|de)\/(.*)$/);
    if (!m) return `../${rest}`;
    return m[1] === job.lang ? m[2] : `../${m[1]}/${m[2]}`;
  }
  if (/^([a-z][a-z0-9+.-]*:|#|\/\/)/i.test(href)) return href;
  // A link in a Markdown file is relative to that file (as GitHub reads it); the
  // result is the path from the project folder, as used in the lists below.
  const [target, fragment] = href.split("#");
  const file = posix.normalize(posix.join(posix.dirname(job.source), target));
  const add = target => (fragment ? `${target}#${fragment}` : target);
  if (copies[file]) return add(`../${copies[file]}`);
  if (repoFiles[file]) return add(repoFiles[file]);
  const page = pageFiles[file];
  if (!page || !exists(page[0], page[1])) {
    throw new Error(`${job.lang}/${job.id}.html: the link to ${href} has no page or copy in docs/`);
  }
  return add(page[0] === job.lang ? `${page[1]}.html` : `../${page[0]}/${page[1]}.html`);
}

function build(job) {
  let text = readFileSync(job.source, "utf8").replace(/\r\n/g, "\n");
  for (const part of job.drop) text = text.replace(part, "");
  const out = `${job.lang}/${job.id}.html`;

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
        if (child.type === "link_open") child.attrSet("href", link(child.attrGet("href"), job));
      }
    }
  });

  const body = md.render(text);
  const ids = new Set(headings.map(h => h.id));
  // markdown-it writes non-ASCII characters in a link as %XX, the browser reads them back.
  for (const [, raw] of body.matchAll(/href="#([^"]+)"/g)) {
    const id = decodeURIComponent(raw);
    if (!ids.has(id) && !body.includes(`id="${id}"`)) console.warn(`${out}: no heading for #${id}`);
  }

  const contents = headings.map(h => `<a href="#${h.id}">${md.utils.escapeHtml(h.label)}</a>`).join("\n    ");

  const page = `<!doctype html>
<html lang="${job.lang}" data-theme="light">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${job.title}</title>
<meta name="description" content="${job.description}">
${seoFor(job.lang, job.id, job.title, job.description)}
<link rel="icon" type="image/png" href="../favicon.png">
<link rel="stylesheet" href="../style.css">
<script src="../theme.js"></script>
</head>
<body>
<button id="theme" type="button" hidden></button>
<main>
  ${nav(job.lang, job.id)}

  <h1 class="page">${job.heading}</h1>
${job.lead ? `  <p class="lead">${job.lead}</p>\n` : ""}
  <p class="contents">
    ${contents}
  </p>

  <div class="readme">
${body}
  </div>

  ${footer(job.lang)}
</main>
</body>
</html>
`;
  writeFileSync(`docs/${out}`, page);
  console.log(`docs/${out}: ${headings.length} sections`);
}

for (const job of jobs) build(job);

// The pages written by hand: only the menu and the footer are made here.
for (const lang of langs) {
  for (const id of handwritten) {
    const file = `docs/${lang}/${id}.html`;
    if (!existsSync(file)) continue;
    let page = readFileSync(file, "utf8");
    if (!/<nav>[\s\S]*?<\/nav>/.test(page) || !/<footer>[\s\S]*?<\/footer>/.test(page)) {
      throw new Error(`${file}: no <nav> or no <footer> to fill in`);
    }
    const title = page.match(/<title>([^<]*)<\/title>/)[1];
    const description = page.match(/<meta name="description" content="([^"]*)"/)[1];
    page = withSeo(page, seoFor(lang, id, title, description));
    page = page.replace(/<nav>[\s\S]*?<\/nav>/, () => nav(lang, id));
    page = page.replace(/<footer>[\s\S]*?<\/footer>/, () => footer(lang));
    writeFileSync(file, page);
    console.log(`docs/${lang}/${id}.html: menu and footer`);
  }
}

// The start page docs/index.html sends the visitor to the language of the browser.
// It is the address for x-default, and has both languages as alternatives.
{
  const file = "docs/index.html";
  let page = readFileSync(file, "utf8");
  const description = page.match(/<meta name="description" content="([^"]*)"/)[1];
  page = withSeo(page, seo({
    title: page.match(/<title>([^<]*)<\/title>/)[1], description, url: site,
    alternates: langs.map(l => [l, `${site}${l}/index.html`]), fallback: site,
  }));
  writeFileSync(file, page);
  console.log(`${file}: lines for search engines`);
}

// The sitemap lists every page in both languages, each with its other language.
{
  const urls = [];
  const pages = [...new Set([...jobs.map(job => job.id), ...handwritten])];
  for (const id of pages) {
    for (const lang of langs.filter(l => exists(l, id))) {
      const links = langs.filter(l => exists(l, id)).map(l =>
        `    <xhtml:link rel="alternate" hreflang="${l}" href="${site}${l}/${id}.html"/>`);
      urls.push(`  <url>\n    <loc>${site}${lang}/${id}.html</loc>\n${links.join("\n")}\n  </url>`);
    }
  }
  writeFileSync("docs/sitemap.xml", `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
${urls.join("\n")}
</urlset>
`);
  console.log(`docs/sitemap.xml: ${urls.length} addresses`);
}

// The pages at the old addresses send the visitor to the new place.
for (const [old, target] of Object.entries(moved)) {
  const [lang, id] = target.split("/");
  if (!exists(lang, id)) throw new Error(`docs/${old}.html: ${target}.html does not exist`);
  writeFileSync(`docs/${old}.html`, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>VimFrame</title>
<meta name="robots" content="noindex">
<link rel="canonical" href="${site}${target}.html">
<meta http-equiv="refresh" content="0; url=${target}.html">
<script>location.replace("${target}.html" + location.hash);</script>
</head>
<body>
<p>This page has moved to <a href="${target}.html">${target}.html</a>.</p>
</body>
</html>
`);
}

// The two languages must say the same: warn about a page in one language only and
// about a different number of sections (the h2 headings).
{
  const sections = (lang, id) => {
    const file = `docs/${lang}/${id}.html`;
    return existsSync(file) ? (readFileSync(file, "utf8").match(/<h2[ >]/g) || []).length : null;
  };
  const ids = new Set([...jobs.map(job => job.id), ...handwritten]);
  let warnings = 0;
  for (const id of ids) {
    const [a, b] = langs.map(lang => sections(lang, id));
    if (a === null || b === null) {
      console.warn(`warning: ${id}.html exists in ${a === null ? langs[1] : langs[0]} only`);
      warnings++;
    } else if (a !== b) {
      console.warn(`warning: ${id}.html has ${a} sections in ${langs[0]} and ${b} in ${langs[1]}`);
      warnings++;
    }
  }
  if (!warnings) console.log("both languages have the same pages and sections");
}
