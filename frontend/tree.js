// tree.js: the file tree. Paths are relative to the opened folder, separated by
// "/".
export function createTree(root, { list, open, onError }) {
  const expanded = new Set();
  let active = "";
  let generation = 0; // discards answers for an earlier folder
  // What each shown folder looked like at the last reading: its names, so a
  // refresh draws only what has changed. Key: the path of the folder.
  const shown = new Map();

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
        const row = li.querySelector(":scope > .row.dir.open");
        const children = li.querySelector(":scope > ul");
        if (row && children) fill(children, row.dataset.path);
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
    setActive(path) {
      active = path || "";
      mark();
    },
  };
}
