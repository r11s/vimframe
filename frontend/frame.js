// frame.js: the colors of the frame around Vim (explorer, tabs, title bar, status
// bar, menus), made from the colors of Vim's color scheme. The idea and the
// calculation are those of the VS Code theme "VimSem": the surfaces are steps from
// the background of Vim towards the text color, the accent comes from the scheme,
// and the text is moved until it can be read.
//
// frameColors gives the values for the CSS variables of style.css. Without colors
// from Vim it gives nothing, and the fixed colors of style.css stay.

const rgb = c => [1, 3, 5].map(i => parseInt(c.slice(i, i + 2), 16));
const byte = v => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, "0");
// The color t (0 to 1) of the way from a to b.
const blend = (a, b, t) => {
  const to = rgb(b);
  return "#" + rgb(a).map((x, i) => byte(x + (to[i] - x) * t)).join("");
};
// Relative luminance, 0 (black) to 1 (white).
const lum = c => {
  const [r, g, b] = rgb(c).map(value => {
    const v = value / 255;
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
// Contrast ratio, 1 (the same) to 21.
const contrast = (a, b) => {
  const [high, low] = [lum(a), lum(b)].sort((x, y) => y - x);
  return (high + 0.05) / (low + 0.05);
};
const spread = c => Math.max(...rgb(c)) - Math.min(...rgb(c));
// Black or white, whichever can be seen better on bg.
const best = bg => (contrast("#ffffff", bg) >= contrast("#000000", bg) ? "#ffffff" : "#000000");
// Moves fg towards black or white until the contrast to bg is enough.
const ensure = (fg, bg, min = 4.5) => {
  if (contrast(fg, bg) >= min) return fg;
  const target = best(bg);
  for (let i = 1; i < 21; i++) {
    const color = blend(fg, target, i / 20);
    if (contrast(color, bg) >= min) return color;
  }
  return target;
};

const valid = c => typeof c === "string" && /^#[0-9a-f]{6}$/i.test(c);

// frame: { back, text, accent } from Vim, theme: "light" or "dark".
// Returns { "--name": "#rrggbb", ... } or null.
export function frameColors(frame, theme) {
  if (!frame || !valid(frame.back) || !valid(frame.text)) return null;
  const back = frame.back.toLowerCase();
  const text = frame.text.toLowerCase();
  const dark = theme === "dark";
  const far = dark ? "#ffffff" : "#000000";

  // A strongly colored background (like "blue"): the steps keep the color.
  const max = Math.max(...rgb(back));
  const chromatic = max > 0 && spread(back) / max > 0.5;
  const goal = chromatic ? far : text;
  // The first step from the background towards the goal whose brightness
  // differs enough from the background.
  const surface = (start, min) => {
    for (let t = start; ; t += 0.01) {
      const color = blend(back, goal, t);
      if (Math.abs(lum(color) - lum(back)) >= min || t >= 0.45) return color;
    }
  };

  const side = surface(0.05, 0.008);
  const tabbar = surface(0.09, 0.016);
  const chrome = surface(0.12, 0.022);
  const hover = surface(0.15, 0.03);
  const press = surface(0.21, 0.045);
  const border = surface(0.24, 0.06);
  const guide = surface(0.14, 0.03);
  const widget = surface(0.08, 0.014);

  const accent = valid(frame.accent) && contrast(frame.accent, back) >= 3 ? frame.accent.toLowerCase() : text;
  const accentText = ensure(accent, back, 3);

  // The selection in lists: the accent, softened until the text can be read.
  const strong = blend(back, accent, 0.45);
  const selected = [0.45, 0.4, 0.35, 0.3, 0.25, 0.2, 0.15]
    .map(t => blend(side, strong, t)).find(color => contrast(text, color) >= 4.5)
    || surface(0.28, 0.06);

  // Red for errors, readable on the background.
  const error = ensure(dark ? "#ff8888" : "#cc0000", back);

  return {
    "--fg": text,
    "--fg-soft": ensure(blend(text, side, 0.2), side),
    "--fg-dim": ensure(blend(text, side, 0.42), side),
    "--fg-faint": ensure(blend(text, side, 0.55), side, 3.5),
    "--fg-off": ensure(blend(text, back, 0.55), back, 3),
    "--active": back,
    "--side": side,
    "--tabbar": tabbar,
    "--chrome": chrome,
    "--bar": tabbar,
    "--line": border,
    "--line-soft": guide,
    "--accent": accentText,
    "--hover": hover,
    "--press": press,
    "--selected": selected,
    "--menu": widget,
    "--menu-line": border,
    "--menu-hover": hover,
    "--error": error,
    "--error-bg": blend(back, error, 0.15),
    "--hex-lo": ensure(dark ? "#ff7b7b" : "#c40000", back),
    "--hex-hi": ensure(dark ? "#ffb454" : "#b85c00", back),
  };
}
