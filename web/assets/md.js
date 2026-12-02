// md.js: shows the Markdown text of the page. The text is in the data block
// "source". HTML in the text is allowed, but only a short list of safe tags and
// attributes (DOMPurify): no script, no event attributes, no style, no
// javascript: links. The page also has a strict Content-Security-Policy.
(function () {
  "use strict";
  var text = JSON.parse(document.getElementById("source").textContent);
  var md = window.markdownit({ html: true, linkify: true });
  var out = document.getElementById("out");

  var tags = ["a", "abbr", "b", "blockquote", "br", "caption", "center", "code", "dd",
    "del", "details", "div", "dl", "dt", "em", "figcaption", "figure", "h1", "h2", "h3",
    "h4", "h5", "h6", "hr", "i", "img", "ins", "kbd", "li", "mark", "ol", "p", "picture",
    "pre", "q", "s", "samp", "small", "source", "span", "strong", "sub", "summary", "sup",
    "table", "tbody", "td", "tfoot", "th", "thead", "tr", "u", "ul", "var"];
  var attributes = ["align", "alt", "colspan", "height", "href", "media", "open",
    "rowspan", "src", "srcset", "title", "valign", "width"];
  // Links in the text get rel, so a page that is opened does not know ours.
  DOMPurify.addHook("afterSanitizeAttributes", function (node) {
    if (node.tagName === "A") node.setAttribute("rel", "noopener noreferrer");
  });
  out.innerHTML = DOMPurify.sanitize(md.render(text), {
    ALLOWED_TAGS: tags,
    ALLOWED_ATTR: attributes,
    ALLOW_DATA_ATTR: false,
    ALLOW_ARIA_ATTR: false,
  });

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
