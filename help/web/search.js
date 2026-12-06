// search.js: suggestions while typing. Without this script the Enter key leads
// to the topic too, the server decides it like ":help".
// Keys: up and down select, Tab takes the suggestion into the field, Enter
// opens it, Esc closes the list.
(() => {
  const input = document.getElementById("q");
  const list = document.getElementById("suggest");
  let selected = -1;
  let asked = 0; // only the answer to the latest question counts
  let wait;

  const items = () => [...list.querySelectorAll("a")];

  function close() {
    clearTimeout(wait);
    asked++;
    list.hidden = true;
    list.replaceChildren();
    selected = -1;
  }

  function select(index) {
    const all = items();
    selected = (index + all.length) % all.length;
    all.forEach((a, i) => a.setAttribute("aria-selected", i === selected));
    // Scroll only the list, scrollIntoView would move the page too.
    const item = all[selected].parentElement;
    if (item.offsetTop < list.scrollTop) list.scrollTop = item.offsetTop;
    const below = item.offsetTop + item.offsetHeight - list.clientHeight;
    if (below > list.scrollTop) list.scrollTop = below;
  }

  // Asks the server for topics and fills the list.
  async function suggest() {
    const query = input.value.trim();
    if (!query) return close();
    const turn = ++asked;
    let found;
    try {
      found = await (await fetch("/suggest?q=" + encodeURIComponent(query))).json();
    } catch {
      return; // the server has been ended
    }
    if (turn !== asked) return;
    list.replaceChildren(...found.map(({ topic, file, href }) => {
      const item = document.createElement("li");
      const a = document.createElement("a");
      const where = document.createElement("span");
      a.href = href;
      a.tabIndex = -1;
      a.dataset.topic = topic;
      where.textContent = file;
      a.append(topic, where);
      item.append(a);
      return item;
    }));
    list.hidden = !found.length;
    selected = -1;
  }

  // Wait a moment, so that not every key sends a request.
  input.addEventListener("input", () => {
    clearTimeout(wait);
    selected = -1;
    wait = setTimeout(suggest, 60);
  });

  input.addEventListener("keydown", event => {
    const all = items();
    if (event.key === "Escape") {
      close();
    } else if (!all.length) {
      return;
    } else if (event.key === "ArrowDown") {
      select(selected + 1);
    } else if (event.key === "ArrowUp") {
      select(selected < 0 ? -1 : selected - 1);
    } else if (event.key === "Tab" && !event.shiftKey) {
      // Like Tab in Vim: take the suggestion into the field, then the next one.
      select(selected >= 0 && input.value === all[selected].dataset.topic ? selected + 1 : Math.max(selected, 0));
      input.value = all[selected].dataset.topic;
    } else if (event.key === "Enter" && selected >= 0) {
      follow(all[selected].href);
    } else {
      return;
    }
    event.preventDefault();
  });

  // A jump on the same page closes the list too.
  function follow(href) {
    close();
    input.blur();
    location.href = href;
  }

  // The input field keeps the focus, otherwise "blur" would close the list
  // before the click arrives.
  list.addEventListener("mousedown", event => event.preventDefault());
  list.addEventListener("click", event => {
    const a = event.target.closest("a");
    // With a modifier key as usual, for example in a new tab.
    if (!a || event.ctrlKey || event.metaKey || event.shiftKey) return;
    event.preventDefault();
    follow(a.href);
  });
  input.addEventListener("blur", close);
})();
