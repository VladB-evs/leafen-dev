// A group's menu, which the strip draws over the window as it draws a tab's
// (tab_strip_menu.js), as Notion 7.44.1's tab bar draws its "탭 그룹 작업"
// (measured in its Windows app 2026-12-03, its 2026-11-24 shape reworked):
// under the group's head — its top at the head's foot, 34 down the 40 of the
// strip, its start at the head's — 260 wide: a row of the color button (the
// group's color in a dot), the icon button and the group's name to type, all
// of it chosen as the menu opens, 80 letters at most and kept as it is typed,
// Enter closing the menu; then "탭" over the group's tabs, each by its page's
// icon and title, a press showing that tab with the menu staying open and
// its name keeping the keys; then "그룹 해제" and "그룹 닫기", off while the
// group holds every tab of the window — none of the lines lit as it opens,
// by a press or a key alike, the name having the keys, and the one the
// pointer lit staying lit as it leaves. The color button opens the group's
// ten colors over the menu under it (5 by 2), its first color taking the
// keys; a color picked, an Escape or a press elsewhere in the menu closes
// them, the name taking the keys back. Tab goes round the name, the tabs'
// lines, the actions' lines, the color button and the icon button (the
// colors round themselves while they are open); each set of lines takes the
// keys at its lit line or its first and leaves none lit as it loses them;
// only while one holds them do ↑ ↓ move over it, Enter act on one and the
// keys' ring show on the lit one (Notion's TabGroupMenu, its lists
// captureKeyboardOnlyWhenFocused). The keys on a button or a color draw them
// as under the pointer, with the page's keyboard ring while the keys lead
// (ringLit, tab_strip_menu.js), a color with its name in a tip under it
// (tips below; Notion's, measured 2026-11-24, twice). The icon button opens
// the shown page's icon picker under it, over the menu (Notion's picker
// stands centered under it; DesktopStripMenus.tsx): the menu leaves the
// picker's place to it (window_tabs_strip_room*), and while the picker is
// open a press outside it closes it alone, as an Escape or a pick does, the
// name then taking the keys again with all of it chosen.
(function () {
  "use strict";
  const WIDTH = 260;
  const MARGIN = 12;
  // A cut out of a box: as far round as its shadow reaches, less the hole.
  const REACH = 48;
  const FOLDER = '<svg viewBox="0 0 16 16" fill="currentColor"><path d="M2 4.6c0-.83.67-1.5 1.5-1.5h2.78c.4 0 .78.16 1.06.44l1.02 1.02h4.14c.83 0 1.5.67 1.5 1.5v5.84c0 .83-.67 1.5-1.5 1.5H3.5c-.83 0-1.5-.67-1.5-1.5z"/></svg>';
  const stroke = 'fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"';
  // "그룹 해제": two stacked layers struck through (the app's own drawing of Notion's).
  const UNGROUP = `<svg viewBox="0 0 20 20" ${stroke}><path d="M7.4 5.2 9.1 3.9a1.5 1.5 0 0 1 1.8 0l5.4 4.1a1.2 1.2 0 0 1 0 1.9l-1 .8M12.6 13.2l-1.7 1.3a1.5 1.5 0 0 1-1.8 0L3.7 10.4a1.2 1.2 0 0 1 0-1.9l1.1-.8"/><path d="M3 4.4 17 15.6"/></svg>`;
  const CLOSE = `<svg viewBox="0 0 20 20" ${stroke}><path d="M5.75 5.75l8.5 8.5M14.25 5.75l-8.5 8.5"/></svg>`;
  const COLORS = ["default", "gray", "brown", "yellow", "orange", "green", "blue", "purple", "pink", "red"];
  // A tab's page with no icon of its own: the app's page sheet with its lines
  // (web/src/icons/leafen/pageGlyphIcons.tsx), 18 high in its 20 box.
  const SHEET = '<svg viewBox="2.3 0 15.4 20" width="14" height="18" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">'
    + '<path stroke-width="1.64" d="M5.1 0.82H10.96L16.88 6.74V17.2A1.98 1.98 0 0 1 14.9 19.18H5.1A1.98 1.98 0 0 1 3.12 17.2V2.8A1.98 1.98 0 0 1 5.1 0.82Z"/>'
    + '<path stroke-width="1.44" d="M10.64 0.82V5.4A1.6 1.6 0 0 0 12.24 7H16.88"/><path stroke-width="1.44" d="M6.4 12.29H13.6M6.4 15.57H13.6"/></svg>';

  // Notion's keyboard mode, which its tips ask of: on at a key but a
  // shortcut or a modifier alone, off at the pointer's next move.
  let keyboardMode = false;
  document.addEventListener("keydown", (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey) return;
    if (["Shift", "Control", "Alt", "Meta", "CapsLock", "Fn", "AltGraph", "OS"].includes(event.key)) return;
    keyboardMode = true;
  }, true);
  document.addEventListener("mousemove", () => { keyboardMode = false; }, true);

  // kit: the tab menu's parts (tab_strip_menu.js) — element, rows, light,
  // step, word, look (a color's), pick, ringLit, send, close, the strip's
  // state (its tabs and words) and tellRoom.
  window.leafenStripGroupMenu = function (kit) {
    const { element, word } = kit;

    // The group's icon in the menu: its emoji, its picture in its color, or the folder.
    function mark(group) {
      const color = kit.look(group.color).icon || "";
      const node = element("i", "smark gmark");
      if (group.icon && group.icon.startsWith("data:image/svg+xml,")) {
        const shape = element("span", "gpicture");
        shape.style.setProperty("--shape", `url("${group.icon}")`);
        shape.style.background = color || "currentColor";
        node.appendChild(shape);
      } else if (group.icon) {
        node.textContent = group.icon;
        node.classList.add("emoji");
      } else {
        node.innerHTML = FOLDER;
        node.style.color = color;
      }
      return node;
    }

    function paintCell(cell, chosen) {
      const look = kit.look(cell.dataset.groupColor);
      cell.setAttribute("aria-pressed", String(chosen));
      cell.style.boxShadow = chosen && look.swatchRing ? `inset 0 0 0 2px ${look.swatchRing}` : "";
      const circle = cell.firstChild;
      circle.style.background = look.swatch || "";
      circle.style.boxShadow = look.swatchEdge ? `inset 0 0 0 1px ${look.swatchEdge}` : "";
    }

    // The color button's dot: the group's color, as its colors' circles.
    function paintDot(dot, color) {
      const look = kit.look(color);
      dot.style.background = look.swatch || "";
      dot.style.boxShadow = look.swatchEdge ? `inset 0 0 0 1px ${look.swatchEdge}` : "";
    }

    // Opens the menu of menu.group under menu.head (from the strip's top
    // left); gives back what the tab menu keeps of a menu shown.
    function open(menu) {
      const group = { ...menu.group };
      const box = element("div", "smenu sgroup", { role: "dialog", "aria-label": word("groups.menu", "Tab group actions") });
      box.style.width = `${WIDTH}px`;
      const shown = { kind: "group", group, box, lit: -1, lines: [], picking: false, hole: null, canClose: Boolean(menu.canClose),
        tabs: { lit: -1, lines: [], drawn: "" }, palette: null,
        tips: { hover: null, keys: null, keyed: null, taken: false, wait: 0, shown: new Map() } };

      const head = element("div", "gnamerow");
      const colorButton = element("button", "giconbutton gcolorbutton", { type: "button", "aria-haspopup": "dialog",
        "aria-label": word("groups.changeColor", "Change color") });
      const dot = element("span", "gdot");
      paintDot(dot, group.color);
      colorButton.appendChild(dot);
      const iconButton = element("button", "giconbutton", { type: "button", "aria-label": word("groups.changeIcon", "Change icon") });
      iconButton.appendChild(mark(group));
      const input = element("input", "gname-input", { type: "text", maxlength: "80", spellcheck: "false", autocomplete: "off",
        placeholder: word("groups.namePlaceholder", "Name this group"), "aria-label": word("groups.name", "Group name") });
      input.value = group.name || "";
      head.append(colorButton, iconButton, input);
      Object.assign(shown, { colorButton, dot, iconButton, input });

      // The group's tabs under "탭" (drawTabs).
      const tabList = element("div", "glines gtabs", { role: "menu", tabindex: "-1", "aria-label": word("groups.tabsInGroup", "Tabs in this group") });
      shown.tabList = tabList;
      drawTabs(shown);

      const list = element("div", "glines", { role: "menu", tabindex: "-1", "aria-label": word("groups.menu", "Tab group actions") });
      shown.list = list;
      const ungroupMark = element("i", "smark wide");
      ungroupMark.innerHTML = UNGROUP;
      const closeMark = element("i", "smark wide");
      closeMark.innerHTML = CLOSE;
      shown.lines = kit.rows(list, [[
        { label: word("groups.ungroup", "Ungroup"), mark: ungroupMark, run: () => kit.pick("ungroup", { group: group.id }) },
        { label: word("groups.closeGroup", "Close group"), mark: closeMark, danger: true, off: !shown.canClose,
          run: () => kit.pick("closeGroup", { group: group.id }) },
      ]], shown);

      box.append(head, tabList, element("div", "sdivider", { role: "separator" }), list);
      // The keys going elsewhere in the menu (a press on a button, the
      // name given them back) take the lines' ring with them, and their
      // lit line as they leave the lines.
      box.addEventListener("focusin", kit.ringLit);
      const leaves = (event, lines) => !lines.contains(event.relatedTarget);
      list.addEventListener("focusout", (event) => { if (leaves(event, list) && shown.lit >= 0) kit.light(shown, -1); });
      tabList.addEventListener("focusout", (event) => { if (leaves(event, tabList) && shown.tabs.lit >= 0) kit.light(shown.tabs, -1); });
      // One line lit at a time: the pointer on one set of lines unlights the other's.
      tabList.addEventListener("mousemove", () => { if (shown.lit >= 0) kit.light(shown, -1); });
      list.addEventListener("mousemove", () => { if (shown.tabs.lit >= 0) kit.light(shown.tabs, -1); });
      // A press in the menu outside the colors closes them, and goes on.
      box.addEventListener("mousedown", (event) => {
        if (shown.palette && !shown.palette.contains(event.target) && !colorButton.contains(event.target)) closeColors(shown, false);
      }, true);

      input.addEventListener("input", () => {
        group.name = input.value;
        kit.send({ do: "group-say", id: "rename", group: group.id, name: input.value });
      });
      input.addEventListener("keydown", (event) => {
        if (event.key !== "Enter" || event.isComposing || event.keyCode === 229) return;
        event.preventDefault();
        event.stopPropagation();
        kit.close();
      });
      colorButton.addEventListener("click", () => {
        if (shown.palette) closeColors(shown, true);
        else openColors(shown);
      });
      // The icon opens the page's picker under it, which the app asks for.
      iconButton.addEventListener("click", () => {
        if (shown.picking) return;
        closeColors(shown, false);
        const r = iconButton.getBoundingClientRect();
        shown.picking = true;
        kit.send({ do: "group-icon", group: group.id,
          rects: [{ left: Math.round(r.left), top: Math.round(r.top), right: Math.round(r.right), bottom: Math.round(r.bottom) }] });
      });
      return shown;
    }

    // The group's tabs as lines: its page's icon (or a page sheet) and its
    // title, a press showing the tab, the menu staying (Notion's: the tab
    // shown, the name keeping the keys). Drawn again as the strip tells of
    // its tabs, the lit one kept.
    function drawTabs(shown) {
      const state = kit.state() || {};
      const tabs = (state.tabs || []).filter((tab) => tab.group === shown.group.id);
      const drawn = JSON.stringify(tabs.map((tab) => [tab.id, tab.title, tab.icon]));
      if (drawn === shown.tabs.drawn) return false;
      const litTab = shown.tabs.lit >= 0 ? shown.tabs.lines[shown.tabs.lit].tab : "";
      const held = shown.tabList.contains(document.activeElement);
      const heading = element("div", "gheading", { role: "presentation" });
      heading.textContent = word("groups.tabs", "Tabs");
      shown.tabList.replaceChildren(heading);
      const untitled = (state.labels || {}).untitled || "";
      shown.tabs = { lit: -1, drawn, lines: [] };
      shown.tabs.lines = kit.rows(shown.tabList, [tabs.map((tab) => {
        const icon = element("i", "smark wide gtabmark");
        if (tab.icon) icon.appendChild(element("img", "", { src: tab.icon, alt: "", draggable: "false" }));
        else icon.innerHTML = SHEET;
        return { label: tab.title || untitled, mark: icon, tab: tab.id, run: () => kit.send({ do: "group-show", id: tab.id }) };
      })], shown.tabs);
      const at = shown.tabs.lines.findIndex((line) => line.tab === litTab);
      if (at >= 0) kit.light(shown.tabs, at);
      // Drawn again while they held the keys: the lit line keeps them, or the lines.
      if (held) (at >= 0 ? shown.tabs.lines[at].row : shown.tabList).focus({ preventScroll: true });
      return true;
    }

    // The group's colors over the menu under the color button, its first
    // color taking the keys (Notion's color popover).
    function openColors(shown) {
      const palette = element("div", "gpalette", { role: "dialog", "aria-label": word("groups.changeColor", "Change color") });
      const grid = element("div", "gcolors", { role: "group" });
      for (const color of COLORS) {
        const name = word(`groups.colors.${color}`, color);
        const cell = element("button", "gcell", { type: "button", "aria-label": name, "data-group-color": color });
        cell.appendChild(element("span", "gcircle"));
        paintCell(cell, color === shown.group.color);
        cell.addEventListener("mouseenter", () => restOn(shown, cell));
        cell.addEventListener("mouseleave", () => leave(shown, cell));
        cell.addEventListener("mousedown", () => leave(shown, cell));
        cell.addEventListener("click", () => {
          shown.group.color = color;
          paintDot(shown.dot, color);
          shown.iconButton.replaceChildren(mark(shown.group));
          kit.send({ do: "group-say", id: "color", group: shown.group.id, color });
          closeColors(shown, true);
        });
        grid.appendChild(cell);
      }
      palette.appendChild(grid);
      shown.box.appendChild(palette);
      shown.palette = palette;
      shown.grid = grid;
      const button = shown.colorButton;
      palette.style.insetInlineStart = `${button.offsetLeft}px`;
      palette.style.top = `${button.offsetTop + button.offsetHeight}px`;
      if (kit.state() && kit.state().rtl) palette.style.insetInlineStart = `${shown.box.clientWidth - button.offsetLeft - button.offsetWidth}px`;
      grid.firstChild.focus({ preventScroll: true });
    }

    // Closes the colors, the name taking the keys back (named).
    function closeColors(shown, named) {
      if (!shown.palette) return;
      shown.tips.hover = null;
      shown.tips.keys = null;
      drawTips(shown);
      shown.palette.remove();
      shown.palette = null;
      shown.grid = null;
      if (named) shown.input.focus({ preventScroll: true });
    }

    // Under its head, its start at the head's start (end, right to left),
    // kept in the window, on whole pixels of the screen at the zoom (Notion's
    // at 1.2: the head's foot 33.4 CSS pixels down, the menu 40 pixels down).
    function place(shown, headRect, room) {
      const box = shown.box;
      const width = box.offsetWidth, height = box.offsetHeight;
      const pixel = (value) => Math.round(value * window.devicePixelRatio) / window.devicePixelRatio;
      let left = room.rtl ? headRect.right - width : headRect.left;
      left = Math.max(MARGIN, Math.min(left, room.width - MARGIN - width));
      let top = headRect.bottom;
      if (top + height > room.height - MARGIN) top = Math.max(0, room.height - MARGIN - height);
      box.style.left = `${pixel(left)}px`;
      box.style.top = `${pixel(top)}px`;
    }

    // The name to type, all of it chosen (Notion's focusInitial and selectAll).
    function focusName(shown) {
      shown.input.focus({ preventScroll: true });
      shown.input.select();
    }

    // The lines that hold the keys (Tab took them there, to a line of
    // theirs): the tabs', the actions' (the menu's own lines), or none.
    function keysList(shown) {
      if (shown.tabList.contains(document.activeElement)) return shown.tabs;
      return shown.list.contains(document.activeElement) ? shown : null;
    }

    // The focusable parts in the order Tab goes, round within the menu
    // (Notion's trapFocus): the name, the tabs' lines and the actions' lines,
    // each as one taking the keys at its lit line or its first, then the
    // color and icon buttons; while the colors are open, round them alone.
    function cycle(shown, event) {
      const parts = shown.palette ? [...shown.grid.children]
        : [shown.input, ...(shown.tabs.lines.length ? [shown.tabList] : []), shown.list, shown.colorButton, shown.iconButton];
      const at = parts.findIndex((part) => part.contains(document.activeElement));
      const next = at < 0 ? 0 : (at + (event.shiftKey ? -1 : 1) + parts.length) % parts.length;
      // A set of lines takes them on its lit line, or its first (Notion's line takes the focus itself).
      const lines = parts[next] === shown.list ? shown : parts[next] === shown.tabList ? shown.tabs : null;
      if (lines && (lines.lit < 0 || lines.lines[lines.lit].off)) kit.step(lines, 1);
      const line = lines && lines.lit >= 0 ? lines.lines[lines.lit] : null;
      (line ? line.row : parts[next]).focus({ preventScroll: true });
    }

    // The menu's keys, but while the page's picker has them: Tab round the
    // menu; ↑ ↓ over a set of lines and Enter on one lit while those lines
    // hold the keys; Escape closes the colors while they are open, else the
    // menu; anything else is the name's or the focused button's own.
    function keydown(shown, event) {
      if (shown.picking) return false;
      const list = keysList(shown);
      if (event.key === "Escape" && shown.tips.keys) {
        // A tip the keys' focus shows takes the Escape alone (Notion's
        // Tooltip captures it while focused), the menu staying.
        shown.tips.taken = true;
        shown.tips.keys = null;
        drawTips(shown);
      } else if (event.key === "Escape" && shown.palette) {
        closeColors(shown, true);
      } else if (event.key === "Escape") {
        kit.close("escape");
      } else if (event.key === "Tab") {
        cycle(shown, event);
      } else if (!list) {
        return false;
      } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
        kit.step(list, event.key === "ArrowDown" ? 1 : -1);
      } else if (event.key === "Enter" && list.lit >= 0 && !list.lines[list.lit].off) {
        list.lines[list.lit].run();
      } else return false;
      event.preventDefault();
      event.stopPropagation();
      return true;
    }

    // The page's picker over the menu, at a place of the strip (null: it
    // closed): the menu shows nothing there, its shadow kept round it.
    function pickerAt(shown, rect) {
      const box = shown.box;
      if (!rect) {
        shown.hole = null;
        shown.picking = false;
        box.style.clipPath = "";
        focusName(shown);
        return;
      }
      shown.picking = true;
      shown.hole = rect;
      const r = box.getBoundingClientRect();
      const w = r.width, h = r.height;
      const x1 = rect.left - r.left, y1 = rect.top - r.top, x2 = rect.right - r.left, y2 = rect.bottom - r.top;
      box.style.clipPath = `path(evenodd, "M${-REACH} ${-REACH}H${w + REACH}V${h + REACH}H${-REACH}Z` +
        `M${x1} ${y1}H${x2}V${y2}H${x1}Z")`;
    }

    // What the app tells of the group meanwhile: its icon picked in the
    // page; the menu goes with the group.
    function refresh(shown, groups) {
      const now = (groups || []).find((group) => group.id === shown.group.id);
      if (!now) return false;
      if (now.icon !== shown.group.icon) {
        shown.group.icon = now.icon;
        shown.iconButton.replaceChildren(mark(shown.group));
      }
      // Its tabs as the strip has them now (one shown, renamed, moved out).
      if (drawTabs(shown)) kit.tellRoom();
      return true;
    }

    // The button or the color the keys are on, or none.
    function keyControl(shown) {
      const at = document.activeElement;
      return at === shown.iconButton || at === shown.colorButton || (at && shown.grid && at.parentNode === shown.grid) ? at : null;
    }

    // Tips: a color's name in the page's dark tip, centered 6 under it
    // (Notion's Tooltip, placement bottom, its gap 6, 4 in from the window's
    // edges). The pointer resting on a color shows its tip after 150 ms,
    // unless Notion's keyboard mode was on as it came onto it (its tip asks
    // at the pointer's coming, before the move that ends that mode); leaving
    // the color or a press on it takes it. The keys' focus on a color shows
    // its tip at once while it is ringed (keyTip), till Escape takes it
    // alone or the focus leaves.
    function restOn(shown, cell) {
      window.clearTimeout(shown.tips.wait);
      if (keyboardMode) return;
      shown.tips.wait = window.setTimeout(() => { shown.tips.hover = cell; drawTips(shown); }, 150);
    }
    function leave(shown, cell) {
      window.clearTimeout(shown.tips.wait);
      if (shown.tips.hover !== cell) return;
      shown.tips.hover = null;
      drawTips(shown);
    }

    // The color the keys' focus is on and ringed, or none (ringLit).
    function keyTip(shown, control) {
      const cell = control && control.parentNode === shown.grid ? control : null;
      if (cell !== shown.tips.keyed) {
        shown.tips.keyed = cell;
        shown.tips.taken = false;
      }
      const keys = shown.tips.taken ? null : cell;
      if (keys === shown.tips.keys) return;
      shown.tips.keys = keys;
      drawTips(shown);
    }

    function drawTips(shown) {
      const wanted = new Set([shown.tips.hover, shown.tips.keys].filter(Boolean));
      for (const [cell, tip] of shown.tips.shown) {
        if (wanted.has(cell)) continue;
        shown.tips.shown.delete(cell);
        tip.classList.add("leaving");
        window.setTimeout(() => tip.remove(), 50);
      }
      for (const cell of wanted) {
        if (shown.tips.shown.has(cell)) continue;
        const tip = element("span", "stip", { role: "tooltip" });
        tip.textContent = cell.getAttribute("aria-label");
        shown.box.appendChild(tip);
        const r = cell.getBoundingClientRect(), width = tip.offsetWidth, height = tip.offsetHeight;
        const pixel = (value) => Math.round(value * window.devicePixelRatio) / window.devicePixelRatio;
        const left = Math.max(4, Math.min(r.left + r.width / 2 - width / 2, window.innerWidth - 4 - width));
        const top = r.bottom + 6 + height > window.innerHeight - 4 ? r.top - 6 - height : r.bottom + 6;
        tip.style.left = `${pixel(left)}px`;
        tip.style.top = `${pixel(top)}px`;
        shown.tips.shown.set(cell, tip);
      }
    }

    return { open, place, focusName, keydown, keysList, pickerAt, refresh, keyControl, keyTip };
  };
})();
