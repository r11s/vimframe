// page.js: for all pages. Open pages follow new settings, and from the settings
// you get back to the same place in the help. With the automatic font size
// (data-size="auto" on html) it finds the size too.
(() => {
  const version = document.documentElement.dataset.config;
  const key = "vimframe.help.config";

  const link = document.getElementById("settings");
  link?.addEventListener("pointerdown", remember);
  link?.addEventListener("keydown", remember);
  function remember() {
    // The page itself, not the search, with its jump target.
    if (location.pathname !== "/go") {
      link.href = "/settings?from=" + encodeURIComponent(location.pathname + location.hash);
    }
  }

  // The automatic font size: as large as the 81 characters of a line of the
  // help fit into the width of the window, but not smaller than 10 and not
  // larger than 20 pixels (as minSize and autoMaxSize in config.go). It is
  // measured, so it fits with every font and every browser, and with zoom.
  const root = document.documentElement;
  const text = document.querySelector(".help-text");
  const main = document.querySelector("main");
  function fitSize() {
    if (root.dataset.size !== "auto" || !text || !main) return;
    const probe = document.createElement("span");
    probe.textContent = "0123456789".repeat(9).slice(0, 81);
    probe.style.cssText = "position:absolute;visibility:hidden;white-space:pre;font-size:100px;" +
      "font-family:" + getComputedStyle(text).fontFamily;
    document.body.append(probe);
    const perPixel = probe.getBoundingClientRect().width / 100;
    probe.remove();
    const style = getComputedStyle(main);
    const width = main.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
    if (!(perPixel > 0) || !(width > 0)) return;
    const size = Math.min(20, Math.max(10, Math.floor(width / perPixel * 10) / 10));
    root.style.setProperty("--size", size + "px");
  }
  fitSize();
  addEventListener("resize", fitSize);
  document.fonts?.ready.then(fitSize);

  // A freshly loaded page knows the valid version and reports it to the others.
  // A page that shows an older one loads again. If storing in the browser is
  // blocked, new settings apply only at the next load.
  function outdated() {
    try {
      const latest = localStorage.getItem(key);
      return latest !== null && latest !== version;
    } catch {
      return false;
    }
  }
  try {
    localStorage.setItem(key, version);
  } catch {
    // see outdated
  }
  // pageshow: after going back. storage: another page has loaded.
  addEventListener("pageshow", event => {
    if (event.persisted && outdated()) location.reload();
  });
  addEventListener("storage", event => {
    // The settings page itself stays, otherwise unsaved input would be lost.
    if (event.key === key && location.pathname !== "/settings" && outdated()) location.reload();
  });
})();
