// hex.js: displays a file as hex and ASCII, for the reading view, one section
// at a time:
//
//   00000000  25 50 44 46 2d 31 2e 37  0a 25 e2 e3 cf d3 0a 31  |%PDF-1.7.%.....1|
//
// Bytes that are no plain ASCII character are colored, so that hidden characters
// stand out: class "lo" for control characters (a line feed is normal text and
// stays plain), class "hi" for bytes from 80 on (umlauts, BOM, no-break space).
import { language, t } from "./i18n.js";

// Bytes per section, as sectionSize in hex.go.
const section = 65536;

const pairs = Array.from({ length: 256 }, (_, i) => i.toString(16).padStart(2, "0"));
const escaped = { "<": "&lt;", ">": "&gt;", "&": "&amp;" };

// The color class of a byte, "" for plain text.
const kindOfByte = byte => byte >= 0x80 ? "hi" : (byte < 32 && byte !== 10) || byte === 127 ? "lo" : "";

// The lines (as HTML, only digits and escaped characters) for bytes that start
// at offset. width: digits of the address.
function lines(bytes, offset, width) {
  const out = [];
  for (let start = 0; start < bytes.length; start += 16) {
    let hex = "";
    let text = "";
    for (let i = 0; i < 16; i++) {
      if (i === 8) hex += " ";
      const byte = bytes[start + i];
      if (byte === undefined) {
        hex += "   ";
        continue;
      }
      const kind = kindOfByte(byte);
      const char = byte >= 32 && byte < 127 ? String.fromCharCode(byte) : ".";
      hex += kind ? `<b class="${kind}">${pairs[byte]}</b> ` : pairs[byte] + " ";
      text += kind ? `<b class="${kind}">.</b>` : escaped[char] || char;
    }
    out.push(`${(offset + start).toString(16).padStart(width, "0")}  ${hex} |${text}|`);
  }
  return out.join("\n");
}

// A size in words people read: "11,5 MB".
function sizeText(bytes) {
  const units = ["B", "KB", "MB", "GB", "TB"];
  let unit = 0;
  while (bytes >= 1024 && unit < units.length - 1) {
    bytes /= 1024;
    unit++;
  }
  return `${bytes.toLocaleString(language(), { maximumFractionDigits: 1 })} ${units[unit]}`;
}

// createHex shows a file in box, which holds the bar with the buttons and a
// <pre>. go(offset) is called to show another section.
export function createHex(box, { go }) {
  const info = box.querySelector(".hex-info");
  const nav = box.querySelector(".hex-nav");
  const position = box.querySelector(".hex-position");
  const pre = box.querySelector("pre");
  const buttons = [...nav.querySelectorAll("button")];
  let file = null; // { offset, size }

  const last = () => Math.max(0, Math.ceil(file.size / section) - 1);

  function label() {
    info.textContent = !file ? "" : t(file.binary ? "binaryFile" : "textFile", sizeText(file.size))
      + (file.modified ? " · " + t("unsavedHex") : "");
    nav.hidden = !file || last() === 0;
    if (nav.hidden) return;
    const at = file.offset / section;
    position.textContent = t("section", at + 1, last() + 1);
    for (const button of buttons) {
      const back = button.dataset.go === "first" || button.dataset.go === "previous";
      button.disabled = back ? at === 0 : at === last();
    }
  }

  // The buttons take no keyboard: it stays with the reading view.
  nav.addEventListener("mousedown", e => e.preventDefault());
  nav.addEventListener("click", e => {
    const name = e.target.closest("button")?.dataset.go;
    if (!name || !file) return;
    const at = file.offset / section;
    const to = { first: 0, previous: at - 1, next: at + 1, last: last() }[name];
    go(to * section);
  });

  return {
    // next: { offset, size, data } with data as Base64. binary: the file is no
    // text, modified: Vim has changes that are not saved.
    show(next, { binary, modified }) {
      file = { ...next, binary, modified };
      const bytes = Uint8Array.from(atob(next.data || ""), c => c.charCodeAt(0));
      const width = Math.max(8, next.size.toString(16).length);
      pre.innerHTML = lines(bytes, next.offset, width);
      label();
    },
    clear() {
      file = null;
      pre.textContent = "";
      label();
    },
    // Ctrl+A: the lines, not the rest of the window.
    selectAll() {
      window.getSelection().selectAllChildren(pre);
    },
    // Label anew after a change of language.
    redraw: label,
  };
}
