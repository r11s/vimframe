// terminalfont.js: font, size and line spacing of the terminal. The choice is in
// the settings (settings.js) and is read at the start (app.js), before the
// terminal measures its first character, so a change applies after a restart.
//
// Everything that comes from the settings file goes through resolveFont: values
// that do not fit (a file edited by hand) fall back to the default, and a font
// name only gets into a style sheet if it has harmless characters.

export const defaultSize = 15;
export const minSize = 8, maxSize = 40;
export const minLeading = 1, maxLeading = 2;

// The fonts of the list. "" is the default (Cascadia Mono); "monospace" stands
// for the font of the system and is labeled in settings.js.
export const fontNames = ["Cascadia Code", "Consolas", "JetBrains Mono", "Fira Code", "Source Code Pro",
  "DejaVu Sans Mono", "Menlo", "Courier New"];
export const fontSizes = [10, 11, 12, 13, 14, 15, 16, 18, 20, 22, 24];
export const leadings = [1, 1.1, 1.2, 1.3, 1.4, 1.5];

const base = '"Cascadia Mono", Consolas, monospace';
// Letters, digits, space and a few signs: no quotes, no backslash, nothing that
// could end the font name in a style sheet.
const namePattern = /^[\p{L}\p{N} ._+-]{1,60}$/u;

// validFont tells if a font name may be used.
export const validFont = name => name === "monospace" || namePattern.test(name);

// fontStack is the value for font-family: the chosen font, then the default
// ones, so that a font that is not installed does not give a proportional one.
export function fontStack(name) {
  if (!name || typeof name !== "string" || !validFont(name)) return base;
  if (name === "monospace") return "monospace";
  return '"' + name + '", ' + base;
}

const number = value => (value ? Number(value) : NaN);
const within = (value, low, high, fallback) =>
  Number.isFinite(value) ? Math.min(high, Math.max(low, value)) : fallback;

// resolveFont gives { family, size, lineHeight } for a choice of the settings.
export function resolveFont(choice) {
  const c = choice || {};
  return {
    family: fontStack(c.fontFamily),
    size: Math.round(within(number(c.fontSize), minSize, maxSize, defaultSize)),
    lineHeight: within(number(c.lineHeight), minLeading, maxLeading, 1),
  };
}
