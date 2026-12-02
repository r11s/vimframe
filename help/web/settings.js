// settings.js: the preview on the settings page shows a choice at once; it is
// saved only with the button.
(() => {
  const field = id => document.getElementById(id);
  const preview = field("preview");

  function colors() {
    preview.dataset.theme = field("background").value;
  }

  function sizes() {
    const size = field("fontSize");
    if (size.validity.valid) preview.style.fontSize = size.value + "px";
    preview.style.lineHeight = field("lineHeight").value;
  }

  field("background").addEventListener("input", colors);
  for (const id of ["fontSize", "lineHeight"]) field(id).addEventListener("input", sizes);

  // When going back, the browser may put earlier input into the fields again.
  addEventListener("pageshow", () => {
    colors();
    sizes();
  });
})();
