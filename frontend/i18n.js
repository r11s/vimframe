// i18n.js: texts of the user interface in all languages. A new language comes
// here and into language.go (Go part). {0}, {1} are replaced when shown.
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
    openRecent: "Zuletzt geöffnet",
    closeFolder: "Ordner schliessen",
    clearRecent: "Liste leeren",
    save: "Speichern",
    saveAs: "Speichern unter …",
    closeFile: "Datei schliessen",
    quit: "Beenden",
    explorer: "Explorer",
    statusBar: "Statusleiste",
    lineNumbers: "Zeilennummern",
    relativeNumbers: "Relative Nummern",
    cursorLine: "Cursorzeile hervorheben",
    cursorShape: "Cursor",
    cursorByMode: "Je nach Modus",
    cursorBlock: "Immer Block",
    cursorBlink: "Blinken",
    colorDefault: "Standardfarbe",
    colorOrange: "Orange",
    colorRed: "Rot",
    colorGreen: "Grün",
    colorBlue: "Blau",
    colorYellow: "Gelb",
    colorViolet: "Violett",
    cursorVimrc: "Wie in der vimrc",
    viewVimrc: "Nummern und Cursor wie in der vimrc",
    contrast: "Kontrast anpassen",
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
    mode: "Modus",
    modeNormal: "Normal",
    modeInsert: "Einfügen",
    modeReplace: "Ersetzen",
    modeCommand: "Befehl",
    modeVisual: "Visuell",
    modeVisualLine: "Visuell Zeile",
    modeVisualBlock: "Visuell Block",
    modeSelect: "Auswahl",
    modeSelectLine: "Auswahl Zeile",
    modeSelectBlock: "Auswahl Block",
    modeTerminal: "Terminal",
    encoding: "Zeichencodierung",
    lineEnding: "Zeilenende",
    filetype: "Dateityp",
    error: "Fehler: {0}",
    tooBig: "Die Datei ist für die Leseansicht zu gross.",
    image: "Bild: {0}",
    readingView: "Leseansicht",
    backToVim: "Zurück zu Vim",
  },
  en: {
    menu: "Menu",
    menuFile: "File", menuFileKey: "F",
    menuView: "View", menuViewKey: "V",
    menuHelp: "Help", menuHelpKey: "H",
    newFile: "New File",
    openFile: "Open File …",
    openFolder: "Open Folder …",
    openRecent: "Open Recent",
    closeFolder: "Close Folder",
    clearRecent: "Clear List",
    save: "Save",
    saveAs: "Save As …",
    closeFile: "Close File",
    quit: "Exit",
    explorer: "Explorer",
    statusBar: "Status Bar",
    lineNumbers: "Line Numbers",
    relativeNumbers: "Relative Numbers",
    cursorLine: "Highlight Cursor Line",
    cursorShape: "Cursor",
    cursorByMode: "By Mode",
    cursorBlock: "Always Block",
    cursorBlink: "Blink",
    colorDefault: "Default Color",
    colorOrange: "Orange",
    colorRed: "Red",
    colorGreen: "Green",
    colorBlue: "Blue",
    colorYellow: "Yellow",
    colorViolet: "Violet",
    cursorVimrc: "As in vimrc",
    viewVimrc: "Numbers and Cursor as in vimrc",
    contrast: "Adjust Contrast",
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
    mode: "Mode",
    modeNormal: "Normal",
    modeInsert: "Insert",
    modeReplace: "Replace",
    modeCommand: "Command",
    modeVisual: "Visual",
    modeVisualLine: "Visual Line",
    modeVisualBlock: "Visual Block",
    modeSelect: "Select",
    modeSelectLine: "Select Line",
    modeSelectBlock: "Select Block",
    modeTerminal: "Terminal",
    encoding: "Encoding",
    lineEnding: "Line ending",
    filetype: "File type",
    error: "Error: {0}",
    tooBig: "The file is too big for the reading view.",
    image: "Image: {0}",
    readingView: "Reading view",
    backToVim: "Back to Vim",
  },
};

let current = "en";
export const language = () => current;

// Applies as long as nothing is chosen in the menu.
export const systemLanguage = () =>
  (navigator.language || "").toLowerCase().startsWith("de") ? "de" : "en";

export const t = (key, ...values) =>
  (texts[current][key] ?? key).replace(/\{(\d)\}/g, (_, i) => values[i]);

// Sets the language and labels what is fixed in the page: data-i18n is the
// text, data-i18n-title tooltip and name, data-i18n-hint only the tooltip,
// data-i18n-label only the name (for screen readers).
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
