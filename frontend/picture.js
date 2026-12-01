// picture.js: displays an image, for the reading view: fitted into the panel,
// never enlarged, with its size in pixels below. An <img> runs no script and
// loads nothing, also for an SVG drawing.
import { t } from "./i18n.js";

// The size an SVG drawing states, [width, height], null if it states none. Then
// it has no size of its own and fills the panel.
export function svgSize(text) {
  const root = new DOMParser().parseFromString(text, "image/svg+xml").documentElement;
  const size = ["width", "height"].map(name =>
    /^\s*(\d+(\.\d+)?)(px)?\s*$/.exec(root.getAttribute(name) || "")?.[1]);
  return size.every(Boolean) ? size.map(Number) : null;
}

// createPicture shows images in box, which holds an <img> and a <p> below.
export function createPicture(box) {
  const img = box.querySelector("img");
  const caption = box.querySelector("p");
  let size = null;  // [width, height] in pixels
  let done = null;  // answers the latest call of show

  const label = () => { caption.textContent = size ? t("pixels", ...size) : ""; };
  function finish(ok) {
    const answer = done;
    done = null;
    answer?.(ok);
  }
  img.addEventListener("load", () => finish(true));
  img.addEventListener("error", () => finish(false));

  function clear() {
    finish(false);
    img.removeAttribute("src");
    img.alt = "";
    size = null;
    label();
  }

  return {
    clear,
    // src is the address with the content, name the file. drawing: for SVG,
    // { size } as from svgSize; otherwise the image knows its size. Resolves
    // with false if it cannot be displayed.
    show(src, name, drawing) {
      clear();
      img.classList.toggle("fill", !!drawing && !drawing.size);
      img.alt = name;
      return new Promise(resolve => {
        done = ok => {
          if (ok) {
            size = drawing ? drawing.size : [img.naturalWidth, img.naturalHeight];
            label();
          }
          resolve(ok);
        };
        img.src = src;
      });
    },
    // Label anew after a change of language.
    redraw: label,
  };
}
