import { api } from "@/api";
import type { Session } from "@/types";
import type { ImportAssetUploader } from "./importReferences";

/**
 * A file a document of an import used that didn't come in — its upload
 * refused, or the server away — and the page it was on, whose empty image or
 * file block named after it keeps its place (importFileLine).
 */
export type ImportMissingFile = { pageId: string; name: string };

/** The files that didn't come in, from the import's rows: each document names them in its details, a line each (fileImportNotes). */
export function importMissingFiles(rows: readonly { state: string; pageId: string; details?: string }[]): ImportMissingFile[] {
  const missing: ImportMissingFile[] = [];
  for (const row of rows) {
    if (row.state !== "imported" || !row.pageId || !row.details) continue;
    for (const name of row.details.split("\n").map((line) => line.trim()).filter(Boolean)) missing.push({ pageId: row.pageId, name });
  }
  return missing;
}

/** The first empty image or file block on the page named after the file: its place. */
async function missingPlace(session: Session, pageId: string, name: string, signal?: AbortSignal) {
  let cursor: string | null = null;
  do {
    const read = await api.contentGraph(session, pageId, cursor, { rows: false, ...(signal ? { signal } : {}) });
    for (const item of read.items) {
      if (item.kind !== "block" || (item.value.type !== "image" && item.value.type !== "file")) continue;
      const content = item.value.content;
      if (content.name === name && !String(content.fileId ?? "").trim() && !String(content.url ?? "").trim()) return item.value.id;
    }
    cursor = read.hasMore ? read.nextCursor : null;
  } while (cursor);
  return "";
}

// A file named on a page once may have stood there more than once.
const PLACES_A_FILE = 10;

/**
 * Sends each file again, from where the import read it, and puts it in each
 * of its places on its page; answers the files still missing: one that
 * couldn't be read again, sent or placed, or whose place is gone.
 */
export async function retryMissingFiles(
  session: Session,
  missing: readonly ImportMissingFile[],
  fileOf: (file: ImportMissingFile) => Promise<Blob | null>,
  uploadAsset: ImportAssetUploader,
  signal?: AbortSignal,
): Promise<ImportMissingFile[]> {
  const left: ImportMissingFile[] = [];
  for (const file of missing) {
    if (signal?.aborted) {
      left.push(file);
      continue;
    }
    try {
      const blob = await fileOf(file);
      let place = blob ? await missingPlace(session, file.pageId, file.name, signal) : "";
      const uploaded = blob && place ? await uploadAsset(file.name, blob) : null;
      if (!uploaded || uploaded.kind === "page") {
        left.push(file);
        continue;
      }
      for (let placed = 0; place && placed < PLACES_A_FILE; placed += 1) {
        await api.attachPageBlockFile(session, file.pageId, place, uploaded.fileId);
        place = await missingPlace(session, file.pageId, file.name, signal);
      }
    } catch {
      left.push(file);
    }
  }
  return left;
}
