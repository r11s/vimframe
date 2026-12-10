// architecture.mjs: makes the picture "The three parts" (README, ARCHITECTURE.md
// and the website). One SVG file for each language and look, because the website
// has a light/dark switch of its own that an image cannot follow:
//
//   docs/en/architecture_light.svg   docs/en/architecture_dark.svg
//   docs/de/architecture_light.svg   docs/de/architecture_dark.svg
//
// README.md and ARCHITECTURE.md use <picture> to let the reader's system choose.
// To change the picture, change the texts or the layout here and run, from the
// project folder:
//
//   node tools/architecture.mjs

import { writeFileSync } from "node:fs";

const texts = {
  en: {
    title: "The three parts of VimFrame",
    desc: "The user interface and the Go program call each other. The Go program talks to Vim or Neovim over two connections: the terminal and a JSON channel.",
    ui: "User interface",
    uiLine: "frontend/: HTML and JavaScript",
    uiNote: "menu, file tree, tabs, status bar, reading view, xterm.js",
    calls: "calls (through Wails)",
    events: "events “vim:...”",
    go: "Go program",
    goLine: "the .go files; main.go connects everything",
    one: "connection 1: terminal",
    oneNote: "keys in, screen out",
    two: "connection 2: channel (JSON)",
    twoNote: "commands in, messages out",
    editor: "Vim or Neovim",
    editorLine: "the installed console version, additionally loaded: vim/vimframe.vim",
  },
  de: {
    title: "Die drei Teile von VimFrame",
    desc: "Die Oberfläche und das Go-Programm rufen sich gegenseitig auf. Das Go-Programm spricht mit Vim oder Neovim über zwei Verbindungen: das Terminal und einen JSON-Kanal.",
    ui: "Oberfläche",
    uiLine: "frontend/: HTML und JavaScript",
    uiNote: "Menü, Dateibaum, Tabs, Statusleiste, Leseansicht, xterm.js",
    calls: "Aufrufe (über Wails)",
    events: "Ereignisse „vim:...“",
    go: "Go-Programm",
    goLine: "die .go-Dateien; main.go verbindet alles",
    one: "Verbindung 1: Terminal",
    oneNote: "Tasten rein, Bildschirm raus",
    two: "Verbindung 2: Kanal (JSON)",
    twoNote: "Befehle rein, Meldungen raus",
    editor: "Vim oder Neovim",
    editorLine: "die installierte Konsolenversion, zusätzlich geladen: vim/vimframe.vim",
  },
};

const colors = {
  light: {
    bg: "#ffffff", bgLine: "#d0d7de", text: "#1f2328", note: "#57606a", line: "#57606a",
    ui: ["#ddf4ff", "#54aeff"], go: ["#dafbe1", "#4ac26b"], editor: ["#fff8c5", "#d4a72c"],
  },
  dark: {
    bg: "#0d1117", bgLine: "#30363d", text: "#e6edf3", note: "#9da7b3", line: "#9da7b3",
    ui: ["#0c2d4d", "#388bfd"], go: ["#0f2d1b", "#2ea043"], editor: ["#3b2e0a", "#bb8009"],
  },
};

const escape = s => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
const font = 'system-ui, "Segoe UI", Helvetica, Arial, sans-serif';

function svg(t, c) {
  const box = (cls, [fill, stroke], y, h) =>
    `<rect x="40" y="${y}" width="700" height="${h}" rx="8" fill="${fill}" stroke="${stroke}" stroke-width="2"/>`;
  const name = (x, y, s) =>
    `<text x="${x}" y="${y}" text-anchor="middle" font-family='${font}' font-size="17" font-weight="700" fill="${c.text}">${escape(s)}</text>`;
  const line = (x, y, s, anchor = "middle") =>
    `<text x="${x}" y="${y}" text-anchor="${anchor}" font-family='${font}' font-size="14" fill="${c.text}">${escape(s)}</text>`;
  const note = (x, y, s, anchor = "middle") =>
    `<text x="${x}" y="${y}" text-anchor="${anchor}" font-family='${font}' font-size="13" fill="${c.note}">${escape(s)}</text>`;
  const arrow = (x, from, to, both) =>
    `<path d="M${x} ${from} V${to}" stroke="${c.line}" stroke-width="2" fill="none"` +
    (both ? ' marker-start="url(#start)"' : "") + ' marker-end="url(#end)"/>';
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 780 510" width="780" height="510" role="img" aria-labelledby="t d">
  <title id="t">${escape(t.title)}</title>
  <desc id="d">${escape(t.desc)}</desc>
  <defs>
    <marker id="end" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto">
      <path d="M0 0 L10 5 L0 10 z" fill="${c.line}"/>
    </marker>
    <marker id="start" viewBox="0 0 10 10" refX="1" refY="5" markerWidth="8" markerHeight="8" orient="auto">
      <path d="M10 0 L0 5 L10 10 z" fill="${c.line}"/>
    </marker>
  </defs>
  <rect x="0.5" y="0.5" width="779" height="509" rx="10" fill="${c.bg}" stroke="${c.bgLine}"/>

  ${box("ui", c.ui, 28, 96)}
  ${name(390, 58, t.ui)}
  ${line(390, 82, t.uiLine)}
  ${note(390, 104, t.uiNote)}

  ${arrow(250, 124, 204)}
  ${note(264, 168, t.calls, "start")}
  ${arrow(520, 204, 124)}
  ${note(534, 168, t.events, "start")}

  ${box("go", c.go, 206, 84)}
  ${name(390, 238, t.go)}
  ${line(390, 262, t.goLine)}

  ${arrow(250, 292, 388, true)}
  ${line(264, 326, t.one, "start")}
  ${note(264, 346, t.oneNote, "start")}
  ${arrow(520, 292, 388, true)}
  ${line(534, 326, t.two, "start")}
  ${note(534, 346, t.twoNote, "start")}

  ${box("editor", c.editor, 390, 84)}
  ${name(390, 422, t.editor)}
  ${line(390, 446, t.editorLine)}
</svg>
`;
}

for (const lang of Object.keys(texts)) {
  for (const look of Object.keys(colors)) {
    const file = `docs/${lang}/architecture_${look}.svg`;
    writeFileSync(file, svg(texts[lang], colors[look]));
    console.log(file);
  }
}
