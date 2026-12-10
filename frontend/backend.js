// backend.js: the only file that knows Wails. All calls to the Go program and
// all events from it go through here.
//
// Two kinds of functions:
//   - Call.ByName("main.Type.Method", ...) calls a public method of a Go
//     service and returns a Promise with the result.
//   - Events.On("vim:...", fn) calls fn whenever Go sends that event. The names
//     starting with "on" are of this kind.

import { Call, Clipboard, Events, Window } from "/wails/runtime.js";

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
// The version number of VimFrame (version.go).
export const version = () => Call.ByName(service + "Version");
// Menu "Quit": Vim asks about changes first.
export const quit = () => Call.ByName(service + "Quit");
// Vim's screen output, Base64.
export const onOutput = fn => Events.On("vim:data", event => fn(event.data));

// --- Files and folder (fileservice.go) ---
const files = "main.FileService.";
// Shows the folder dialog.
export const chooseFolder = () => Call.ByName(files + "ChooseFolder");
// Closes the folder.
export const closeFolder = () => Call.ByName(files + "CloseFolder");
// The folders opened last (recent.go), and opening one of them.
export const recentFolders = () => Call.ByName(files + "Recent");
export const openRecent = path => Call.ByName(files + "OpenRecent", path);
export const clearRecent = () => Call.ByName(files + "ClearRecent");
// Change to another folder or to none, after Vim has closed all files.
export const onFolder = fn => Events.On("vim:folder", event => fn(event.data));
// The entries of a folder, for the tree.
export const listFolder = dir => Call.ByName(files + "List", dir);
// Opens a file of the folder in Vim.
export const openFile = path => Call.ByName(files + "Open", path);
// A new, empty file.
export const newFile = () => Call.ByName(files + "New");
// Creates a folder in a folder of the opened folder ("": in that itself).
export const newFolder = (dir, name) => Call.ByName(files + "NewFolder", dir, name);
// Creates an empty file there and opens it.
export const newFileIn = (dir, name) => Call.ByName(files + "NewFile", dir, name);
// Gives an entry of the tree a new name (a name, not a path).
export const rename = (path, name) => Call.ByName(files + "Rename", path, name);
// "trash" or "forever": whether Delete can use the trash of the system here.
export const deleteMode = () => Call.ByName(files + "DeleteMode");
// Deletes an entry: to the trash, or for good (forever).
export const deleteEntry = (path, forever) => Call.ByName(files + "Delete", path, forever);
// The full path of an entry of the tree ("": the opened folder).
export const fullPath = path => Call.ByName(files + "FullPath", path);
// Shows an entry of the tree in the file manager.
export const reveal = path => Call.ByName(files + "Reveal", path);
// "windows", "darwin" or "linux".
export const platform = () => Call.ByName(files + "Platform");
// Lets the user choose a file and opens it.
export const openDialog = () => Call.ByName(files + "OpenDialog");
// Saves the active file.
export const save = () => Call.ByName(files + "Save");
// An entry of the menu Edit for Vim: undo, redo, cut, copy, paste, delete, all.
export const edit = what => Call.ByName(files + "Edit", what);
// The macOS menu bar has chosen an entry of the menu Edit.
// Opens the vimrc of Vim in a tab.
export const openVimrc = () => Call.ByName(files + "OpenVimrc");
// The path to Vim (settings page): what starts, checks and saves a path, the file
// dialog for it.
export const vimInfo = () => Call.ByName(service + "VimInfo");
export const setVimPath = path => Call.ByName(service + "SetVimPath", path);
export const setEditor = editor => Call.ByName(service + "SetEditor", editor);
export const chooseVim = () => Call.ByName(files + "ChooseVim");
// Saves under a new name.
export const saveAs = () => Call.ByName(files + "SaveAs");
// The macOS menu bar asks for the dialog "About VimFrame".
export const onAbout = fn => Events.On("vim:about", () => fn());
// Vim has saved under a new name: the tree may have changed.
export const onWritten = fn => Events.On("vim:written", () => fn());
// An error that no waiting call can report.
export const onError = fn => Events.On("vim:error", event => fn(event.data));
// The active file, relative to the folder.
export const onActiveFile = fn => Events.On("vim:file", event => fn(event.data));

// --- Clipboard ---
//
// Puts text on the clipboard (for the HTML view).
export const copy = text => Clipboard.SetText(text);
// The text on the clipboard.
export const paste = () => Clipboard.Text();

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
// "Close Others" in the menu of a tab: all files but this one.
export const closeOtherBuffers = nr => Call.ByName(files + "CloseOtherBuffers", nr);

// --- Reading view (reading.go) ---
//
// An image file that is open in Vim (image.go).
export const imageFile = path => Call.ByName(files + "ImageFile", path);
// A part of a binary file that is open in Vim (hex.go).
export const fileSection = (path, offset) => Call.ByName(files + "FileSection", path, offset);
// A file an HTML page refers to (page.go).
export const pageResource = (doc, base, ref) => Call.ByName(files + "PageResource", doc, base, ref);
// Asks Vim for the text of a file.
export const read = nr => Call.ByName(files + "ReadBuffer", nr);
// The text from Vim.
export const onReading = fn => Events.On("vim:reading", event => fn(event.data));
// Puts Vim's cursor into a line of a file.
export const goToLine = (nr, line) => Call.ByName(files + "GoToLine", nr, line);
// A command that may ask a question starts or has ended: { busy, failed }
export const onBusy = fn => Events.On("vim:busy", event => fn(event.data));
// The right mouse button wants a menu: { selecting }, Vim has a selection.
export const onPopup = fn => Events.On("vim:popup", event => fn(event.data));

// --- Color schemes (colors.go) ---
//
// name "" means: as in the vimrc. theme: "light" or "dark".
export const setColors = (name, theme) => Call.ByName(service + "SetColors", name, theme);
// The lists of schemes and the choice.
export const onColors = fn => Events.On("vim:colors", event => fn(event.data));

// --- Line numbers and cursor (view.go) ---
//
// The own choice, {} means: as in the vimrc.
export const savedView = () => Call.ByName(service + "SavedView");
// Saves the choice and applies it in Vim.
export const setView = view => Call.ByName(service + "SetView", view);

// --- Language (language.go) ---
//
// The saved language, "" without a choice.
export const savedLanguage = () => Call.ByName(service + "SavedLanguage");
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

// --- Vim help in the browser (helpservice.go) ---
//
// Starts the help server if needed and opens the help in the system browser.
export const openHelp = () => Call.ByName("main.HelpService.Open");
// The language of the help texts (settings page): { choice, options } with the
// translations that Vim has, and saving a choice ("auto", "en" or a code).
export const helpLanguage = () => Call.ByName("main.HelpService.HelpLanguage");
export const setHelpLanguage = code => Call.ByName("main.HelpService.SetHelpLanguage", code);

// Opens the website of VimFrame in the system browser, in the given language
// ("en" or "de").
export const openWebsite = lang => Call.ByName("main.HelpService.OpenWebsite", lang);

// --- Web server for the files of one folder (webservice.go) ---
//
// Shows the file (full path) in the browser, at its address on the web server,
// and starts the server if needed. The answer is { started, root, folder }.
export const openInBrowser = file => Call.ByName("main.WebService.OpenInBrowser", file);
// Vim turns the active file into an HTML page (with its colors); it opens in the browser.
export const showAsHtml = () => Call.ByName("main.WebService.ShowAsHtml");
export const openManual = lang => Call.ByName("main.WebService.OpenManual", lang);

// --- Status bar ---
//
// Cursor, encoding, file type and colors of the active window.
export const onStatus = fn => Events.On("vim:status", event => fn(event.data));
