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
    const auto = field("sizeMode").value === "auto";
    // The field is only for the fixed size. With the automatic size the
    // preview has the usual one, the size depends on the window of the help.
    size.disabled = auto;
    if (auto) preview.style.fontSize = "";
    else if (size.validity.valid) preview.style.fontSize = size.value + "px";
    preview.style.lineHeight = field("lineHeight").value;
  }

  field("background").addEventListener("input", colors);
  for (const id of ["sizeMode", "fontSize", "lineHeight"]) field(id).addEventListener("input", sizes);

  // When going back, the browser may put earlier input into the fields again.
  addEventListener("pageshow", () => {
    colors();
    sizes();
  });
})();
