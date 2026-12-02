// reading.js: the reading view. It shows a Markdown or HTML file formatted, an
// image, or a binary file as hex, in place of Vim, read only. While it is
// visible it has the keyboard, so no key reaches Vim. Vim keeps running
// underneath, at the same size. Markdown is displayed by markdown.js, HTML by
// page.js, images by picture.js, binary files by hex.js.
//
// Image and other binary files are switched to the view as soon as they are
// open, because Vim's text of them is hardly of use. SVG is text and stays in
// Vim until asked for.
//
// Which files are switched to the reading view is remembered per file, so every
// tab keeps its view. What is shown always follows Vim: the view belongs to the
// file Vim currently shows.
//
// While Vim carries out a command, it may ask a question (unsaved changes, swap
// file). If it takes longer than a moment, the view uncovers Vim and comes back
// when Vim is done.
import { createMarkdown } from "./markdown.js";
import { createPage } from "./page.js";
import { createPicture, svgSize } from "./picture.js";
import { createHex } from "./hex.js";
import { t } from "./i18n.js";

// So many milliseconds Vim may be busy before the view uncovers it.
const patience = 250;

// Keys that scroll the text. All other keys are swallowed, so that for example
// Ctrl+R, a habit from Vim, does not reload the page.
const scrolling = ["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight",
  "PageUp", "PageDown", "Home", "End", " "];

// What the view shows for a file from Vim's list, null: there is no view for it.
const kindOf = b => !b ? null : b.image ? "image" : b.binary ? "hex"
  : b.svg ? "svg" : b.html ? "html" : b.markdown ? "markdown" : null;
// These show the file itself, not Vim's text, and appear at once.
const fromFile = kind => kind === "image" || kind === "hex";

// panel scrolls, body in it holds the Markdown text, frame an HTML page, box an
// image, table a binary file. read(nr) asks Vim for the text, image(path) reads
// an image file, section(path, offset) a part of any file, resource reads a file
// an HTML page refers to,
// copy puts text on the clipboard, jump(nr, line) puts Vim's cursor there,
// openLink(doc, ref) opens a file a link points to, openExternal(address) an
// address on the web, onError(error) shows a failure, focusTerminal gives the
// keyboard to Vim, onChange is called when a tab may have to be drawn
// differently.
export function createReading({ panel, body, frame, box, table, read, image, section, resource, copy, jump, openLink, openExternal, onError, focusTerminal, onChange }) {
  const view = createMarkdown(panel, body);
  const page = createPage(frame, { resource, onLink: href => follow(href) });
  const picture = createPicture(box);
  const hex = createHex(table, { go: offset => showSection(offset) });
  // Files that have been switched to the view by themselves. After Esc they
  // stay in Vim.
  const seen = new Set();
  const key = b => `${b.nr}\n${b.name}`;
  // Vim's buffer number of every file switched to the reading view. scroll: the
  // position in the text, null: go to Vim's cursor line.
  const modes = new Map();
  let buffers = { list: [], current: 0 };
  let line = 0;      // Vim's cursor line
  let shown = 0;     // buffer that belongs to the content of the panel
  let doc = null;    // its content, null: not there yet
  let kind = null;   // its kind (kindOf)
  let loads = 0;     // latest reading of a file
  let seq = 0;       // latest text from Vim
  let busy = 0;      // timer, while Vim is busy for a moment
  let waiting = false; // Vim is busy for longer: probably it asks something
  let linkUntil = 0;   // until then a file opened by a link shows in the view too

  const wanted = () => !waiting && modes.has(buffers.current);
  const buffer = nr => buffers.list?.find(b => b.nr === nr);
  // What the view shows for the file nr. Any file can be shown as hex.
  const kindFor = nr => modes.get(nr)?.hex ? "hex" : kindOf(buffer(nr));
  const isPage = () => !frame.hidden;
  const isPicture = () => !box.hidden;

  const position = () => isPage() ? page.scroll() : panel.scrollTop;
  function scrollTo(y) {
    if (isPage()) page.scrollTo(y);
    else panel.scrollTop = y;
  }
  const focus = () => panel.focus({ preventScroll: true });

  function keepScroll() {
    const mode = modes.get(shown);
    if (mode && !panel.hidden && doc) mode.scroll = position();
  }

  // Shows the part of the panel for a kind of file.
  function arrange(next) {
    const drawing = next === "image" || next === "svg";
    body.hidden = next !== "markdown";
    frame.hidden = next !== "html";
    box.hidden = !drawing;
    table.hidden = next !== "hex";
    panel.classList.toggle("hex", next === "hex");
    panel.classList.toggle("markdown", next === "markdown");
    panel.classList.toggle("page", next === "html");
    panel.classList.toggle("picture", drawing);
  }

  // Empties the panel and makes it ready for the file shown.
  function prepareFor(nr) {
    kind = kindFor(nr);
    body.replaceChildren();
    page.clear();
    picture.clear();
    hex.clear();
    arrange(kind);
  }

  // A message instead of the file.
  function hint(text) {
    if (body.hidden) {
      frame.hidden = true;
      box.hidden = true;
      table.hidden = true;
      body.hidden = false;
      panel.classList.remove("page", "picture", "hex");
    }
    const p = document.createElement("p");
    p.className = "md-hint";
    p.textContent = text;
    body.replaceChildren(p);
  }

  // Shows an image from its address, see picture.show.
  async function draw(src, drawing) {
    const shownDoc = doc;
    arrange(kind);
    body.replaceChildren();
    const name = doc.path.split(/[\\/]/).pop();
    if (!await picture.show(src, name, drawing) && doc === shownDoc) hint(t("imageFailed"));
  }

  // Reads an image file, or a section of a binary one, and shows it if it has
  // changed.
  async function loadFile(nr) {
    const path = buffer(nr)?.name || "";
    const wantImage = kind === "image";
    const load = ++loads;
    const outdated = () => load !== loads || shown !== nr || panel.hidden;
    let file;
    try {
      file = await (wantImage ? image(path) : section(path, modes.get(nr)?.offset || 0));
    } catch (err) {
      if (outdated()) return;
      doc = { path, kind };
      picture.clear();
      hex.clear();
      hint(String(err.message || err));
      return;
    }
    if (outdated()) return;
    if (wantImage) {
      const src = `data:${file.type};base64,${file.data || ""}`;
      if (doc?.src === src && doc.path === path) return;
      doc = { path, kind, src };
      draw(src);
    } else {
      showBytes(path, file);
    }
  }

  function showBytes(path, file) {
    const flags = { binary: !!buffer(shown)?.binary, modified: !!buffer(shown)?.modified };
    const src = `${file.offset} ${file.size} ${flags.binary} ${flags.modified} ${file.data || ""}`;
    if (doc?.src === src && doc.path === path) return;
    const mode = modes.get(shown);
    // Where to scroll: as before, but another section starts at its top.
    const y = doc?.offset === undefined ? mode.scroll ?? 0
      : doc.offset === file.offset ? panel.scrollTop : 0;
    doc = { path, kind, src, offset: file.offset };
    mode.offset = file.offset;
    arrange(kind);
    body.replaceChildren();
    hex.show(file, flags);
    panel.scrollTop = y;
  }

  // A button for another section of a binary file.
  function showSection(offset) {
    const mode = modes.get(shown);
    if (!mode) return;
    mode.offset = offset;
    focus();
    loadFile(shown);
  }

  // Asks for the content of the file shown. The text comes later (setText).
  function refresh() {
    if (fromFile(kind)) loadFile(shown);
    else read(shown);
  }

  // Shows or hides the panel, whatever the state asks for.
  function update() {
    if (!wanted()) {
      if (!panel.hidden) {
        keepScroll();
        panel.hidden = true;
        focusTerminal();
      }
    } else if (panel.hidden || shown !== buffers.current) {
      keepScroll();
      panel.hidden = false;
      if (shown !== buffers.current) {
        shown = buffers.current;
        doc = null;
        prepareFor(shown);
      } else if (doc) {
        scrollTo(modes.get(shown).scroll ?? 0);
      }
      focus();
      refresh();
    }
    onChange();
  }

  // Back to Vim for the current file.
  function leave() {
    modes.delete(buffers.current);
    shown = 0;
    update();
  }

  function enter() {
    modes.set(buffers.current, { scroll: null });
    shown = 0; // render anew and go to Vim's cursor line
    update();
  }

  // A click in an HTML page moves the keyboard into the frame, where nothing
  // hears it. So it is taken back: Esc and the other keys must keep working.
  window.addEventListener("blur", () => setTimeout(() => {
    if (!panel.hidden && document.activeElement === frame) focus();
  }));

  panel.addEventListener("keydown", e => {
    // Alt belongs to the menu and to the system (Alt+F4).
    if (e.altKey || ["Alt", "AltGraph", "Control", "Meta", "Shift"].includes(e.key)) return;
    if (e.key === "Escape") {
      e.preventDefault();
      leave();
      return;
    }
    const command = e.ctrlKey || e.metaKey;
    const name = e.key.toLowerCase();
    if (isPicture()) {
      e.preventDefault(); // nothing to scroll or to mark
      return;
    }
    if (isPage()) {
      // The page does not have the keyboard: do here what the key would do.
      e.preventDefault();
      if (command && (name === "c" || name === "insert")) {
        const text = page.selection();
        if (text) copy(text);
      } else if (command && name === "a") page.selectAll();
      else if (scrolling.includes(e.key) || (command && ["home", "end"].includes(name))) {
        page.key(e.key, e.shiftKey);
      }
      return;
    }
    if (command && name === "a" && !table.hidden) {
      e.preventDefault();
      hex.selectAll();
      return;
    }
    if (command && ["c", "a", "insert", "home", "end"].includes(name)) return;
    if (!command && scrolling.includes(e.key)) return;
    e.preventDefault();
  });

  // Ctrl+click on a link, with Cmd on macOS. Without it a link does nothing, so
  // nothing opens by accident. The address is the link's own text:
  //   #name           the heading or place in this page
  //   http(s)://...   the browser of the system
  //   a file          opens as a tab, shown in the view too when it can be
  //   anything else   stays shut (javascript:, file:, mailto: ...)
  function follow(href) {
    const target = (href || "").trim();
    if (!target) return;
    if (target.startsWith("#")) {
      (isPage() ? page : view).scrollToAnchor(target.slice(1));
      return;
    }
    if (/^https?:\/\//i.test(target)) {
      openExternal(target).catch(onError);
      return;
    }
    if (/^([a-z][a-z0-9+.-]*:|\/\/)/i.test(target) || !doc?.path) return;
    linkUntil = Date.now() + 3000;
    openLink(doc.path, target).catch(err => {
      linkUntil = 0;
      onError(err);
    });
  }

  body.addEventListener("click", e => {
    const link = e.target.closest("a[data-href]");
    if (!link) return;
    e.preventDefault();
    if (e.ctrlKey || e.metaKey) follow(link.dataset.href);
  });

  // While Ctrl (Cmd) is held, links show a hand.
  const showCtrl = on => {
    panel.classList.toggle("ctrl", on);
    page.setCtrl(on);
  };
  // Some web views (WebKit) report the key itself only on the next event, so
  // the key is looked at as well.
  const isCtrl = e => e.key === "Control" || e.key === "Meta";
  window.addEventListener("keydown", e => showCtrl(isCtrl(e) || e.ctrlKey || e.metaKey));
  window.addEventListener("keyup", e => showCtrl(!isCtrl(e) && (e.ctrlKey || e.metaKey)));
  window.addEventListener("blur", () => showCtrl(false));

  // Double click on a block: Vim, with the cursor there.
  body.addEventListener("dblclick", e => {
    const block = e.target.closest("[data-line]");
    if (!block) return;
    const nr = shown;
    window.getSelection().removeAllRanges();
    leave();
    jump(nr, Number(block.dataset.line) + 1);
  });

  return {
    visible: () => !panel.hidden,
    focus,
    // Is the view chosen for the file nr? For the current one: is it visible?
    isOn: nr => nr === buffers.current ? wanted() : modes.has(nr),

    // Is the current file shown as hex?
    isHex: () => !!modes.get(buffers.current)?.hex && wanted(),
    // Can the current file be shown as hex? It needs a name: the file is read.
    canHex: () => !!buffer(buffers.current)?.name,

    // Menu "Hex View": on or off for the current file.
    toggleHex() {
      if (waiting || !buffer(buffers.current)?.name) return;
      if (modes.get(buffers.current)?.hex) {
        leave();
        return;
      }
      modes.set(buffers.current, { scroll: null, hex: true });
      shown = 0;
      update();
    },

    // Click on the sign in a tab. show(nr) makes Vim show another file.
    toggle(nr, show) {
      if (waiting) return; // answer Vim first
      if (nr === buffers.current) {
        if (modes.has(nr)) leave();
        else enter();
        return;
      }
      if (!modes.has(nr)) modes.set(nr, { scroll: null });
      show(nr);
      onChange();
    },

    // The open files, from Vim.
    setBuffers(state) {
      const previous = buffers.current;
      buffers = state;
      // Closed files, and files without a view any more, are forgotten.
      for (const nr of modes.keys()) {
        if (!(modes.get(nr).hex ? buffer(nr)?.name : kindOf(buffer(nr)))) modes.delete(nr);
      }
      for (const old of seen) {
        if (!state.list?.some(b => key(b) === old)) seen.delete(old);
      }
      // A Markdown or HTML file opened by a link goes to the view too.
      if (Date.now() < linkUntil && state.current !== previous) {
        const next = kindOf(buffer(state.current));
        if (next === "markdown" || next === "html") {
          if (!modes.has(state.current)) modes.set(state.current, { scroll: null });
          linkUntil = 0;
        }
      }
      // A new image or binary file goes to the view at once.
      for (const b of state.list || []) {
        if (fromFile(kindOf(b)) && !seen.has(key(b))) {
          seen.add(key(b));
          modes.set(b.nr, { scroll: null });
        }
      }
      // The file shown has become another kind, for example by "Save As".
      if (shown && buffer(shown) && kindFor(shown) !== kind) shown = 0;
      if (!modes.has(shown)) shown = 0;
      const before = !panel.hidden && shown === state.current;
      update();
      if (before && !panel.hidden) refresh(); // the content may have changed
    },

    setLine(number) {
      line = number;
    },

    // The text from Vim: { seq, buffer, text, tooBig }
    async setText(message) {
      if (panel.hidden || message.buffer !== shown || message.seq <= seq) return;
      seq = message.seq;
      const file = buffer(shown);
      if (fromFile(kind)) return;
      const next = {
        text: message.text || "", tooBig: !!message.tooBig,
        kind, path: file?.name || "",
      };
      if (doc && doc.text === next.text && doc.tooBig === next.tooBig
        && doc.path === next.path) return;
      const first = !doc;
      const scroll = position();
      doc = next;
      const mode = modes.get(shown);
      if (doc.tooBig) return hint(t("tooBig"));
      if (doc.kind === "svg") {
        draw("data:image/svg+xml;charset=utf-8," + encodeURIComponent(doc.text),
          { size: svgSize(doc.text) });
        return;
      }
      if (doc.kind === "html") {
        // The page takes a moment. It cannot follow Vim's cursor line.
        frame.hidden = false;
        body.hidden = true;
        panel.classList.add("page");
        if (!await page.show(doc) || doc !== next || panel.hidden) return;
        page.scrollTo(first ? mode.scroll ?? 0 : scroll);
        return;
      }
      view.show(doc);
      if (!first) {
        panel.scrollTop = scroll;
        return;
      }
      if (mode.scroll === null) {
        panel.scrollTop = 0;
        view.follow(line);
      } else {
        panel.scrollTop = mode.scroll;
      }
    },

    // busy: a command of vimframe starts. Otherwise Vim waits for input again;
    // failed: with an error message.
    setBusy({ busy: started, failed }) {
      if (started) {
        if (!busy && !waiting) {
          busy = setTimeout(() => {
            busy = 0;
            waiting = true;
            update();
          }, patience);
        }
        return;
      }
      clearTimeout(busy);
      busy = 0;
      waiting = false;
      // Vim's error message must not stay covered.
      if (failed && modes.has(buffers.current)) leave();
      else update();
    },

    // Label anew after a change of language.
    redraw() {
      picture.redraw();
      hex.redraw();
      if (!doc) return;
      if (doc.tooBig) return hint(t("tooBig"));
      if (doc.kind !== "markdown") return; // nothing else of vimframe's own
      const scroll = panel.scrollTop;
      view.show(doc);
      panel.scrollTop = scroll;
    },
  };
}
