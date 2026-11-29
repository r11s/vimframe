// Texte der Oberfläche in allen Sprachen. Eine neue Sprache kommt hierher und
// in language.go (Go-Teil). {0}, {1} werden beim Anzeigen ersetzt.
export const languages = { de: "Deutsch", en: "English" };

export const texts = {
  de: {
    menu: "Menü",
    menuFile: "Datei", menuFileKey: "D",
    menuView: "Ansicht", menuViewKey: "A",
    menuHelp: "Hilfe", menuHelpKey: "H",
    newFile: "Neue Datei",
    openFile: "Datei öffnen …",
    openFolder: "Ordner öffnen …",
    save: "Speichern",
    saveAs: "Speichern unter …",
    closeFile: "Datei schliessen",
    quit: "Beenden",
    explorer: "Explorer",
    statusBar: "Statusleiste",
    markdownPreview: "Markdown-Vorschau",
    previewPosition: "Position der Vorschau",
    previewRight: "Rechts",
    previewBelow: "Unter dem Editor",
    previewOwnWindow: "Eigenes Fenster",
    refresh: "Aktualisieren",
    lightSchemes: "Helle Farbschemas",
    darkSchemes: "Dunkle Farbschemas",
    vimrcColors: "Farben wie in der vimrc",
    language: "Sprache",
    about: "Über vimframe",
    aboutText: "Vim in einem eigenen Fenster, mit Dateibaum.",
    version: "Version {0}",
    license: "MIT-Lizenz",
    ok: "OK",
    openFolderHint: "Datei → Ordner öffnen …",
    hideExplorer: "Explorer schliessen",
    showExplorer: "Explorer öffnen",
    openFiles: "Offene Dateien",
    untitled: "[Kein Name]",
    closeTab: "{0} schliessen",
    minimise: "Minimieren",
    maximise: "Maximieren",
    restore: "Verkleinern",
    close: "Schliessen",
    position: "Zeile {0}, Spalte {1}",
    withBom: "{0} mit BOM",
    noFiletype: "Kein Dateityp",
    encoding: "Zeichencodierung",
    lineEnding: "Zeilenende",
    filetype: "Dateityp",
    error: "Fehler: {0}",
    previewTitle: "Markdown-Vorschau - vimframe",
    previewFiles: "Markdown-Dateien",
    noMarkdown: "Keine Markdown-Datei.",
    tooBig: "Die Datei ist für die Vorschau zu gross.",
    image: "Bild: {0}",
  },
  en: {
    menu: "Menu",
    menuFile: "File", menuFileKey: "F",
    menuView: "View", menuViewKey: "V",
    menuHelp: "Help", menuHelpKey: "H",
    newFile: "New File",
    openFile: "Open File …",
    openFolder: "Open Folder …",
    save: "Save",
    saveAs: "Save As …",
    closeFile: "Close File",
    quit: "Exit",
    explorer: "Explorer",
    statusBar: "Status Bar",
    markdownPreview: "Markdown Preview",
    previewPosition: "Preview Position",
    previewRight: "Right",
    previewBelow: "Below Editor",
    previewOwnWindow: "Own Window",
    refresh: "Refresh",
    lightSchemes: "Light Color Schemes",
    darkSchemes: "Dark Color Schemes",
    vimrcColors: "Colors as in vimrc",
    language: "Language",
    about: "About vimframe",
    aboutText: "Vim in its own window, with a file tree.",
    version: "Version {0}",
    license: "MIT license",
    ok: "OK",
    openFolderHint: "File → Open Folder …",
    hideExplorer: "Hide Explorer",
    showExplorer: "Show Explorer",
    openFiles: "Open files",
    untitled: "[No Name]",
    closeTab: "Close {0}",
    minimise: "Minimize",
    maximise: "Maximize",
    restore: "Restore",
    close: "Close",
    position: "Line {0}, Column {1}",
    withBom: "{0} with BOM",
    noFiletype: "No file type",
    encoding: "Encoding",
    lineEnding: "Line ending",
    filetype: "File type",
    error: "Error: {0}",
    previewTitle: "Markdown Preview - vimframe",
    previewFiles: "Markdown files",
    noMarkdown: "No Markdown file.",
    tooBig: "The file is too big for the preview.",
    image: "Image: {0}",
  },
};

let current = "en";
export const language = () => current;

// Gilt, solange im Menü nichts gewählt wurde.
export const systemLanguage = () =>
  (navigator.language || "").toLowerCase().startsWith("de") ? "de" : "en";

export const t = (key, ...values) =>
  (texts[current][key] ?? key).replace(/\{(\d)\}/g, (_, i) => values[i]);

// Setzt die Sprache und beschriftet, was fest in der Seite steht: data-i18n
// ist der Text, data-i18n-title Tooltip und Name, data-i18n-hint nur der
// Tooltip, data-i18n-label nur der Name (für Vorlesehilfen).
export function useLanguage(lang) {
  current = texts[lang] ? lang : "en";
  document.documentElement.lang = current;
  for (const el of document.querySelectorAll("[data-i18n]")) {
    el.textContent = t(el.dataset.i18n);
  }
  for (const el of document.querySelectorAll("[data-i18n-title]")) {
    el.title = t(el.dataset.i18nTitle);
    el.setAttribute("aria-label", el.title);
  }
  for (const el of document.querySelectorAll("[data-i18n-hint]")) {
    el.title = t(el.dataset.i18nHint);
  }
  for (const el of document.querySelectorAll("[data-i18n-label]")) {
    el.setAttribute("aria-label", t(el.dataset.i18nLabel));
  }
}
