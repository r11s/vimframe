// Nur diese Datei kennt Wails.
import { Call, Events, Window } from "/wails/runtime.js";

const service = "main.TerminalService.";

// Eingaben nacheinander senden, damit die Reihenfolge stimmt.
let chain = Promise.resolve();
function queue(method, ...args) {
  chain = chain
    .then(() => Call.ByName(service + method, ...args))
    .catch(err => console.error(err));
}

export const start = (cols, rows) => Call.ByName(service + "Start", cols, rows);
export const write = data => queue("Write", data);
export const resize = (cols, rows) => queue("Resize", cols, rows);
export const version = () => Call.ByName(service + "Version");
export const quit = () => Call.ByName(service + "Quit");
export const onOutput = fn => Events.On("vim:data", event => fn(event.data));

const files = "main.FileService.";
export const chooseFolder = () => Call.ByName(files + "ChooseFolder");
// Wechsel zu einem anderen Ordner, nachdem Vim alle Dateien geschlossen hat
export const onFolder = fn => Events.On("vim:folder", event => fn(event.data));
export const listFolder = dir => Call.ByName(files + "List", dir);
export const openFile = path => Call.ByName(files + "Open", path);
export const newFile = () => Call.ByName(files + "New");
export const openDialog = () => Call.ByName(files + "OpenDialog");
export const save = () => Call.ByName(files + "Save");
export const saveAs = () => Call.ByName(files + "SaveAs");
export const onWritten = fn => Events.On("vim:written", () => fn());
export const onError = fn => Events.On("vim:error", event => fn(event.data));
export const onActiveFile = fn => Events.On("vim:file", event => fn(event.data));

// Fenster (für die eigene Titelleiste)
export const minimise = () => Window.Minimise();
export const toggleMaximise = () => Window.ToggleMaximise();
export const isMaximised = () => Window.IsMaximised();
export const closeWindow = () => Window.Close(); // fragt wie das X zuerst Vim
export const onTitle = fn => Events.On("vim:title", event => fn(event.data));

// Tabs: die in Vim offenen Dateien
export const onBuffers = fn => Events.On("vim:buffers", event => fn(event.data));
export const showBuffer = nr => Call.ByName(files + "ShowBuffer", nr);
export const closeBuffer = nr => Call.ByName(files + "CloseBuffer", nr);

// Farbschema ("" heisst: wie in der vimrc), theme: "light" oder "dark"
export const setColors = (name, theme) => Call.ByName(service + "SetColors", name, theme);
export const onColors = fn => Events.On("vim:colors", event => fn(event.data));

// Markdown-Vorschau
export const setPreview = on => Call.ByName(service + "SetPreview", on);
export const onPreview = fn => Events.On("vim:preview", event => fn(event.data));
const preview = "main.PreviewService.";
// restored: beim Start, die Tastatur bleibt bei Vim
export const openPreviewWindow = (restored = false) => Call.ByName(preview + "OpenWindow", restored);
export const closePreviewWindow = () => Call.ByName(preview + "CloseWindow");
// Schliesst das Fenster, Vim schickt aber weiter: ins Hauptfenster wechseln.
export const dockPreviewWindow = () => Call.ByName(preview + "Dock");
export const onPreviewClosed = fn => Events.On("vim:previewclosed", () => fn());
// Wer eben zuzuhören begann: Vim schickt den Text noch einmal.
export const previewReady = () => Call.ByName(preview + "Ready");
export const focusEditor = () => Call.ByName(preview + "FocusEditor");

// Sprache: gemerkte ("" ohne Wahl), aktuelle, setzen und aus dem Menü wählen
export const savedLanguage = () => Call.ByName(service + "SavedLanguage");
export const currentLanguage = () => Call.ByName(service + "Language");
export const useLanguage = lang => Call.ByName(service + "UseLanguage", lang);
export const chooseLanguage = lang => Call.ByName(service + "ChooseLanguage", lang);
export const onLanguage = fn => Events.On("vim:language", event => fn(event.data));

// Letzter Stand: beim Start herstellen, danach melden, was sichtbar ist
const session = "main.SessionService.";
export const restore = () => Call.ByName(session + "Restore");
export const setLayout = (explorer, statusBar) => Call.ByName(session + "SetLayout", explorer, statusBar);
// layout: { open, place, width, height }
export const setPreviewLayout = layout => Call.ByName(session + "SetPreviewLayout", layout);

// Statusleiste
export const onStatus = fn => Events.On("vim:status", event => fn(event.data));
