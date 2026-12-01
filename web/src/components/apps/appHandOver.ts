import { triggerBrowserFileDownload } from "@/lib/browserFileDownload";
import { printSvgPages, svgPrintPages } from "@/lib/printSvgPages";
import { appBridgeRefusal } from "./appFrameBridge";
import { pressedInFrame } from "./appFramePress";

// What an app's frame hands Leafen to give the person, as its sandbox lets
// it open no print dialog and download nothing (docs/apps.md): pages it drew
// to print, and a file it made to download. The frame stays as closed as it
// is; Leafen's page does the one thing asked, the person's own way.

/** The largest file an app may hand Leafen to download. */
const APP_DOWNLOAD_MAX_BYTES = 96 * 1024 * 1024;

/**
 * Prints the pages an app drew (printPages), for as long as the frame that
 * asked is open, once the person has used the page, as a PDF it made prints
 * (printDocument).
 */
export async function printAppPages(params: Record<string, unknown>, ended: AbortSignal) {
  const pages = svgPrintPages(params.pages);
  if (!pages) throw appBridgeRefusal("invalidCall");
  if (navigator.userActivation && !navigator.userActivation.hasBeenActive) throw appBridgeRefusal("needsClick");
  await printSvgPages(pages, plainName(params.title), ended);
  return null;
}

/**
 * Downloads a file an app made (downloadFile), only at the person's press in
 * that app's own frame — as a browser lets a frame download only at a press —
 * the browser's own download, or in the desktop app saved where the person
 * chooses. True once given, false when they closed the save window.
 */
export async function downloadAppFile(params: Record<string, unknown>, frame: HTMLIFrameElement | null | undefined) {
  const { bytes } = params;
  if (!(bytes instanceof ArrayBuffer) || bytes.byteLength > APP_DOWNLOAD_MAX_BYTES) throw appBridgeRefusal("invalidCall");
  const name = plainName(params.name);
  if (!name) throw appBridgeRefusal("invalidCall");
  if (navigator.userActivation && !pressedInFrame(frame)) throw appBridgeRefusal("needsClick");
  const type = typeof params.contentType === "string" && /^[\w.+-]+\/[\w.+-]+$/u.test(params.contentType) ? params.contentType : "application/octet-stream";
  const result = await triggerBrowserFileDownload(new Blob([bytes], { type }), name, { revokeAfterMs: 60_000 });
  if (result === "failed") throw new Error("download_failed: The file wasn't saved.");
  return result === "saved";
}

// A file's or a print's name as the app gives it: one name, no folders or
// control characters, at most 200 characters.
function plainName(value: unknown) {
  if (typeof value !== "string") return "";
  const name = value.replace(/[\u0000-\u001f\u007f/\\]+/gu, " ").replace(/\s+/gu, " ").trim();
  return name === "." || name === ".." ? "" : name.slice(0, 200);
}
