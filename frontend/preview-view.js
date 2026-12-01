// preview-view.js: tabs and content of the preview, in the main window as well
// as in its own window.
// Every Markdown file you switch to in Vim gets a tab. It stays until you close
// it here, even if the file has long been closed in Vim. The chosen tab stays
// visible even when Vim switches to another file.
import { createPreview } from "./preview.js";
import { createTabs } from "./tabs.js";

// onDone: gives the keyboard back to Vim after a click on the tabs.
export function createPreviewView({ bar, panel, body, onDone }) {
  const preview = createPreview(panel, body);
  // One entry per tab. key is the path, or "#" and Vim's buffer number for a
  // file without a name.
  const docs = [];             // the tabs
  const closed = new Set();    // closed here, until you switch to them again
  let shown = null;            // visible tab
  let visit = 0;               // latest switch that Vim has reported
  let lastId = 0;
  let outdated = 0;            // texts up to this number: from the old folder
  let line = 0;                // Vim's cursor line
  let buffers = { list: [], current: 0 };
  let followed = "";           // cursor position already followed

  // Does Vim's cursor belong to this tab?
  function isCurrent(doc) {
    const now = buffers.list?.find(b => b.nr === buffers.current);
    if (!now) return false;
    return doc.path ? now.name === doc.path : now.nr === doc.nr;
  }

  // Scrolls to the cursor line if something about it has changed, or always.
  function follow(always) {
    if (!shown || !isCurrent(shown)) {
      followed = "";
      return;
    }
    const state = shown.id + ":" + line;
    if (!always && state === followed) return;
    followed = state;
    preview.follow(line);
  }

  const tabs = createTabs(bar, {
    show: id => select(docs.find(doc => doc.id === id)),
    close: id => remove(docs.find(doc => doc.id === id)),
    onDone,
  });
  function drawTabs() {
    tabs.update({
      list: docs.map(doc => ({ nr: doc.id, name: doc.path, modified: false })),
      current: shown ? shown.id : 0,
    });
  }

  function select(doc) {
    if (doc === undefined) return;
    if (shown) shown.scroll = panel.scrollTop;
    shown = doc;
    preview.show(doc);
    panel.scrollTop = doc ? doc.scroll : 0;
    follow(true);
    drawTabs();
  }

  function remove(doc) {
    if (!doc) return;
    const at = docs.indexOf(doc);
    docs.splice(at, 1);
    closed.add(doc.key);
    if (shown === doc) {
      shown = null;
      select(docs[at] || docs[at - 1] || null);
    }
    drawTabs();
  }

  // Remove all tabs.
  function clear() {
    docs.length = 0;
    closed.clear();
    shown = null;
    visit = 0;
    preview.show(null);
    panel.scrollTop = 0;
    drawTabs();
  }

  // Text from Vim
  function update(message) {
    if (message.seq <= outdated) return;
    const key = message.path || "#" + message.buffer;
    const entered = message.visit > visit; // Vim has just switched here
    if (entered) {
      visit = message.visit;
      closed.delete(key);
    }
    if (closed.has(key)) return;

    let doc = docs.find(d => d.key === key);
    if (!doc && message.path) {
      // A new file got its name when saved: the same tab.
      doc = docs.find(d => !d.path && d.nr === message.buffer);
      if (doc) Object.assign(doc, { key, path: message.path });
    }
    // Messages can overtake each other: an older one does not count.
    if (doc && message.seq <= doc.seq) return;
    const text = message.text || "";
    const changed = !doc || doc.text !== text || doc.tooBig !== !!message.tooBig;
    if (!doc) {
      doc = { id: ++lastId, key, path: message.path || "", scroll: 0 };
      docs.push(doc);
    }
    Object.assign(doc, { seq: message.seq, nr: message.buffer, text, tooBig: !!message.tooBig });

    if (!shown) {
      select(doc);
      return;
    }
    if (doc === shown && changed) {
      preview.show(doc);
      follow(true);
    }
    drawTabs();
  }

  new ResizeObserver(() => follow(true)).observe(panel);
  preview.show(null);

  return {
    update,
    clear,
    // Another folder: Vim has closed all files, the tabs disappear.
    reset(change) {
      outdated = change.previewSeq;
      clear();
    },
    setBuffers(state) {
      buffers = state;
      follow(false);
    },
    setLine(number) {
      line = number;
      follow(false);
    },
    // Label anew, for example after a change of language.
    redraw() {
      const scroll = panel.scrollTop;
      preview.show(shown);
      panel.scrollTop = scroll;
      drawTabs();
    },
  };
}
