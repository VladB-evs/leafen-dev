// While a cell of a spreadsheet is being typed in, the engine counts the
// workbook unchanged and its Save, Ctrl+S too, does nothing, as Excel's. So
// Leafen holds what is typed as not saved from the first letter, which has
// closing ask, and saving enters the cell first, keeping the selection;
// a value the engine refuses keeps its cell open and nothing is saved.

const enterKey = { key: "Enter", code: "Enter", keyCode: 13, bubbles: true, cancelable: true };

/** Presses Enter on what the engine reads keys from: its focused field, else its canvas. */
export function pressEnter(canvas) {
  const field = document.activeElement === document.body ? canvas : document.activeElement;
  for (const type of ["keydown", "keyup"]) field.dispatchEvent(new KeyboardEvent(type, enterKey));
}

/**
 * Watches the spreadsheet engine's cell editor, telling `saving` while it
 * holds something new, and answers how to save: the cell entered first, then
 * the engine's own Save, which Ctrl+S then does too.
 */
export function watchCellEditing({ control, canvas, saving }) {
  let cell = null, held = [], timer = 0;
  const editor = async () => (await control.uiInspect()).editor;
  const check = async () => {
    const open = await editor();
    if (!open) {
      cell = null;
      return saving.typing(false);
    }
    if (open.cell !== cell) {
      cell = open.cell;
      const kept = await control.request("cell.get", { cell });
      held = [kept?.input ?? "", kept?.text ?? ""];
    }
    // F2 or a double click opens the cell as it is, which changes nothing yet.
    saving.typing(!held.includes(open.text));
  };
  const soon = () => {
    clearTimeout(timer);
    timer = setTimeout(() => void check().catch(() => undefined), 50);
  };
  for (const kind of ["keyup", "pointerup", "input", "compositionend"]) addEventListener(kind, soon, true);
  const frame = () => new Promise((resolve) => setTimeout(resolve, 50));
  // Enter commits the cell alone (Ctrl+Enter would put what is typed in every
  // selected cell) and moves the selection on, which then goes back.
  const enter = async () => {
    const { selection, activeCell } = await control.docInspect();
    pressEnter(canvas);
    // The engine takes the key at its next frame.
    for (let waited = 0; waited < 20 && await editor(); waited++) await frame();
    if (await editor()) return false;
    await control.execute("selection.set", { range: selection, active: activeCell }).catch(() => undefined);
    await frame();
    return true;
  };
  const save = async () => {
    if (await editor() && !await enter()) return;
    await control.execute("file.save");
  };
  addEventListener("keydown", (event) => {
    if (!(event.ctrlKey || event.metaKey) || event.altKey || event.shiftKey || event.code !== "KeyS") return;
    event.preventDefault();
    event.stopImmediatePropagation();
    void save().catch(() => undefined);
  }, true);
  return save;
}
