/* A themed dropdown for every <select>. No build step.
 *
 * The select stays in the page as the value: code reads and writes it and hears
 * "input" and "change" from it as before. What people see and use is a button
 * with a list, after the ARIA "select-only combobox" pattern. New selects are
 * picked up by themselves, so code only has to write <select>.
 */
"use strict";

const Dropdown = (() => {
  let shown = null; // the open one: { select, btn, list, active }
  let seq = 0, typed = "", typedTimer = null;

  const make = (tag, attrs) => {
    const el = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
    return el;
  };
  const textOf = (select) => { const o = select.options[select.selectedIndex]; return o ? o.textContent : ""; };

  function build(select) {
    select.dataset.dd = "";
    const base = select.id || (select.dataset.k ? `dd-${select.dataset.k.replace(/[^\w-]/g, "-")}` : `dd-${++seq}`);
    const wrap = make("span", { class: "dd" });
    const btn = make("button", { type: "button", class: "dd-btn", id: `${base}-btn`, role: "combobox", "aria-haspopup": "listbox", "aria-expanded": "false", "aria-controls": `${base}-list` });
    const text = make("span", { class: "dd-text" });
    const list = make("div", { class: "dd-list", id: `${base}-list`, role: "listbox", tabindex: "-1" });
    list.hidden = true;
    text.textContent = textOf(select);
    btn.append(text);
    btn.disabled = select.disabled;

    // The button takes over the select's name.
    const label = select.id ? document.querySelector(`label[for="${CSS.escape(select.id)}"]`) : null;
    if (label) {
      label.id = label.id || `${base}-label`;
      label.htmlFor = btn.id;
      btn.setAttribute("aria-labelledby", label.id);
      list.setAttribute("aria-labelledby", label.id);
      // Like a select: the label brings the keyboard there, without opening.
      label.addEventListener("click", (e) => { e.preventDefault(); btn.focus(); });
    } else if (select.getAttribute("aria-label")) {
      btn.setAttribute("aria-label", select.getAttribute("aria-label"));
      list.setAttribute("aria-label", select.getAttribute("aria-label"));
    }
    select.before(wrap);
    wrap.append(select, btn, list);

    const d = { select, btn, list, wrap, active: -1 };
    btn.addEventListener("click", () => { if (shown && shown.btn === btn) close(); else open(d); });
    btn.addEventListener("keydown", (e) => key(d, e));
    btn.addEventListener("blur", () => { if (shown && shown.btn === btn) close(); });
    // Pressing in the list must not take the keyboard from the button.
    list.addEventListener("pointerdown", (e) => e.preventDefault());
    list.addEventListener("mousedown", (e) => e.preventDefault());
    list.addEventListener("click", (e) => {
      const o = e.target.closest("[data-n]");
      if (o) choose(d, +o.dataset.n);
    });
    list.addEventListener("pointermove", (e) => {
      const o = e.target.closest("[data-n]");
      if (o && +o.dataset.n !== d.active) highlight(d, +o.dataset.n, false);
    });
  }

  function open(d, at) {
    if (d.btn.disabled) return;
    close();
    d.list.textContent = "";
    [...d.select.options].forEach((o, n) => {
      const el = make("div", { class: "dd-opt", role: "option", id: `${d.list.id}-${n}`, "data-n": n, "aria-selected": String(n === d.select.selectedIndex) });
      if (o.disabled) el.setAttribute("aria-disabled", "true");
      el.textContent = o.textContent;
      d.list.append(el);
    });
    shown = d;
    d.list.hidden = false;
    d.wrap.classList.add("dd-open");
    d.btn.setAttribute("aria-expanded", "true");
    d.btn.focus({ preventScroll: true }); // Safari does not focus a clicked button
    place();
    highlight(d, at === undefined ? Math.max(0, d.select.selectedIndex) : at, true);
  }

  function close() {
    if (!shown) return;
    const d = shown;
    shown = null;
    d.list.hidden = true;
    d.wrap.classList.remove("dd-open");
    d.btn.setAttribute("aria-expanded", "false");
    d.btn.removeAttribute("aria-activedescendant");
  }

  // place puts the list under the button, or above it when there is more room.
  function place() {
    const d = shown;
    if (!d) return;
    if (!d.btn.isConnected) { shown = null; return; }
    const r = d.btn.getBoundingClientRect();
    const vh = window.innerHeight, vw = document.documentElement.clientWidth;
    if (r.bottom < 0 || r.top > vh) return close();
    const s = d.list.style;
    s.maxHeight = "none"; s.minWidth = `${r.width}px`; s.maxWidth = `${vw - 16}px`; s.left = "0px"; s.top = "0px";
    const want = Math.min(d.list.scrollHeight + 2, 360), below = vh - r.bottom - 12, above = r.top - 12;
    const up = below < want && above > below;
    const h = Math.max(96, Math.min(want, up ? above : below));
    s.maxHeight = `${h}px`;
    s.top = `${up ? r.top - 4 - h : r.bottom + 4}px`;
    s.left = `${Math.max(8, Math.min(r.left, vw - 8 - d.list.offsetWidth))}px`;
  }

  function highlight(d, n, scroll) {
    const all = d.list.children;
    if (!all.length) return;
    d.active = Math.max(0, Math.min(all.length - 1, n));
    [...all].forEach((o, i) => o.classList.toggle("active", i === d.active));
    const el = all[d.active];
    d.btn.setAttribute("aria-activedescendant", el.id);
    if (!scroll) return;
    if (el.offsetTop < d.list.scrollTop) d.list.scrollTop = el.offsetTop - 6;
    else if (el.offsetTop + el.offsetHeight > d.list.scrollTop + d.list.clientHeight) d.list.scrollTop = el.offsetTop + el.offsetHeight - d.list.clientHeight + 6;
  }

  // stay is false on Tab, where the keyboard has already moved on.
  function choose(d, n, stay = true) {
    const o = d.select.options[n];
    if (!o || o.disabled) return;
    const changed = n !== d.select.selectedIndex;
    d.select.selectedIndex = n;
    d.btn.firstChild.textContent = textOf(d.select);
    close();
    if (stay) d.btn.focus({ preventScroll: true });
    if (!changed) return;
    // Last: what listens may write the page anew.
    d.select.dispatchEvent(new Event("input", { bubbles: true }));
    d.select.dispatchEvent(new Event("change", { bubbles: true }));
  }

  // match is the option the typed letters mean, searching on from at.
  function match(select, at, ch) {
    clearTimeout(typedTimer);
    typedTimer = setTimeout(() => { typed = ""; }, 700);
    typed += ch.toLowerCase();
    // The same letter again walks through the options that start with it.
    const same = typed.split("").every((c) => c === typed[0]);
    const want = same ? typed[0] : typed, n = select.options.length;
    for (let k = same ? 1 : 0; k <= n; k++) {
      const i = (Math.max(0, at) + k) % n;
      if (!select.options[i].disabled && select.options[i].textContent.trim().toLowerCase().startsWith(want)) return i;
    }
    return -1;
  }

  function key(d, e) {
    const isOpen = shown && shown.btn === d.btn, last = d.select.options.length - 1;
    const printable = e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey && (e.key !== " " || typed);
    if (!isOpen) {
      if (["ArrowDown", "ArrowUp", "Enter", " "].includes(e.key) && !printable) { e.preventDefault(); open(d); }
      else if (e.key === "Home" || e.key === "End") { e.preventDefault(); open(d, e.key === "Home" ? 0 : last); }
      else if (printable) {
        e.preventDefault();
        const n = match(d.select, d.select.selectedIndex, e.key);
        open(d);
        if (n >= 0) highlight(d, n, true);
      }
      return;
    }
    const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 10, PageUp: -10 }[e.key];
    if (e.key === "ArrowUp" && e.altKey) { e.preventDefault(); choose(d, d.active); }
    else if (step) { e.preventDefault(); highlight(d, d.active + step, true); }
    else if (e.key === "Home" || e.key === "End") { e.preventDefault(); highlight(d, e.key === "Home" ? 0 : last, true); }
    else if (printable) {
      e.preventDefault();
      const n = match(d.select, d.active, e.key);
      if (n >= 0) highlight(d, n, true);
    } else if (e.key === "Enter" || e.key === " ") { e.preventDefault(); choose(d, d.active); }
    // Escape closes the list only, not the dialog around it.
    else if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); close(); }
    else if (e.key === "Tab") {
      // Once the keyboard is on the next field: what listens may write the page anew.
      const n = d.active;
      close();
      setTimeout(() => choose(d, n, false), 0);
    }
  }

  function enhance(root) { root.querySelectorAll("select:not([data-dd])").forEach(build); }

  document.addEventListener("pointerdown", (e) => { if (shown && !shown.wrap.contains(e.target)) close(); }, true);
  window.addEventListener("scroll", (e) => { if (shown && !shown.list.contains(e.target)) place(); }, true);
  window.addEventListener("resize", place);
  new MutationObserver(() => enhance(document)).observe(document.documentElement, { childList: true, subtree: true });

  return { enhance, close };
})();
