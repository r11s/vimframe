// backend.js: the only file that knows Wails. All calls to the Go program and
// all events from it go through here.
//
// Two kinds of functions:
//   - Call.ByName("main.Type.Method", ...) calls a public method of a Go
//     service and returns a Promise with the result.
//   - Events.On("vim:...", fn) calls fn whenever Go sends that event. The names
//     starting with "on" are of this kind.

import { Call, Events, Window } from "/wails/runtime.js";

// Names of the Go services, as "package.Type.".
const service = "main.TerminalService.";

// Send input one after the other, so the order is right.
let chain = Promise.resolve();
// queue calls a method after the calls queued before it have finished.
function queue(method, ...args) {
  chain = chain
    .then(() => Call.ByName(service + method, ...args))
    .catch(err => console.error(err));
}

// --- Vim and its terminal (terminal.go) ---
//
// Starts Vim with the size in characters.
export const start = (cols, rows) => Call.ByName(service + "Start", cols, rows);
// Sends keyboard input to Vim.
export const write = data => queue("Write", data);
// Reports a new size.
export const resize = (cols, rows) => queue("Resize", cols, rows);
// The version number of vimframe (version.go).
export const version = () => Call.ByName(service + "Version");
// Menu "Quit": Vim asks about changes first.
export const quit = () => Call.ByName(service + "Quit");
// Vim's screen output, Base64.
export const onOutput = fn => Events.On("vim:data", event => fn(event.data));

// --- Files and folder (fileservice.go) ---
const files = "main.FileService.";
// Shows the folder dialog.
export const chooseFolder = () => Call.ByName(files + "ChooseFolder");
// Change to another folder, after Vim has closed all files.
export const onFolder = fn => Events.On("vim:folder", event => fn(event.data));
// The entries of a folder, for the tree.
export const listFolder = dir => Call.ByName(files + "List", dir);
// Opens a file of the folder in Vim.
export const openFile = path => Call.ByName(files + "Open", path);
// A new, empty file.
export const newFile = () => Call.ByName(files + "New");
// Lets the user choose a file and opens it.
export const openDialog = () => Call.ByName(files + "OpenDialog");
// Saves the active file.
export const save = () => Call.ByName(files + "Save");
// Saves under a new name.
export const saveAs = () => Call.ByName(files + "SaveAs");
// Vim has saved under a new name: the tree may have changed.
export const onWritten = fn => Events.On("vim:written", () => fn());
// An error that no waiting call can report.
export const onError = fn => Events.On("vim:error", event => fn(event.data));
// The active file, relative to the folder.
export const onActiveFile = fn => Events.On("vim:file", event => fn(event.data));

// --- Window (for the own title bar) ---
//
// These use the window functions of Wails directly.
export const minimise = () => Window.Minimise();
// Maximise or restore.
export const toggleMaximise = () => Window.ToggleMaximise();
// Is the window maximised?
export const isMaximised = () => Window.IsMaximised();
export const closeWindow = () => Window.Close(); // like the X, asks Vim first
// The new window title (main.go).
export const onTitle = fn => Events.On("vim:title", event => fn(event.data));

// --- Tabs: the files open in Vim ---
//
// The list of open files has changed.
export const onBuffers = fn => Events.On("vim:buffers", event => fn(event.data));
// Click on a tab.
export const showBuffer = nr => Call.ByName(files + "ShowBuffer", nr);
// The × on a tab.
export const closeBuffer = nr => Call.ByName(files + "CloseBuffer", nr);

// --- Reading view (reading.go) ---
//
// Asks Vim for the text of a file.
export const read = nr => Call.ByName(files + "ReadBuffer", nr);
// The text from Vim.
export const onReading = fn => Events.On("vim:reading", event => fn(event.data));
// Puts Vim's cursor into a line of a file.
export const goToLine = (nr, line) => Call.ByName(files + "GoToLine", nr, line);
// A command that may ask a question starts or has ended: { busy, failed }
export const onBusy = fn => Events.On("vim:busy", event => fn(event.data));

// --- Color schemes (colors.go) ---
//
// name "" means: as in the vimrc. theme: "light" or "dark".
export const setColors = (name, theme) => Call.ByName(service + "SetColors", name, theme);
// The lists of schemes and the choice.
export const onColors = fn => Events.On("vim:colors", event => fn(event.data));

// --- Markdown preview (preview.go, previewwindow.go) ---
//
// Tells Vim whether to send the text.
export const setPreview = on => Call.ByName(service + "SetPreview", on);
// The text from Vim.
export const onPreview = fn => Events.On("vim:preview", event => fn(event.data));
// The separate preview window.
const preview = "main.PreviewService.";
// restored: at the start, the keyboard stays with Vim.
export const openPreviewWindow = (restored = false) => Call.ByName(preview + "OpenWindow", restored);
// Closes the window and stops Vim sending.
export const closePreviewWindow = () => Call.ByName(preview + "CloseWindow");
// Closes the window, but Vim keeps sending: move into the main window.
export const dockPreviewWindow = () => Call.ByName(preview + "Dock");
// The user has closed the window.
export const onPreviewClosed = fn => Events.On("vim:previewclosed", () => fn());
// Whoever has just started to listen: Vim sends the text again.
export const previewReady = () => Call.ByName(preview + "Ready");
// Gives the keyboard back to Vim.
export const focusEditor = () => Call.ByName(preview + "FocusEditor");

// --- Language (language.go) ---
//
// The saved language, "" without a choice.
export const savedLanguage = () => Call.ByName(service + "SavedLanguage");
// The language in use.
export const currentLanguage = () => Call.ByName(service + "Language");
// Sets the language without saving it.
export const useLanguage = lang => Call.ByName(service + "UseLanguage", lang);
// Choice from the menu: set and save.
export const chooseLanguage = lang => Call.ByName(service + "ChooseLanguage", lang);
// The language has been set.
export const onLanguage = fn => Events.On("vim:language", event => fn(event.data));

// --- Last session (session.go) ---
//
// Restore at the start, afterwards report what is visible.
const session = "main.SessionService.";
// Restores window and folder, returns what shall be visible.
export const restore = () => Call.ByName(session + "Restore");
// Explorer and status bar visible or not.
export const setLayout = (explorer, statusBar) => Call.ByName(session + "SetLayout", explorer, statusBar);
// layout: { open, place, width, height }
export const setPreviewLayout = layout => Call.ByName(session + "SetPreviewLayout", layout);

// --- Status bar ---
//
// Cursor, encoding, file type and colors of the active window.
export const onStatus = fn => Events.On("vim:status", event => fn(event.data));
