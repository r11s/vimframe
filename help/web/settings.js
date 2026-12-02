// settings.js: the preview on the settings page shows a choice at once; it is
// saved only with the button.
(() => {
  const field = id => document.getElementById(id);
  const preview = field("preview");
  const warning = field("contrast");
  let loaded = 0;

  // Brightness of a color "#rrggbb" (WCAG), as luminance in config.go.
  function luminance(color) {
    const [r, g, b] = [1, 3, 5].map(i => {
      const c = parseInt(color.slice(i, i + 2), 16) / 255;
      return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  }

  // Colors of the preview, the rows for own colors and the warning if the
  // contrast is below 4.5 (WCAG).
  function colors() {
    const theme = field("background").value;
    const own = theme === "custom";
    const back = field("backColor").value;
    const text = field("textColor").value;
    preview.dataset.theme = theme;
    preview.dataset.tone = luminance(back) > 0.18 ? "light" : "dark";
    for (const [name, value] of [["--bg", back], ["--fg", text]]) {
      if (own) preview.style.setProperty(name, value);
      else preview.style.removeProperty(name);
    }
    for (const row of document.querySelectorAll(".row.own")) row.hidden = !own;
    const [low, high] = [luminance(back), luminance(text)].sort((a, b) => a - b);
    warning.hidden = !own || (high + 0.05) / (low + 0.05) >= 4.5;
  }

  function sizes() {
    const size = field("fontSize");
    if (size.validity.valid) preview.style.fontSize = size.value + "px";
    preview.style.lineHeight = field("lineHeight").value;
  }

  // The font comes from our own server, so every browser shows it. "loaded"
  // counts the requests, only the latest one counts.
  async function font() {
    const name = field("font").value;
    const turn = ++loaded;
    const rest = 'ui-monospace, Consolas, Menlo, "DejaVu Sans Mono", monospace';
    if (!name) {
      preview.style.fontFamily = 'ui-monospace, "Cascadia Mono", ' + rest;
      return;
    }
    const family = "help-preview-" + turn;
    const face = new FontFace(family, `url("/font?name=${encodeURIComponent(name)}&weight=regular")`);
    try {
      await face.load();
    } catch {
      if (turn === loaded) preview.style.fontFamily = rest;
      return;
    }
    if (turn !== loaded) return;
    document.fonts.add(face);
    preview.style.fontFamily = `"${family}", ${rest}`;
  }

  for (const id of ["background", "backColor", "textColor"]) field(id).addEventListener("input", colors);
  for (const id of ["fontSize", "lineHeight"]) field(id).addEventListener("input", sizes);
  field("font").addEventListener("change", font);

  // When going back, the browser may put earlier input into the fields again.
  addEventListener("pageshow", () => {
    colors();
    sizes();
    font();
  });
})();
