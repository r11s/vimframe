// page.js: for all pages. Open pages follow new settings, and from the settings
// you get back to the same place in the help.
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
