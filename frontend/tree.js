// tree.js: the file tree. Paths are relative to the opened folder, separated by
// "/".
export function createTree(root, { list, open, onError }) {
  const expanded = new Set();
  let active = "";
  let generation = 0; // discards answers for an earlier folder
  // What each shown folder looked like at the last reading: its names, so a
  // refresh draws only what has changed. Key: the path of the folder.
  const shown = new Map();
  // How to open a folder row, for folders that shall be open (expand()).
  const openers = new WeakMap();

  // Ignore upper and lower case, as Windows does.
  function mark() {
    for (const row of root.querySelectorAll(".row")) {
      row.classList.toggle("active", row.dataset.path.toLowerCase() === active.toLowerCase());
    }
  }

  async function fill(ul, dir) {
    const current = generation;
    let entries;
    try {
      entries = await list(dir);
    } catch (err) {
      if (current === generation) {
        expanded.delete(dir);
        onError(err);
      }
      return;
    }
    // Another folder or a refresh has started while list() was running.
    if (current !== generation) return;
    const names = entries.map(entry => (entry.dir ? "/" : "") + entry.name).join("\n");
    if (shown.get(dir) === names && ul.childElementCount > 0) {
      // Nothing new here: leave the rows as they are (no flicker, the scroll
      // position stays) and look at the open folders below.
      for (const li of ul.children) {
        const row = li.querySelector(":scope > .row.dir");
        const children = li.querySelector(":scope > ul");
        if (!row || !children) continue;
        if (row.classList.contains("open")) fill(children, row.dataset.path);
        else if (expanded.has(row.dataset.path)) openers.get(row)?.();
      }
      return;
    }
    shown.set(dir, names);
    ul.replaceChildren(...entries.map(entry => item(dir, entry)));
    mark();
  }

  function item(dir, entry) {
    const path = dir ? dir + "/" + entry.name : entry.name;
    const li = document.createElement("li");
    const row = document.createElement("button");
    row.className = entry.dir ? "row dir" : "row";
    row.append(entry.name);
    row.title = path;
    row.dataset.path = path;
    li.append(row);

    if (!entry.dir) {
      row.addEventListener("click", () => open(path));
      return li;
    }

    const children = document.createElement("ul");
    li.append(children);
    const show = () => {
      row.classList.add("open");
      fill(children, path);
    };
    openers.set(row, show);
    row.addEventListener("click", () => {
      if (row.classList.toggle("open")) {
        expanded.add(path);
        show();
      } else {
        expanded.delete(path);
        shown.delete(path);
        children.replaceChildren();
      }
    });
    if (expanded.has(path)) show();
    return li;
  }

  return {
    // No folder: empty.
    clear() {
      generation++;
      expanded.clear();
      shown.clear();
      root.replaceChildren();
    },
    // New folder: everything collapsed.
    load() {
      generation++;
      expanded.clear();
      shown.clear();
      root.replaceChildren();
      return fill(root, "");
    },
    // Read again, expanded folders stay open. Only changed folders are redrawn.
    refresh() {
      generation++;
      return fill(root, "");
    },
    // Open a folder and the folders above it, and read again (a new file or
    // folder shall be seen).
    expand(dir) {
      let path = "";
      for (const part of dir.split("/").filter(Boolean)) {
        path = path ? path + "/" + part : part;
        expanded.add(path);
      }
      generation++;
      return fill(root, "");
    },
    // An entry has a new path: its open folders stay open.
    rename(from, to) {
      for (const path of [...expanded]) {
        if (path === from || path.startsWith(from + "/")) {
          expanded.delete(path);
          expanded.add(to + path.slice(from.length));
        }
      }
      for (const path of [...shown.keys()]) {
        if (path === from || path.startsWith(from + "/")) shown.delete(path);
      }
    },
    // An entry is gone: forget that it was open.
    forget(from) {
      for (const path of [...expanded]) {
        if (path === from || path.startsWith(from + "/")) expanded.delete(path);
      }
      for (const path of [...shown.keys()]) {
        if (path === from || path.startsWith(from + "/")) shown.delete(path);
      }
    },
    // The entry under an element: its path and whether it is a folder, or null
    // (empty part of the tree).
    entryAt(element) {
      const row = element.closest?.(".row");
      if (!row || !root.contains(row)) return null;
      return { path: row.dataset.path, dir: row.classList.contains("dir") };
    },
    // Mark the entry a menu is open for (null: none).
    setTarget(path) {
      for (const row of root.querySelectorAll(".row")) {
        row.classList.toggle("target", path !== null && row.dataset.path === path);
      }
    },
    setActive(path) {
      active = path || "";
      mark();
    },
  };
}
