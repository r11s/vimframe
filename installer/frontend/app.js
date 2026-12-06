// app.js: the page of the installer. It asks the Go side (service.go) what is
// there, shows it, and calls Install or Remove. All text is in the table "texts",
// in German and English; the language is the one of the system.

import { Call } from "/wails/runtime.js";

const service = "main.InstallerService.";
const call = (method, ...args) => Call.ByName(service + method, ...args);

const german = (navigator.language || "en").toLowerCase().startsWith("de");

const texts = {
  de: {
    title: "VimFrame installieren",
    titleInstalled: "VimFrame ist installiert",
    intro: "Das Programm wird nur für dich eingerichtet, es braucht keine Administratorrechte.",
    introInstalled: "Du kannst es aktualisieren oder wieder entfernen.",
    program: "Programm",
    folder: "Zielordner",
    desktop: "Verknüpfung auf dem Desktop anlegen",
    notFound: "{name} liegt nicht neben dem Installer.",
    choose: "Auswählen …",
    change: "Ändern …",
    browse: "Durchsuchen …",
    install: "Installieren",
    update: "Aktualisieren",
    remove: "Entfernen",
    close: "Schliessen",
    cancel: "Abbrechen",
    back: "Zurück",
    start: "VimFrame starten",
    askRemove: "VimFrame wirklich entfernen?",
    askRemoveNote: "Das Programm, der Menüeintrag und die Verknüpfungen werden gelöscht. Deine Einstellungen und Sitzungen bleiben erhalten.",
    working: "Einen Moment …",
    doneInstall: "VimFrame ist installiert.",
    doneRemove: "VimFrame ist entfernt.",
    failed: "Das hat nicht geklappt:",
    tryAgain: "Ist VimFrame noch geöffnet? Schliesse es und versuche es noch einmal.",
    again: "Nochmals versuchen",
    steps: {
      copied: "Programm kopiert: {path}",
      alreadyThere: "Das Programm steht schon dort: {path}",
      menu: "Eintrag im Menü: {path}",
      desktop: "Verknüpfung auf dem Desktop: {path}",
      removedProgram: "Programm entfernt: {path}",
      removedMenu: "Eintrag im Menü entfernt: {path}",
      removedIcon: "Icon entfernt: {path}",
      removedDesktop: "Verknüpfung entfernt: {path}",
    },
  },
  en: {
    title: "Install VimFrame",
    titleInstalled: "VimFrame is installed",
    intro: "The program is set up for you only. No administrator is needed.",
    introInstalled: "You can update it or remove it again.",
    program: "Program",
    folder: "Folder",
    desktop: "Make a shortcut on the desktop",
    notFound: "{name} is not next to the installer.",
    choose: "Choose …",
    change: "Change …",
    browse: "Browse …",
    install: "Install",
    update: "Update",
    remove: "Remove",
    close: "Close",
    cancel: "Cancel",
    back: "Back",
    start: "Start VimFrame",
    askRemove: "Really remove VimFrame?",
    askRemoveNote: "The program, the entry in the menu and the shortcuts are deleted. Your settings and sessions stay.",
    working: "One moment …",
    doneInstall: "VimFrame is installed.",
    doneRemove: "VimFrame is removed.",
    failed: "That did not work:",
    tryAgain: "Is VimFrame still open? Close it and try again.",
    again: "Try again",
    steps: {
      copied: "Program copied: {path}",
      alreadyThere: "The program is there already: {path}",
      menu: "Entry in the menu: {path}",
      desktop: "Shortcut on the desktop: {path}",
      removedProgram: "Program removed: {path}",
      removedMenu: "Entry in the menu removed: {path}",
      removedIcon: "Icon removed: {path}",
      removedDesktop: "Shortcut removed: {path}",
    },
  },
}[german ? "de" : "en"];
document.documentElement.lang = german ? "de" : "en";

const fill = (text, values) => text.replace(/\{(\w+)\}/g, (_, key) => values[key] ?? "");

// The state of the page: what Info said, and what the user chose.
const state = { info: null, source: "", folder: "", desktop: false };

const page = document.getElementById("page");

// el makes an element: el("button", { class: "primary", onclick: f }, "text").
function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [name, value] of Object.entries(attrs)) {
    if (name.startsWith("on")) node.addEventListener(name.slice(2), value);
    else if (name === "class") node.className = value;
    else if (value === true) node.setAttribute(name, "");
    else if (value !== false && value != null) node.setAttribute(name, value);
  }
  for (const child of children.flat()) node.append(child);
  return node;
}

function show(...nodes) {
  page.replaceChildren(...nodes);
  const first = page.querySelector("button.primary") || page.querySelector("button");
  if (first) first.focus();
}

const header = (title, intro) => el("header", {},
  el("img", { src: "vimframe.png", alt: "" }),
  el("div", {}, el("h1", {}, title), el("p", {}, intro)));

// --- The first page: what to install and where ---

function form() {
  const { info } = state;
  const installed = !!info.installed;
  const ready = !!state.source;

  const programText = ready
    ? el("span", { class: "path" }, state.source)
    : el("span", { class: "path missing" }, fill(texts.notFound, { name: info.programName }));
  const chooseProgram = el("button", { onclick: async () => {
    const path = await call("ChooseProgram", state.source || "").catch(() => "");
    if (path) { state.source = path; form(); }
  } }, ready ? texts.change : texts.choose);

  const folderText = el("span", { class: "path" }, state.folder);
  const chooseFolder = el("button", { onclick: async () => {
    const path = await call("ChooseFolder", state.folder).catch(() => "");
    if (path) { state.folder = path; form(); }
  } }, texts.browse);

  const desktop = el("input", { type: "checkbox", id: "desktop", checked: state.desktop,
    onchange: event => { state.desktop = event.target.checked; } });

  const actions = el("div", { class: "actions" });
  if (installed) {
    actions.append(el("button", { class: "danger left", onclick: askRemove }, texts.remove));
  }
  actions.append(
    el("button", { onclick: () => call("Quit") }, texts.cancel),
    el("button", { class: "primary", disabled: !ready, onclick: install }, installed ? texts.update : texts.install));

  show(
    header(installed ? texts.titleInstalled : texts.title, installed ? texts.introInstalled : texts.intro),
    el("section", { class: "row" }, el("h2", {}, texts.program), el("div", { class: "field" }, programText, chooseProgram)),
    el("section", { class: "row" }, el("h2", {}, texts.folder), el("div", { class: "field" }, folderText, chooseFolder)),
    el("section", { class: "row" }, el("label", { class: "check" }, desktop, el("span", {}, texts.desktop))),
    actions);
}

// --- Working and the result ---

async function run(work) {
  show(el("p", { class: "busy" }, texts.working));
  try {
    return await work();
  } catch (err) {
    return { ok: false, steps: [], error: String(err && err.message ? err.message : err) };
  }
}

async function install() {
  const result = await run(() => call("Install", state.source, state.folder, state.desktop));
  report(result, texts.doneInstall, true);
}

async function remove() {
  const result = await run(() => call("Remove"));
  report(result, texts.doneRemove, false);
}

// report shows the steps that were done, and the error, if there was one.
function report(result, doneText, launchable) {
  const steps = (result.steps || []).map(step =>
    el("li", {}, fill(texts.steps[step.key] || step.key, { path: step.path || "" })));
  const body = [el("section", { class: "row" }, steps.length ? el("ul", { class: "steps" }, steps) : "")];
  const actions = el("div", { class: "actions" });
  if (result.ok) {
    if (launchable) {
      actions.append(el("button", { onclick: () => call("Launch", result.target).then(() => call("Quit")).catch(showError) }, texts.start));
    }
    actions.append(el("button", { class: "primary", onclick: () => call("Quit") }, texts.close));
    show(header(doneText, ""), ...body, actions);
    return;
  }
  body.push(el("p", { class: "error" }, texts.failed + " " + result.error), el("p", { class: "hint" }, texts.tryAgain));
  actions.append(
    el("button", { onclick: () => call("Quit") }, texts.close),
    el("button", { class: "primary", onclick: start }, texts.again));
  show(header(texts.failed, ""), ...body, actions);
}

function showError(err) {
  report({ ok: false, steps: [], error: String(err && err.message ? err.message : err) }, "", false);
}

function askRemove() {
  show(
    header(texts.askRemove, texts.askRemoveNote),
    el("div", { class: "actions" },
      el("button", { class: "primary", onclick: form }, texts.back),
      el("button", { class: "danger", onclick: remove }, texts.remove)));
}

// --- Start ---

async function start() {
  show(el("p", { class: "busy" }, texts.working));
  try {
    const info = await call("Info");
    state.info = info;
    state.source = info.source;
    state.folder = info.folder;
    state.desktop = !!info.desktop;
    form();
  } catch (err) {
    showError(err);
  }
}

start();
