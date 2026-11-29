// Tabs und Inhalt der Vorschau, im Hauptfenster wie im eigenen Fenster.
// Jede md, zu der man in Vim wechselt, bekommt einen Tab. Er bleibt, bis man
// ihn hier schliesst, auch wenn die Datei in Vim längst zu ist. Angezeigt
// bleibt der gewählte Tab, auch wenn Vim zu einer anderen Datei wechselt.
import { createPreview } from "./preview.js";
import { createTabs } from "./tabs.js";

// onDone: gibt die Tastatur nach einem Klick auf die Tabs wieder Vim.
export function createPreviewView({ bar, panel, body, onDone }) {
  const preview = createPreview(panel, body);
  const docs = [];             // die Tabs
  const closed = new Set();    // hier geschlossen, bis man wieder zu ihnen wechselt
  let shown = null;            // sichtbarer Tab
  let visit = 0;               // zählt diese Wechsel
  let lastId = 0;
  let outdated = 0;            // Texte bis zu dieser Nummer: aus dem alten Ordner
  let line = 0;                // Vims Cursorzeile
  let buffers = { list: [], current: 0 };
  let followed = "";           // Cursorstand, dem schon gefolgt wurde

  // Gehört Vims Cursor zu diesem Tab?
  function isCurrent(doc) {
    const now = buffers.list?.find(b => b.nr === buffers.current);
    if (!now) return false;
    return doc.path ? now.name === doc.path : now.nr === doc.nr;
  }

  // Rollt zur Cursorzeile, wenn sich an ihr etwas geändert hat oder always.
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

  // Alle Tabs weg.
  function clear() {
    docs.length = 0;
    closed.clear();
    shown = null;
    visit = 0;
    preview.show(null);
    panel.scrollTop = 0;
    drawTabs();
  }

  // Text von Vim
  function update(message) {
    if (message.seq <= outdated) return;
    const key = message.path || "#" + message.buffer;
    const entered = message.visit > visit; // Vim hat eben hierher gewechselt
    if (entered) {
      visit = message.visit;
      closed.delete(key);
    }
    if (closed.has(key)) return;

    let doc = docs.find(d => d.key === key);
    if (!doc && message.path) {
      // Eine neue Datei bekam beim Speichern ihren Namen: derselbe Tab.
      doc = docs.find(d => !d.path && d.nr === message.buffer);
      if (doc) Object.assign(doc, { key, path: message.path });
    }
    // Meldungen können sich überholen: Älteres zählt nicht.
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
    // Anderer Ordner: Vim hat alle Dateien geschlossen, die Tabs verschwinden.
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
    // Neu beschriften, z. B. nach einem Wechsel der Sprache.
    redraw() {
      const scroll = panel.scrollTop;
      preview.show(shown);
      panel.scrollTop = scroll;
      drawTabs();
    },
  };
}
