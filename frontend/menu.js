// Menüleiste, selbst gezeichnet (wie VS Code). Übernommen aus dem
// HTML-Editor (js/menueleiste.js) und auf vimframe angepasst.
// Bedienung: Klick, Darüberfahren, Pfeiltasten, Enter, Esc. Alt allein
// aktiviert die Leiste, danach wählt der Buchstabe ein Menü.
// Vim hat Vorrang: Alt + Buchstabe gehört Vim.
// Alles läuft mit "mousedown + preventDefault", damit Vim den Fokus behält.
//
// describe() liefert die Hauptmenüs, bei jedem Aufklappen neu:
//   [{ text, mnemonic, items: [
//        { text, run, enabled?, checked? } | { separator: true } | { text, items } ]}]
export function createMenuBar(bar, describe, { isBlocked, onDone }) {
  let menus = [];
  let openIndex = -1;       // aufgeklapptes Hauptmenü (-1 = keins)
  let keyboardMode = false; // nach Alt: Hauptmenü markiert, auch ohne Aufklappen
  let marked = null;        // markiertes Element (Hauptmenü oder Punkt)
  let altAlone = false;     // Alt gedrückt, ohne dass etwas anderes dazukam
  let subTimer = null;      // Wartezeit, bevor ein Untermenü aufgeht

  const isActive = () => openIndex >= 0 || keyboardMode;
  // Solange das Menü aktiv ist, darf die Titelleiste kein Fenster ziehen:
  // sonst käme der Klick darauf hier nicht an und das Menü bliebe offen.
  const showActive = () => document.body.classList.toggle("menue-offen", isActive());
  const heads = () => [...bar.querySelectorAll(":scope > .menue-haupt")];
  const listOf = head => head.querySelector(":scope > .menue-liste");
  const buttonOf = head => head.querySelector(":scope > .menue-knopf");
  const freeItems = list => [...list.querySelectorAll(":scope > .menue-punkt:not(.gesperrt)")];
  const isHead = el => el.classList.contains("menue-knopf");

  function element(className, text) {
    const el = document.createElement("div");
    el.className = className;
    if (text !== undefined) el.textContent = text;
    return el;
  }

  // Beschriftung mit unterstrichenem Buchstaben (sichtbar nach Alt)
  function label(text, mnemonic) {
    const span = document.createElement("span");
    const i = mnemonic ? text.toLowerCase().indexOf(mnemonic.toLowerCase()) : -1;
    if (i < 0) {
      span.textContent = text;
      return span;
    }
    const u = document.createElement("u");
    u.textContent = text[i];
    span.append(text.slice(0, i), u, text.slice(i + 1));
    return span;
  }

  function buildList(items) {
    const list = element("menue-liste");
    list.setAttribute("role", "menu");
    for (const item of items) {
      if (item.separator) {
        list.append(element("menue-trenner"));
        continue;
      }
      const enabled = item.enabled !== false;
      const check = item.checked !== undefined;
      const el = element(enabled ? "menue-punkt" : "menue-punkt gesperrt");
      el.setAttribute("role", check ? "menuitemcheckbox" : "menuitem");
      if (check) el.setAttribute("aria-checked", String(item.checked));
      if (!enabled) el.setAttribute("aria-disabled", "true");
      el.item = item;
      el.append(element("menue-spalte", item.checked ? "✓" : ""), element("menue-text", item.text));
      if (item.items) {
        el.setAttribute("aria-haspopup", "true");
        el.append(element("menue-pfeil", "›"), buildList(item.items));
      }
      list.append(el);
    }
    return list;
  }

  // Liest die Beschreibung neu, so stimmen Häkchen und Sperren immer.
  function build() {
    menus = describe();
    marked = null;
    bar.textContent = "";
    menus.forEach((menu, i) => {
      const head = element("menue-haupt");
      const button = element("menue-knopf");
      button.setAttribute("role", "menuitem");
      button.setAttribute("aria-haspopup", "true");
      button.setAttribute("aria-expanded", "false");
      button.append(label(menu.text, menu.mnemonic));
      button.index = i;
      head.append(button, buildList(menu.items));
      bar.append(head);
    });
  }

  function mark(el) {
    if (marked === el) return;
    marked?.classList.remove("aktiv");
    marked = el;
    el?.classList.add("aktiv");
  }

  function closeLists() {
    bar.querySelectorAll(".menue-liste.offen").forEach(l => l.classList.remove("offen"));
    bar.querySelectorAll(".menue-knopf").forEach(b => {
      b.classList.remove("offen");
      b.setAttribute("aria-expanded", "false");
    });
  }

  function close() {
    clearTimeout(subTimer);
    openIndex = -1;
    keyboardMode = false;
    mark(null);
    closeLists();
    bar.classList.remove("mit-alt");
    showActive();
  }

  function openMenu(i, markFirst) {
    const head = heads()[i];
    if (!head) return;
    clearTimeout(subTimer);
    closeLists();
    openIndex = i;
    const button = buttonOf(head);
    button.classList.add("offen");
    button.setAttribute("aria-expanded", "true");
    const list = listOf(head);
    list.classList.add("offen");
    // Ragt die Liste rechts aus dem Fenster, rückt sie nach links.
    list.style.left = "0px";
    const over = list.getBoundingClientRect().right - document.documentElement.clientWidth;
    if (over > 0) list.style.left = -over - 4 + "px";
    mark((markFirst && freeItems(list)[0]) || button);
    showActive();
  }

  // Lange Untermenüs rücken nach oben und lassen sich rollen.
  function fitHeight(list) {
    const height = document.documentElement.clientHeight;
    list.style.top = "";
    list.style.maxHeight = height - 8 + "px";
    const box = list.getBoundingClientRect();
    const over = box.bottom - (height - 4);
    if (over > 0) list.style.top = list.offsetTop - over + "px";
  }

  // Nach einer Taste: das markierte Element ins Bild rollen.
  const reveal = () => marked?.scrollIntoView({ block: "nearest" });

  function openSubmenu(el, markFirst) {
    const list = listOf(el);
    if (!list) return;
    // Schon offen: nicht neu aufbauen, sonst springt die Rollposition.
    if (list.classList.contains("offen")) {
      if (markFirst && freeItems(list)[0]) mark(freeItems(list)[0]);
      return;
    }
    el.parentElement.querySelectorAll(".menue-liste.offen").forEach(l => l.classList.remove("offen"));
    list.classList.add("offen");
    // Rechts kein Platz: nach links aufklappen.
    list.style.left = "100%";
    list.style.right = "auto";
    if (list.getBoundingClientRect().right > document.documentElement.clientWidth) {
      list.style.left = "auto";
      list.style.right = "100%";
    }
    // Auf keiner Seite Platz: über dem Menü, ganz im Fenster.
    const box = list.getBoundingClientRect();
    if (box.left < 4) {
      list.style.right = "auto";
      list.style.left = 4 - el.getBoundingClientRect().left + "px";
    }
    fitHeight(list);
    list.scrollTop = 0;
    if (markFirst && freeItems(list)[0]) mark(freeItems(list)[0]);
  }

  function execute(el) {
    const { item } = el;
    if (item.enabled === false || item.items) return;
    close();
    onDone(); // zuerst: ein Dialog, den run() öffnet, behält so den Fokus
    item.run();
  }

  // --- Maus ---
  bar.addEventListener("mousedown", e => {
    // Der Rollbalken eines Untermenüs soll sich ziehen lassen.
    if (e.target.matches(".menue-liste .menue-liste")) return;
    const button = e.target.closest(".menue-knopf");
    if (!button && !e.target.closest(".menue-punkt")) return;
    e.preventDefault();
    if (e.button !== 0 || !button) return;
    const i = button.index;
    if (openIndex === i && !keyboardMode) {
      close();
      return;
    }
    if (openIndex < 0) build();
    keyboardMode = false;
    openMenu(i, false);
  });

  bar.addEventListener("click", e => {
    const el = e.target.closest(".menue-punkt");
    if (!el) return;
    e.preventDefault();
    if (el.item.items) {
      if (el.item.enabled !== false) openSubmenu(el, false);
      return;
    }
    execute(el);
  });

  // Rollt eine Liste unter dem ruhenden Mauszeiger, zählt das nicht als
  // Darüberfahren: sonst spränge die Markierung der Tastatur dorthin.
  let pointer = "";
  const position = e => e.screenX + "," + e.screenY;
  document.addEventListener("mousemove", e => { pointer = position(e); }, true);

  bar.addEventListener("mouseover", e => {
    if (position(e) === pointer) return;
    const button = e.target.closest(".menue-knopf");
    if (button) {
      if (openIndex >= 0 && openIndex !== button.index) openMenu(button.index, false);
      else if (openIndex < 0 && keyboardMode) mark(button);
      return;
    }
    const el = e.target.closest(".menue-punkt");
    if (!el) return;
    mark(el);
    clearTimeout(subTimer);
    if (el.item.items && el.item.enabled !== false) {
      subTimer = setTimeout(() => openSubmenu(el, false), 150);
    } else {
      el.parentElement.querySelectorAll(".menue-liste.offen").forEach(l => l.classList.remove("offen"));
    }
  });

  // Klick ausserhalb oder anderes Fenster: Menü zu.
  document.addEventListener("mousedown", e => {
    altAlone = false;
    if (isActive() && !bar.contains(e.target)) close();
  }, true);
  window.addEventListener("blur", () => {
    altAlone = false;
    close();
  });

  // --- Tastatur ---
  // In der Einfangphase (true), damit das Menü vor dem Terminal drankommt.
  // Bei AltGr ist zugleich Ctrl gedrückt: das bleibt bei Vim.
  function moveItem(el, step) {
    const items = freeItems(el.parentElement);
    if (!items.length) return;
    const i = items.indexOf(el);
    mark(items[i < 0 ? (step > 0 ? 0 : items.length - 1) : (i + step + items.length) % items.length]);
    reveal();
  }

  function moveHead(step) {
    const all = heads();
    const now = openIndex >= 0 ? openIndex : (marked?.index ?? 0);
    const next = (now + step + all.length) % all.length;
    if (openIndex >= 0) openMenu(next, true);
    else mark(buttonOf(all[next]));
  }

  document.addEventListener("keydown", e => {
    if (isBlocked()) {
      altAlone = false;
      return;
    }
    if (e.key === "Alt") {
      if (!e.repeat) altAlone = true;
      return;
    }
    altAlone = false;
    const stop = () => {
      e.preventDefault();
      e.stopPropagation();
    };
    if (!isActive()) return; // Vim hat Vorrang
    stop(); // solange das Menü aktiv ist, geht keine Taste an Vim
    // Buchstabe wählt ein Hauptmenü.
    const wanted = menus.findIndex(m => m.mnemonic?.toLowerCase() === e.key.toLowerCase());
    if (wanted >= 0 && !e.ctrlKey && !e.metaKey) {
      keyboardMode = true;
      bar.classList.add("mit-alt");
      openMenu(wanted, true);
      return;
    }
    const el = marked;
    if (!el) {
      if (e.key === "Escape") close();
      return;
    }
    const head = isHead(el);
    // Der Punkt, an dem das Untermenü von el hängt (sonst null)
    const parent = !head && el.parentElement.parentElement.classList.contains("menue-punkt")
      ? el.parentElement.parentElement : null;
    switch (e.key) {
      case "ArrowDown":
        if (head) openMenu(el.index, true);
        else moveItem(el, 1);
        break;
      case "ArrowUp":
        if (head) {
          openMenu(el.index, false);
          mark(freeItems(listOf(heads()[el.index])).at(-1) || el);
        } else moveItem(el, -1);
        break;
      case "ArrowRight":
        if (!head && el.item.items && el.item.enabled !== false) openSubmenu(el, true);
        else moveHead(1);
        break;
      case "ArrowLeft":
        if (parent) {
          el.parentElement.classList.remove("offen");
          mark(parent);
        } else moveHead(-1);
        break;
      case "Home":
      case "End":
        if (!head) mark(freeItems(el.parentElement).at(e.key === "Home" ? 0 : -1) || el);
        reveal();
        break;
      case "Enter":
      case " ":
        if (head) openMenu(el.index, true);
        else if (el.item.items) openSubmenu(el, true);
        else execute(el);
        break;
      case "Escape":
        if (head) close();
        else if (parent) {
          el.parentElement.classList.remove("offen");
          mark(parent);
        } else { // Menü zu, die Leiste bleibt markiert
          const button = buttonOf(el.parentElement.parentElement);
          closeLists();
          openIndex = -1;
          keyboardMode = true;
          mark(button);
        }
        break;
      case "Tab":
        close();
        break;
    }
  }, true);

  // Alt allein (drücken und loslassen) schaltet die Menüleiste ein und aus.
  document.addEventListener("keyup", e => {
    if (e.key !== "Alt" || isBlocked() || !altAlone) return;
    altAlone = false;
    e.preventDefault();
    if (isActive()) {
      close();
      return;
    }
    build();
    keyboardMode = true;
    bar.classList.add("mit-alt");
    mark(bar.querySelector(".menue-knopf"));
    showActive();
  }, true);

  build();

  // Neu beschriften, z. B. nach einem Sprachwechsel.
  return {
    rebuild() {
      close();
      build();
    },
  };
}
