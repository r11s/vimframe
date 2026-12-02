// md.js: shows the Markdown text of the page. The text is in the data block
// "source". HTML in the text is shown as text, not run.
(function () {
  "use strict";
  var text = JSON.parse(document.getElementById("source").textContent);
  var md = window.markdownit({ html: false, linkify: true });
  var out = document.getElementById("out");
  out.innerHTML = md.render(text);

  // Headings get an id like on GitHub, so that links such as #name work.
  function slug(s) {
    return s.trim().toLowerCase().replace(/[^\p{L}\p{N}_\- ]/gu, "").replace(/ /g, "-");
  }
  var used = {};
  var heads = out.querySelectorAll("h1, h2, h3, h4, h5, h6");
  for (var i = 0; i < heads.length; i++) {
    var base = slug(heads[i].textContent) || "section";
    var id = base;
    for (var n = 1; used[id]; n++) id = base + "-" + n;
    used[id] = true;
    heads[i].id = id;
  }
  if (heads.length && heads[0].textContent) document.title = heads[0].textContent;
  if (location.hash) {
    var target = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (target) target.scrollIntoView();
  }
})();
