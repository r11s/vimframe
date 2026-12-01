// reading.js: the reading view. It shows a Markdown file formatted in place of
// Vim, read only. While it is visible it has the keyboard, so no key reaches
// Vim. Vim keeps running underneath, at the same size.
//
// Which files are switched to the reading view is remembered per file, so every
// tab keeps its view. What is shown always follows Vim: the view belongs to the
// file Vim currently shows.
//
// While Vim carries out a command, it may ask a question (unsaved changes, swap
// file). If it takes longer than a moment, the view uncovers Vim and comes back
// when Vim is done.
import { createMarkdown } from "./markdown.js";

// So many milliseconds Vim may be busy before the view uncovers it.
const patience = 250;

// Keys that scroll the text. All other keys are swallowed, so that for example
// Ctrl+R, a habit from Vim, does not reload the page.
const scrolling = ["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight",
  "PageUp", "PageDown", "Home", "End", " "];

// panel scrolls, body in it holds the text. read(nr) asks Vim for the text,
// jump(nr, line) puts Vim's cursor there, focusTerminal gives the keyboard to
// Vim, onChange is called when a tab may have to be drawn differently.
export function createReading({ panel, body, read, jump, focusTerminal, onChange }) {
  const view = createMarkdown(panel, body);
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

  function keepScroll() {
    const mode = modes.get(shown);
    if (mode && !panel.hidden && doc) mode.scroll = panel.scrollTop;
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
        body.replaceChildren();
      } else if (doc) {
        panel.scrollTop = modes.get(shown).scroll ?? 0;
      }
      panel.focus({ preventScroll: true });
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

  panel.addEventListener("keydown", e => {
    // Alt belongs to the menu and to the system (Alt+F4).
    if (e.altKey || ["Alt", "AltGraph", "Control", "Meta", "Shift"].includes(e.key)) return;
    if (e.key === "Escape") {
      e.preventDefault();
      leave();
      return;
    }
    const command = e.ctrlKey || e.metaKey;
    if (command && ["c", "a", "insert", "home", "end"].includes(e.key.toLowerCase())) return;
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
    focus: () => panel.focus({ preventScroll: true }),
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
      // Closed files, and files that are no Markdown any more, are forgotten.
      for (const nr of modes.keys()) {
        if (!state.list?.some(b => b.nr === nr && b.markdown)) modes.delete(nr);
      }
      if (!modes.has(shown)) shown = 0;
      const before = !panel.hidden && shown === state.current;
      update();
      if (before && !panel.hidden) read(shown); // the text may have changed
    },

    setLine(number) {
      line = number;
    },

    // The text from Vim: { seq, buffer, text, tooBig }
    setText(message) {
      if (panel.hidden || message.buffer !== shown || message.seq <= seq) return;
      seq = message.seq;
      const next = { text: message.text || "", tooBig: !!message.tooBig };
      if (doc && doc.text === next.text && doc.tooBig === next.tooBig) return;
      const first = !doc;
      const scroll = panel.scrollTop;
      doc = next;
      view.show(doc);
      if (!first) {
        panel.scrollTop = scroll;
        return;
      }
      const mode = modes.get(shown);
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
      const scroll = panel.scrollTop;
      view.show(doc);
      panel.scrollTop = scroll;
    },
  };
}
