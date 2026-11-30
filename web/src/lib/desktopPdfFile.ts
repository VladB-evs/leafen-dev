import { packagedWindows } from "./desktopMenuCommands";
import type { PrintPaperFormat } from "./printExportDocument";
import { prepareWebKitSheets } from "./webKitPrintSheets";

// The Mac and Windows apps save a PDF export straight to a file, as Notion's
// app does: a save dialog asks where, and the printable export is printed
// there by the app's web view with no print window — the Mac app's from the
// export's print frame (desktop/print_file_darwin.go), the Windows app's
// from a window that never shows, which the app hands the frame's document
// (desktop/print_file_windows.go). The browser keeps its print window.

async function call<T>(method: string, ...args: unknown[]): Promise<T> {
  const { Call } = await import("@wailsio/runtime");
  return await Call.ByName(`main.PdfFile.${method}`, ...args) as T;
}

/** Asks where to save the PDF, suggesting name; whether a place was chosen. */
export function choosePdfFile(name: string): Promise<boolean> {
  return call<boolean>("Choose", name);
}

/**
 * Saves a loaded printable export's frame to the place chosen, on paper:
 * the Mac app's web view prints it there when the frame's print() asks, its
 * sheets' feet and tables set as Notion's PDF sets them
 * (webKitPrintSheets.ts); the Windows app prints the frame's document with
 * WebView2, which sets them as Chrome does. Throws what failed.
 */
export async function savePrintedFrame(frame: HTMLIFrameElement, view: Window, printed: Document, paper: PrintPaperFormat) {
  if (packagedWindows()) return handOverPrintedDocument(printed, paper);
  const sheets = prepareWebKitSheets(frame, printed, paper);
  await call("Save", { paper, ...sheets });
  let failure = "";
  try {
    view.print();
  } finally {
    failure = await call<string>("Finished");
  }
  if (failure) throw new Error(failure);
}

/** How much of the document the Windows app takes at a time. */
const PIECE_CHARS = 4 << 20;

async function handOverPrintedDocument(printed: Document, paper: PrintPaperFormat) {
  const html = `<!DOCTYPE html>\n${printed.documentElement.outerHTML}`;
  for (let start = 0; start < html.length;) {
    let end = Math.min(start + PIECE_CHARS, html.length);
    // A surrogate pair stays in one piece: the app reads a lone half as U+FFFD.
    const last = html.charCodeAt(end - 1);
    if (end < html.length && last >= 0xd800 && last <= 0xdbff) end -= 1;
    await call("Add", html.slice(start, end));
    start = end;
  }
  await call("Print", paper);
}
