// The spreadsheet engine says what of a file it handles differently (a
// LibreOffice setting it drops, a data bar it draws plainer) in a message
// that takes every key until its OK is pressed, and again in a bar above the
// sheet. The bar keeps saying it, so the message closes by itself and the
// first keys go into the sheet. A question the engine asks (a dialog) stays.

import { pressEnter } from "./cell-editing.js";

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

/**
 * Closes the message the engine shows for the file it just opened, with the
 * Enter its OK takes, once the editor shows. The engine takes keys only while
 * the frame has the focus, which a window not in front gets later.
 */
export async function closeOpeningMessage(control, canvas) {
  const message = async () => {
    const shown = await control.uiInspect();
    return shown.message && !shown.dialog;
  };
  if (!await message()) return;
  if (!document.hasFocus()) {
    await new Promise((resolve) => addEventListener("focus", resolve, { once: true }));
    // The frame's focus goes on to the canvas first.
    await sleep(50);
  }
  // The engine acts on a key at its next frame.
  for (let tries = 0; tries < 3 && await message(); tries += 1) {
    pressEnter(canvas);
    for (let waited = 0; waited < 20 && await message(); waited += 1) await sleep(50);
  }
}
