// Nur diese Datei kennt Wails.
import { Call, Events } from "/wails/runtime.js";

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
export const onOutput = fn => Events.On("vim:data", event => fn(event.data));
