// mouse.js: the left mouse button with Shift, for Vim.
//
// xterm.js keeps Shift+mouse for a text selection of its own and does not tell
// Vim about it. In VimFrame that selection is of no use: Vim selects by itself.
// So Shift is taken away from xterm.js and handled here:
//
//   - Shift+drag is a drag like any other: Vim selects as it does without Shift.
//   - Shift+click extends the selection from the cursor to the place of the
//     click. On Windows it goes to Vim as a click with Shift, and Vim does that
//     itself. On Linux and macOS Vim cannot tell such a click from a turn of
//     the mouse wheel (it would scroll a page), so it goes as a click with
//     Ctrl and Alt, and vimframe.vim does the extending (ShiftClick there).
//
// A press with Shift is held back until the next event tells which of the two it
// is: the mouse moves to another character (drag) or the button is released
// (click).
//
// This needs two internal parts of xterm.js (the version in vendor/ is fixed):
// the check that lets Shift select (shouldForceSelection) and the place where
// mouse events are turned into what Vim receives (triggerMouseEvent). If they
// are not there, nothing changes and xterm.js behaves as before.

// What triggerMouseEvent gets: button 0 is the left one, action says what
// happened.
const LEFT = 0;
const UP = 0;
const DOWN = 1;
const MOVE = 32;

// Windows: Vim understands a click with Shift. Anywhere else Ctrl+Alt stands in.
const shiftAsCtrlAlt = !/Windows/i.test(navigator.userAgent);

export function shiftMouse(term) {
  const core = term._core;
  const selection = core?._selectionService;
  const mouse = core?.coreMouseService;
  if (typeof selection?.shouldForceSelection !== "function"
    || typeof mouse?.triggerMouseEvent !== "function") return;

  // Shift no longer selects. Anything else that forces a selection stays (on
  // macOS the Option key, if that setting is on).
  const force = selection.shouldForceSelection.bind(selection);
  selection.shouldForceSelection = e => !e.shiftKey && force(e);

  const send = mouse.triggerMouseEvent.bind(mouse);
  // null: no left button down. "held": pressed with Shift, click or drag not
  // known yet (the press is in `held`). "drag": the left button is down and
  // goes to Vim without Shift.
  let state = null;
  let held = null;

  // triggerMouseEvent changes the event it gets, so each call gets a copy.
  mouse.triggerMouseEvent = event => {
    if (event.button !== LEFT) return send(event);

    if (event.action === DOWN) {
      held = null;
      if (event.shift) {
        state = "held";
        held = { ...event };
        return true;
      }
      state = "drag";
      return send(event);
    }

    if (state === "held") {
      if (event.action === MOVE) {
        // Still on the same character: not a drag yet.
        if (event.col === held.col && event.row === held.row) return true;
        // A drag: Vim gets the press where it happened, as without Shift.
        send({ ...held, shift: false });
        held = null;
        state = "drag";
        return send({ ...event, shift: false });
      }
      if (event.action === UP) {
        // A click with Shift: press and release go to Vim together.
        const press = held;
        held = null;
        state = null;
        if (shiftAsCtrlAlt) {
          send({ ...press, shift: false, ctrl: true, alt: true });
          return send({ ...event, shift: false });
        }
        send(press);
        return send(event);
      }
    }

    if (state === "drag" && (event.action === MOVE || event.action === UP)) {
      if (event.action === UP) state = null;
      // Shift pressed or released during the drag changes nothing.
      return send({ ...event, shift: false });
    }
    return send(event);
  };
}
