// settings.js: the settings page, like the settings of VS Code. It lies over Vim
// in the editor area, with its own tab. At the top a search box, at the left the
// categories, then each setting with its title, a short explanation and its
// control. A setting you changed is marked and can be taken back.
//
// The page keeps nothing itself: values and choices come from app.js (state) and
// every change goes back there (choose, setColors, setLanguage).
import { language, languages, t } from "./i18n.js";
import { defaultSize, fontNames, fontSizes, leadings, validFont } from "./terminalfont.js";

const element = (tag, className = "", text = "") => {
  const el = document.createElement(tag);
  if (className) el.className = className;
  if (text) el.textContent = text;
  return el;
};
// The choice without some of its entries.
const without = (view, ...names) => {
  const rest = { ...view };
  for (const name of names) delete rest[name];
  return rest;
};

// createSettings: panel is the element of the page.
//   state()                    { view, vimView, colors, scheme, theme, started } (app.js);
//                              started is the choice that applied at the start
//   choose(view)               takes over and saves the own choice, gives a promise
//   setColors(name, look)      chooses a color scheme
//   setLanguage(code)          chooses the language
//   openVimrc()                opens the vimrc in a tab
//   helpLanguage               { info(), set(code) }: the language of the Vim help texts
//   vim                        { info(), set(path), choose(), setEditor(editor) }: the editor (Vim or
//                              Neovim) and the path to it
//   run(action)                runs an action that gives a promise, shows errors
//   onChange(visible)          the page was shown or hidden
export function createSettings({ panel, state, choose, setColors, setLanguage, openVimrc, helpLanguage: helpApi, vim: vimPath, run, onChange }) {
  const view = () => state().view;
  const vim = () => state().vimView;
  const started = () => state().started || {};
  let editorInfo = null; // what Go said last about the chosen editor (see "editor" below)
  // What Go said last about the language of the help: the choice and the
  // translations Vim has (loaded when the page is shown, see "helpLanguage").
  let helpChoice = { choice: "auto", options: [] };
  const setHelpChoice = async code => { helpChoice = await helpApi.set(code); };
  // Chooses Vim or Neovim; the path row then shows the path of that editor.
  const chooseEditor = async value => {
    editorInfo = await vimPath.setEditor(value);
    const pathRow = rows.find(row => row.def.id === "vimPath");
    if (pathRow) await pathRow.load();
  };

  // A setting that is on or off, read from what Vim reports and set by a choice
  // of the same name.
  const vimFlag = (id, name, hint, more = {}) => ({
    id, cat: "vim", kind: "flag", hint,
    get: () => !!vim()[name],
    set: on => choose({ ...view(), [name]: on }),
    changed: () => view()[name] !== undefined,
    reset: () => choose(without(view(), name)),
    ...more,
  });
  // A setting of VimFrame that is on unless switched off.
  const onFlag = (id, name) => ({
    id, cat: "vimframe", kind: "flag",
    get: () => view()[name] !== false,
    set: on => choose(on ? without(view(), name) : { ...view(), [name]: false }),
    changed: () => view()[name] === false,
    reset: () => choose(without(view(), name)),
  });
  // A setting of the terminal font. read(choice) gives its value from a choice,
  // as a string: now (get) and at the start (startValue). Where the two differ
  // the row says in red that a restart is needed.
  const restartChoice = def => ({
    cat: "vimframe", restart: true,
    get: () => def.read(view()), startValue: () => def.read(started()),
    ...def,
  });
  // A choice of a number: the default value takes the key away.
  const numberChoice = (id, key, standard, options, format) => restartChoice({
    id, kind: "choice", extra: true,
    options: () => options.map(n => ({ value: String(n), label: format(n) })),
    read: v => String(v[key] || standard),
    set: value => choose(Number(value) === standard ? without(view(), key) : { ...view(), [key]: Number(value) }),
    changed: () => !!view()[key],
    reset: () => choose(without(view(), key)),
  });
  const colorNames = ["red", "orange", "yellow", "green", "blue", "violet"];
  const schemeOptions = () => {
    const { colors } = state();
    const group = (look, title) => (colors[look] || []).map(name => ({ value: look + ":" + name, label: name, group: t(title) }));
    return [{ value: "", label: t("vimrcColors") }, ...group("light", "lightSchemes"), ...group("dark", "darkSchemes")];
  };

  // The settings, in the order they are shown.
  const definitions = () => [
    { id: "language", cat: "vimframe", kind: "choice",
      options: () => Object.entries(languages).map(([value, label]) => ({ value, label })),
      get: language, set: setLanguage },
    // The language of the Vim help in the browser. Only translations that Vim
    // has are offered; without one the choice would change nothing.
    { id: "helpLanguage", cat: "vimframe", kind: "choice",
      options: () => [{ value: "auto", label: t("helpLangAuto") }, { value: "en", label: "English" },
        ...helpChoice.options.map(({ code, name }) => ({ value: code, label: name }))],
      get: () => helpChoice.choice,
      set: setHelpChoice,
      enabled: () => helpChoice.options.length > 0,
      changed: () => helpChoice.choice !== "auto",
      reset: () => setHelpChoice("auto"),
      load: async () => { helpChoice = await helpApi.info(); refresh(); } },
    { id: "colorScheme", cat: "vimframe", kind: "choice", options: schemeOptions,
      get: () => { const { colors, scheme, theme } = state(); return colors.choice ? theme + ":" + scheme : ""; },
      set: value => {
        if (!value) return setColors("", "");
        const at = value.indexOf(":");
        return setColors(value.slice(at + 1), value.slice(0, at));
      },
      changed: () => !!state().colors.choice, reset: () => setColors("", "") },
    onFlag("contrast", "contrast"),
    onFlag("guiAttrs", "guiAttrs"),
    { id: "cursorShape", cat: "vimframe", kind: "choice",
      options: () => [
        { value: "", label: t("cursorVimrc") }, { value: "mode", label: t("cursorByMode") },
        { value: "block", label: t("cursorBlock") }, { value: "bar", label: t("cursorBar") },
        { value: "underline", label: t("cursorUnderline") },
      ],
      get: () => view().cursor || "",
      set: value => choose(value ? { ...view(), cursor: value } : without(view(), "cursor", "cursorBlink")),
      changed: () => !!view().cursor,
      reset: () => choose(without(view(), "cursor", "cursorBlink")) },
    { id: "cursorBlink", cat: "vimframe", kind: "flag",
      get: () => !!view().cursor && !!view().cursorBlink,
      set: on => choose({ ...view(), cursorBlink: on }),
      enabled: () => !!view().cursor,
      changed: () => !!view().cursorBlink,
      reset: () => choose(without(view(), "cursorBlink")) },
    { id: "cursorColor", cat: "vimframe", kind: "choice",
      options: () => [{ value: "", label: t("colorDefault") },
        ...colorNames.map(name => ({ value: name, label: t("color" + name[0].toUpperCase() + name.slice(1)) }))],
      get: () => view().cursorColor || "",
      set: value => choose(value ? { ...view(), cursorColor: value } : without(view(), "cursorColor")),
      changed: () => !!view().cursorColor,
      reset: () => choose(without(view(), "cursorColor")) },
    onFlag("neovimMouse", "neovimMouse"),
    onFlag("tagClick", "tagClick"),
    // Neovim only (the script takes the menu away once, at the start).
    restartChoice({ id: "rightMenu", kind: "choice",
      options: () => [{ value: "", label: t("rightMenuWindow") }, { value: "editor", label: t("rightMenuEditor") }],
      read: v => v.rightMenu || "",
      set: value => choose(value ? { ...view(), rightMenu: value } : without(view(), "rightMenu")),
      changed: () => !!view().rightMenu,
      reset: () => choose(without(view(), "rightMenu")) }),
    onFlag("explorerScrollbar", "explorerScrollbar"),
    // Font of the terminal. A list and, at its end, an own name. Applies at the
    // next start of VimFrame (app.js, terminalfont.js).
    restartChoice({ id: "fontFamily", kind: "font",
      options: () => [{ value: "", label: "Cascadia Mono" }, ...fontNames.map(name => ({ value: name, label: name })),
        { value: "monospace", label: t("fontSystem") }],
      read: v => v.fontFamily || "",
      set: name => choose(name ? { ...view(), fontFamily: name } : without(view(), "fontFamily")),
      changed: () => !!view().fontFamily,
      reset: () => choose(without(view(), "fontFamily")) }),
    numberChoice("fontSize", "fontSize", defaultSize, fontSizes, n => n + " px"),
    numberChoice("lineSpacing", "lineHeight", 1, leadings,
      n => n.toLocaleString(language() === "de" ? "de-CH" : "en", { minimumFractionDigits: 1 })),
    { id: "blockButtons", cat: "vimframe", kind: "flag",
      get: () => !!view().blockButtons,
      set: on => choose(on ? { ...view(), blockButtons: true } : without(view(), "blockButtons")),
      changed: () => !!view().blockButtons,
      reset: () => choose(without(view(), "blockButtons")) },

    // Vim or Neovim. The path below belongs to the one that is chosen here.
    { id: "editor", cat: "vim", kind: "choice",
      options: () => [{ value: "vim", label: "Vim" }, { value: "nvim", label: "Neovim" }],
      get: () => (editorInfo ? editorInfo.editor : "vim"),
      set: chooseEditor,
      changed: () => !!editorInfo && editorInfo.editor === "nvim",
      reset: () => chooseEditor("vim") },
    { id: "vimPath", cat: "vim", kind: "path",
      load: async () => {
        editorInfo = await vimPath.info();
        // The choice of the editor shows what is saved only now.
        refresh();
        return editorInfo;
      },
      set: vimPath.set, choose: vimPath.choose },
    vimFlag("lineNumbers", "number", ":set number"),
    vimFlag("relativeNumbers", "relativeNumber", ":set relativenumber"),
    vimFlag("cursorLine", "cursorLine", ":set cursorline"),
    vimFlag("wrapLines", "wrap", ":set wrap"),
    vimFlag("invisible", "invisible", ":set list"),
    { id: "indent", cat: "vim", kind: "choice", extra: true, hint: ":set shiftwidth",
      options: () => [2, 4, 8].map(width => ({ value: String(width), label: t("indentChars", width) })),
      get: () => String(vim().indent || ""),
      set: value => choose({ ...view(), indent: Number(value) }),
      changed: () => !!view().indent, reset: () => choose(without(view(), "indent")) },
    vimFlag("expandTab", "expandTab", ":set expandtab"),
    vimFlag("ignoreCase", "ignoreCase", ":set ignorecase"),
    vimFlag("smartCase", "smartCase", ":set smartcase"),
    vimFlag("hlSearch", "hlSearch", ":set hlsearch"),
    { id: "spellCheck", cat: "vim", kind: "choice", extra: true, hint: ":set spell",
      options: () => [{ value: "off", label: t("spellOff") }, { value: "en", label: t("spellEn") },
        { value: "de", label: t("spellDe") }],
      get: () => vim().spell || "off",
      set: value => choose({ ...view(), spell: value }),
      changed: () => view().spell !== undefined, reset: () => choose(without(view(), "spell")) },
    vimFlag("systemClipboard", "clipboard", ":set clipboard=unnamedplus",
      { enabled: () => !!vim().hasClipboard }),
  ];

  const categories = [["vimframe", "settingsVimframe"], ["vim", "settingsVim"]];
  // Titles and explanations are in i18n.js under the id and "d_" and the id.
  const titleOf = def => t(def.id === "cursorColor" ? "cursorColorTitle" : def.id);

  let rows = [];       // { def, root, update, haystack }
  let search = null;
  let list = null;
  let empty = null;
  let visible = false;

  // One setting: title, hint, button to take back, explanation and control.
  function build(def) {
    const root = element("div", "set");
    root.dataset.id = def.id;
    const head = element("div", "set-head");
    head.append(element("span", "set-title", titleOf(def)));
    if (def.hint) head.append(element("code", "set-hint", def.hint));
    const reset = element("button", "set-reset", t("settingsReset"));
    reset.type = "button";
    reset.hidden = true;
    reset.title = t("settingsResetTitle");
    head.append(reset);
    root.append(head);

    const description = t("d_" + def.id);
    let control;
    let update;
    // The path to Vim only: what Go reports, the last message, how to load and to reset.
    let info = null;
    let message = null;
    let load = null;
    let onReset = () => act(() => def.reset());
    if (def.kind === "flag") {
      const label = element("label", "set-flag");
      control = element("input");
      control.type = "checkbox";
      label.append(control, element("span", "", description));
      root.append(label);
      control.addEventListener("change", () => act(() => def.set(control.checked)));
      update = () => { control.checked = !!def.get(); };
    } else if (def.kind === "path") {
      // The path to Vim: a field, a button for the file dialog and a line that
      // says which Vim it is. It is checked and saved when the field is left or
      // Enter is pressed; Go says if it is no Vim.
      root.append(element("p", "set-desc", description));
      const line = element("div", "set-path");
      control = element("input");
      control.type = "text";
      control.spellcheck = false;
      const browse = element("button", "set-browse", t("browse"));
      browse.type = "button";
      line.append(control, browse);
      const status = element("p", "set-status");
      root.append(line, status);
      const commit = async value => {
        try {
          info = await def.set(value);
          control.value = info.saved;
          message = { text: info.saved ? t("vimPathSaved") : t("vimPathCleared"), error: false };
        } catch (err) {
          message = { text: String(err.message || err), error: true };
        }
        refresh();
      };
      control.addEventListener("change", () => commit(control.value));
      browse.addEventListener("click", () => run(async () => {
        const path = await def.choose();
        if (path) await commit(path);
      }));
      onReset = () => commit("");
      load = async () => {
        try { info = await def.load(); } catch (err) { message = { text: String(err.message || err), error: true }; }
        refresh();
      };
      update = () => {
        control.placeholder = info && info.path ? t("vimPathAuto", info.path) : t("vimPathNone");
        if (document.activeElement !== control) control.value = info ? info.saved : "";
        let text = "";
        if (message) text = message.text;
        else if (info && info.path) text = info.version || info.path;
        if (info && info.env && !(message && message.error)) text += (text ? " " : "") + t("vimPathEnv", info.path);
        status.textContent = text;
        status.classList.toggle("error", !!message && message.error);
      };
    } else if (def.kind === "font") {
      // A list of fonts, ending with "Custom ...": then a field for any name. A
      // name that is not in the list (also from the settings file) shows there.
      root.append(element("p", "set-desc", description));
      control = element("select");
      const custom = element("input", "set-custom");
      custom.type = "text";
      custom.spellcheck = false;
      custom.placeholder = t("fontCustomName");
      custom.hidden = true;
      root.append(control, custom);
      const own = "__own__";
      let ownMode = false; // "Custom ..." was chosen, the name follows
      control.addEventListener("change", () => {
        if (control.value === own) {
          ownMode = true;
          custom.hidden = false;
          custom.focus();
          return;
        }
        ownMode = false;
        act(() => def.set(control.value));
      });
      // The name is checked and saved when the field is left or Enter is pressed.
      custom.addEventListener("change", () => {
        const name = custom.value.trim();
        if (name && !validFont(name)) {
          run(async () => { throw new Error(t("fontInvalid")); });
          return;
        }
        ownMode = false;
        act(() => def.set(name));
      });
      let built = "";
      update = () => {
        const options = def.options();
        const value = def.get();
        const known = options.some(option => option.value === value);
        // Status comes with every move of the cursor: the list is built anew
        // only if it changed, so an open list stays open.
        const key = JSON.stringify(options);
        if (key !== built) {
          built = key;
          control.replaceChildren(...[...options, { value: own, label: t("fontCustom") }].map(option => {
            const el = element("option", "", option.label);
            el.value = option.value;
            return el;
          }));
        }
        const showOwn = ownMode || !known;
        control.value = showOwn ? own : value;
        custom.hidden = !showOwn;
        if (document.activeElement !== custom) custom.value = known ? "" : value;
      };
    } else {
      root.append(element("p", "set-desc", description));
      control = element("select");
      root.append(control);
      control.addEventListener("change", () => act(() => def.set(control.value)));
      if (def.load) load = () => run(def.load);
      let built = "";
      update = () => {
        const options = def.options();
        const key = JSON.stringify(options);
        if (key !== built) {
          built = key;
          const groups = new Map();
          const nodes = [];
          for (const option of options) {
            const el = element("option", "", option.label);
            el.value = option.value;
            if (!option.group) {
              nodes.push(el);
              continue;
            }
            if (!groups.has(option.group)) {
              const group = element("optgroup");
              group.label = option.group;
              groups.set(option.group, group);
              nodes.push(group);
            }
            groups.get(option.group).append(el);
          }
          control.replaceChildren(...nodes);
        }
        const value = def.get();
        // A value that is not in the list (a language of the spell check that
        // vimrc set, for example): shown as it is.
        for (const extra of control.querySelectorAll("option[data-extra]")) extra.remove();
        if (def.extra && value && !options.some(option => option.value === value)) {
          const el = element("option", "", value);
          el.value = value;
          el.dataset.extra = "1";
          control.append(el);
        }
        control.value = value;
      };
    }
    reset.addEventListener("click", () => onReset());

    // In red, as long as the value differs from the one at the start.
    let note = null;
    if (def.restart) {
      note = element("p", "set-status error");
      root.append(note);
    }

    const refresh = () => {
      update();
      if (note) note.textContent = def.get() !== def.startValue() ? t("restartNote") : "";
      control.disabled = def.enabled ? !def.enabled() : false;
      const changed = def.kind === "path" ? !!(info && info.saved) : def.changed ? def.changed() : false;
      root.classList.toggle("changed", changed);
      reset.hidden = !changed;
    };
    return { def, root, refresh, load: () => load && load(), haystack: [titleOf(def), description, def.hint || ""].join(" ").toLowerCase() };
  }
  // A change: run it, then show the values.
  const act = action => run(async () => { await action(); refresh(); });

  function filter() {
    const words = search.value.toLowerCase().split(/\s+/).filter(Boolean);
    let shown = 0;
    for (const row of rows) {
      row.root.hidden = !words.every(word => row.haystack.includes(word));
      if (!row.root.hidden) shown++;
    }
    for (const head of list.querySelectorAll(".settings-cat")) {
      head.hidden = !rows.some(row => row.def.cat === head.dataset.cat && !row.root.hidden);
    }
    empty.hidden = shown > 0;
  }

  // The page is built anew, also after a change of the language.
  function rebuild() {
    const before = search ? search.value : "";
    const top = element("div", "settings-top");
    search = element("input");
    search.type = "search";
    search.placeholder = t("settingsSearch");
    search.setAttribute("aria-label", t("settingsSearch"));
    search.addEventListener("input", filter);
    const vimrc = element("button", "settings-vimrc", t("openVimrc"));
    vimrc.type = "button";
    vimrc.addEventListener("click", () => run(openVimrc));
    top.append(search, vimrc);

    rows = definitions().map(build);
    list = element("div", "settings-list");
    const inner = element("div", "settings-inner");
    const nav = element("nav", "settings-nav");
    for (const [cat, title] of categories) {
      const head = element("h2", "settings-cat", t(title));
      head.dataset.cat = cat;
      inner.append(head, ...rows.filter(row => row.def.cat === cat).map(row => row.root));
      const button = element("button", "", t(title));
      button.type = "button";
      button.addEventListener("click", () => head.scrollIntoView({ block: "start" }));
      nav.append(button);
    }
    empty = element("p", "settings-empty", t("settingsNoResults"));
    empty.hidden = true;
    inner.append(empty);
    list.append(inner);
    const body = element("div", "settings-body");
    body.append(nav, list);
    panel.replaceChildren(top, body);
    panel.setAttribute("aria-label", t("menuSettings"));
    search.value = before;
    refresh();
    filter();
    if (visible) for (const row of rows) row.load();
  }

  // Shows the current values; cheap, so it can run with every status of Vim.
  function refresh() {
    if (!visible) return;
    for (const row of rows) row.refresh();
  }

  panel.addEventListener("keydown", e => {
    if (e.key === "Escape") {
      e.preventDefault();
      hide();
    }
  });

  function show() {
    if (visible) return;
    visible = true;
    panel.hidden = false;
    refresh();
    for (const row of rows) row.load();
    onChange(true);
  }
  function hide() {
    if (!visible) return;
    visible = false;
    panel.hidden = true;
    onChange(false);
  }

  rebuild();
  return {
    show, hide, refresh, rebuild,
    visible: () => visible,
    focus: () => search.focus(),
  };
}
