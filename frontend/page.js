// page.js: displays an HTML file, for the reading view. Editing happens only in
// Vim.
//
// A file from elsewhere must not run or load anything here. Several things see
// to that, each on its own:
//   - The frame has no "allow-scripts", so no script runs in it, and no form
//     can be sent.
//   - The page gets a Content-Security-Policy that permits only what is written
//     into the page itself: styles, and images and fonts as data.
//   - What would load or lead somewhere is taken out here. Style sheets, images
//     and fonts beside the file are read by Go (page.go) and put into the page.
//   - index.html forbids the frame to go to another address, and Go accepts no
//     call that comes as an ordinary address (guardRuntime).

// Only this may be in the page.
const policy = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:";
// At most this many files are read for one page.
const maxResources = 200;
// Removed together with their content.
const removed = "script, base, meta[http-equiv], iframe, frame, frameset, object, embed, applet, portal, "
  + 'link:not([rel~="stylesheet" i])';
// Attributes that lead somewhere or load something.
const leading = ["href", "xlink:href", "action", "formaction", "ping", "background",
  "srcset", "imagesrcset", "src", "poster", "data"];

// A file beside the page, not an address of its own.
const isLocal = ref => !!ref && !/^\s*([a-z][a-z0-9+.-]*:|\/\/|#)/i.test(ref);

// url(…) and @import in style sheets.
const imports = /@import\s+(?:url\(\s*)?(["']?)([^"')\s;]+)\1\s*\)?([^;]*);/gi;
const urls = /url\(\s*(?:"([^"]*)"|'([^']*)'|([^"')\s]*))\s*\)/gi;

// Replaces every match with the result of an async function.
async function replace(text, pattern, run) {
  const parts = [];
  let end = 0;
  for (const match of text.matchAll(pattern)) {
    parts.push(text.slice(end, match.index), await run(match));
    end = match.index + match[0].length;
  }
  parts.push(text.slice(end));
  return parts.join("");
}

// prepare turns the text of the file path ("": no name yet) into the page that
// is shown. resource(doc, base, ref) reads a file: { path, type, data }.
export async function prepare(text, path, resource) {
  let left = maxResources;
  const cache = new Map();
  function read(base, ref) {
    if (!path || !isLocal(ref)) return null;
    const key = base + "\n" + ref;
    if (!cache.has(key)) {
      if (left-- <= 0) return null;
      cache.set(key, resource(path, base, ref).catch(() => null));
    }
    return cache.get(key);
  }
  // An image or font as address with its content, "" if there is none.
  async function dataURL(base, ref) {
    if (/^\s*data:/i.test(ref || "")) return ref.trim();
    const file = await read(base, ref);
    return file ? `data:${file.type};base64,${file.data || ""}` : "";
  }
  const decode = data => new TextDecoder().decode(Uint8Array.from(atob(data || ""), c => c.charCodeAt(0)));

  // The text of a style sheet that is the file base, or part of it.
  async function styles(css, base, depth) {
    css = await replace(css, imports, async ([, , ref, media]) => {
      const file = depth < 5 ? await read(base, ref) : null;
      if (!file) return "";
      const inner = await styles(decode(file.data), file.path, depth + 1);
      return media.trim() ? `@media ${media.trim()} {\n${inner}\n}` : inner;
    });
    return replace(css, urls, async ([whole, a, b, c]) => {
      const ref = a ?? b ?? c ?? "";
      if (ref.startsWith("#")) return whole;
      return `url("${await dataURL(base, ref)}")`;
    });
  }

  const doc = new DOMParser().parseFromString(text, "text/html");
  doc.querySelectorAll(removed).forEach(el => el.remove());

  // Style sheets of their own become part of the page.
  const done = new Set();
  for (const link of doc.querySelectorAll("link")) {
    const file = await read(path, link.getAttribute("href"));
    if (!file) {
      link.remove();
      continue;
    }
    const style = doc.createElement("style");
    if (link.media) style.media = link.media;
    style.textContent = await styles(decode(file.data), file.path, 0);
    link.replaceWith(style);
    done.add(style);
  }
  for (const style of doc.querySelectorAll("style")) {
    if (!done.has(style)) style.textContent = await styles(style.textContent, path, 0);
  }
  for (const el of doc.querySelectorAll("*")) {
    const tag = el.localName;
    // What stays: images, and references inside the page ("#name").
    let image = "";
    if (tag === "img" || (tag === "input" && el.type === "image")) image = el.getAttribute("src");
    else if (tag === "video") image = el.getAttribute("poster");
    else if (tag === "image") image = el.getAttribute("href") || el.getAttribute("xlink:href");
    const inside = tag === "use" ? el.getAttribute("href") || el.getAttribute("xlink:href") : "";
    // A link keeps looking like one; where it leads is shown under the mouse.
    const target = tag === "a" || tag === "area" ? el.getAttribute("href") : null;
    if (target !== null) {
      if (!el.title) el.title = target;
      el.setAttribute("data-link", "");
      // Kept for Ctrl+click (reading.js); the href itself is removed below.
      el.setAttribute("data-href", target);
    }
    for (const name of el.getAttributeNames()) {
      if (name.startsWith("on") || leading.includes(name)) el.removeAttribute(name);
    }
    if (image) {
      const url = await dataURL(path, image);
      if (url) el.setAttribute(tag === "video" ? "poster" : tag === "image" ? "href" : "src", url);
    }
    if (inside?.startsWith("#")) el.setAttribute("href", inside);
    const own = el.getAttribute("style");
    if (own && /url\(/i.test(own)) el.setAttribute("style", await styles(own, path, 0));
  }

  const meta = doc.createElement("meta");
  meta.httpEquiv = "Content-Security-Policy";
  meta.content = policy;
  // Links without address look as links do.
  const look = doc.createElement("style");
  look.textContent = ":where(a[data-link]) { color: -webkit-link; text-decoration: underline; }";
  doc.head.prepend(meta, look);
  // Without a doctype the browser lays the page out differently: keep that.
  return (doc.doctype ? "<!DOCTYPE html>\n" : "") + doc.documentElement.outerHTML;
}

// createPage shows pages in frame. resource reads files (see prepare). Nothing
// in the frame hears events, because no script may run there; the keys are
// handled outside (reading.js).
//
// onLink(address) is called for a Ctrl+click on a link; without Ctrl a link does
// nothing. The frame never hears the click (no script runs in it, and WebKit
// does not call listeners of ours there either). So while Ctrl is held, a
// transparent layer covers the frame; it takes the click and asks the page
// which link lies under the mouse.
export function createPage(frame, { resource, onLink }) {
  let generation = 0; // discards a page that took too long
  const layer = document.createElement("div");
  layer.className = "reading-layer";
  layer.hidden = true;
  frame.after(layer);

  // The link of the page at the mouse position, null: there is none.
  function linkAt(e) {
    const box = frame.getBoundingClientRect();
    const element = frame.contentDocument?.elementFromPoint(e.clientX - box.left, e.clientY - box.top);
    return element?.closest("[data-href]") ?? null;
  }
  layer.addEventListener("mousemove", e => { layer.style.cursor = linkAt(e) ? "pointer" : "default"; });
  layer.addEventListener("click", e => {
    e.preventDefault();
    const link = linkAt(e);
    if (link) onLink(link.getAttribute("data-href"));
  });

  const inner = () => frame.contentWindow;
  const root = () => frame.contentDocument?.documentElement;

  return {
    // doc: { text, path }. The promise ends when the page is there: false if
    // another one has been asked for meanwhile.
    async show({ text, path }) {
      const current = ++generation;
      const html = await prepare(text, path, resource);
      if (current !== generation) return false;
      await new Promise(done => {
        frame.addEventListener("load", done, { once: true });
        frame.srcdoc = html;
      });
      return current === generation;
    },
    // Ctrl is held or let go.
    setCtrl(on) {
      layer.hidden = !on || frame.hidden;
    },
    // Scrolls to the place a link "#name" points to. false: there is none.
    scrollToAnchor(name) {
      let wanted = name;
      try { wanted = decodeURIComponent(name); } catch {}
      const doc = frame.contentDocument;
      const place = doc?.getElementById(wanted) || doc?.getElementsByName(wanted)[0];
      if (!place) return false;
      place.scrollIntoView({ block: "start" });
      return true;
    },
    clear() {
      generation++;
      frame.srcdoc = "";
      layer.hidden = true;
    },
    scroll: () => inner()?.scrollY ?? 0,
    scrollTo: y => inner()?.scrollTo(inner().scrollX, y),
    // A key that scrolls, as it would in a page that has the keyboard.
    key(name, shift) {
      const view = inner();
      if (!view || !root()) return;
      const step = 40;
      const screen = Math.max(view.innerHeight - step, step);
      switch (name) {
        case "ArrowUp": view.scrollBy(0, -step); break;
        case "ArrowDown": view.scrollBy(0, step); break;
        case "ArrowLeft": view.scrollBy(-step, 0); break;
        case "ArrowRight": view.scrollBy(step, 0); break;
        case "PageUp": view.scrollBy(0, -screen); break;
        case "PageDown": view.scrollBy(0, screen); break;
        case " ": view.scrollBy(0, shift ? -screen : screen); break;
        case "Home": view.scrollTo(0, 0); break;
        case "End": view.scrollTo(0, root().scrollHeight); break;
      }
    },
    selection: () => inner()?.getSelection()?.toString() ?? "",
    selectAll() {
      const body = frame.contentDocument?.body;
      if (body) inner().getSelection().selectAllChildren(body);
    },
  };
}
