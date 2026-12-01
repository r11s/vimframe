// reading.js: the reading view. It shows a Markdown or HTML file formatted in
// place of Vim, read only. While it is visible it has the keyboard, so no key
// reaches Vim. Vim keeps running underneath, at the same size.
// Markdown is displayed by markdown.js, HTML by page.js.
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
import { t } from "./i18n.js";

// So many milliseconds Vim may be busy before the view uncovers it.
const patience = 250;

// Keys that scroll the text. All other keys are swallowed, so that for example
// Ctrl+R, a habit from Vim, does not reload the page.
const scrolling = ["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight",
  "PageUp", "PageDown", "Home", "End", " "];

// panel scrolls, body in it holds the Markdown text, frame an HTML page.
// read(nr) asks Vim for the text, resource reads a file an HTML page refers to,
// copy puts text on the clipboard, jump(nr, line) puts Vim's cursor there,
// focusTerminal gives the keyboard to Vim, onChange is called when a tab may
// have to be drawn differently.
export function createReading({ panel, body, frame, read, resource, copy, jump, focusTerminal, onChange }) {
  const view = createMarkdown(panel, body);
  const page = createPage(frame, { resource });
  // Vim's buffer number of every file switched to the reading view. scroll: the
  // position in the text, null: go to Vim's cursor line.
  const modes = new Map();
  let buffers = { list: [], current: 0 };
  let line = 0;      // Vim's cursor line
  let shown = 0;     // buffer that belongs to the content of the panel
  let doc = null;    // its text, null: not there yet
  let seq = 0;       // latest text from Vim
  let busy = 0;      // timer, while Vim is busy for a moment
  let waiting = false; // Vim is busy for longer: probably it asks something

  const wanted = () => !waiting && modes.has(buffers.current);
  const buffer = nr => buffers.list?.find(b => b.nr === nr);
  const isPage = () => !frame.hidden;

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

  // Empties the panel and makes it ready for the file shown.
  function prepareFor(nr) {
    const html = !!buffer(nr)?.html;
    body.replaceChildren();
    body.hidden = html;
    frame.hidden = !html;
    page.clear();
    panel.classList.toggle("page", html);
    panel.classList.toggle("markdown", !html);
  }

  // A message instead of the file.
  function hint(text) {
    if (isPage()) {
      frame.hidden = true;
      body.hidden = false;
      panel.classList.remove("page");
    }
    const p = document.createElement("p");
    p.className = "md-hint";
    p.textContent = text;
    body.replaceChildren(p);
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
      read(shown);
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
    if (command && ["c", "a", "insert", "home", "end"].includes(name)) return;
    if (!command && scrolling.includes(e.key)) return;
    e.preventDefault();
  });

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
      buffers = state;
      // Closed files, and files that are no Markdown or HTML any more, are
      // forgotten.
      for (const nr of modes.keys()) {
        if (!state.list?.some(b => b.nr === nr && (b.markdown || b.html))) modes.delete(nr);
      }
      // The file shown has become another kind, for example by "Save As".
      if (shown && doc && !!buffer(shown)?.html !== !!doc.html) shown = 0;
      if (!modes.has(shown)) shown = 0;
      const before = !panel.hidden && shown === state.current;
      update();
      if (before && !panel.hidden) read(shown); // the text may have changed
    },

    setLine(number) {
      line = number;
    },

    // The text from Vim: { seq, buffer, text, tooBig }
    async setText(message) {
      if (panel.hidden || message.buffer !== shown || message.seq <= seq) return;
      seq = message.seq;
      const file = buffer(shown);
      const next = {
        text: message.text || "", tooBig: !!message.tooBig,
        html: !!file?.html, path: file?.name || "",
      };
      if (doc && doc.text === next.text && doc.tooBig === next.tooBig
        && doc.path === next.path) return;
      const first = !doc;
      const scroll = position();
      doc = next;
      const mode = modes.get(shown);
      if (doc.tooBig) return hint(t("tooBig"));
      if (doc.html) {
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
      if (!doc) return;
      if (doc.tooBig) return hint(t("tooBig"));
      if (doc.html) return; // nothing of vimframe's own in a page
      const scroll = panel.scrollTop;
      view.show(doc);
      panel.scrollTop = scroll;
    },
  };
}
