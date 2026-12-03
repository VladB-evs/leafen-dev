import { i18next } from "@/i18n";
import { newId } from "./ids";
import {
  NATIVE_ARCHIVE_MIME,
  type ArchiveWriteSink,
} from "./nativeArchiveFormat";
import { triggerBrowserFileDownload } from "./browserFileDownload";

export async function pipeArchiveResponseToSink(response: Response, sink: ArchiveWriteSink) {
  if (!response.body) throw new Error("Archive response did not include a readable stream.");
  const reader = response.body.getReader();
  try {
    while (true) {
      const next = await reader.read();
      if (next.done) break;
      await sink.write(next.value);
    }
    await sink.close();
  } catch (error) {
    await reader.cancel(error).catch(() => undefined);
    await sink.abort(error).catch(() => undefined);
    throw error;
  }
}

interface FileSystemWritableLike {
  write(data: BufferSource | Blob | string): Promise<void>;
  close(): Promise<void>;
  abort(reason?: unknown): Promise<void>;
}

interface FileSystemFileHandleLike {
  createWritable(): Promise<FileSystemWritableLike>;
  getFile?(): Promise<File>;
}

interface FileSystemDirectoryHandleLike {
  getFileHandle(name: string, options: { create: true }): Promise<FileSystemFileHandleLike>;
  removeEntry(name: string): Promise<void>;
}

function writableSink(writable: FileSystemWritableLike): ArchiveWriteSink {
  return {
    write: (chunk) => writable.write(Uint8Array.from(chunk).buffer),
    close: () => writable.close(),
    abort: (reason) => writable.abort(reason),
  };
}

export interface StreamedResponseFileType {
  description: string;
  mimeType: string;
  extensions: string[];
}

/**
 * Saves a download's stream, answering once it is saved or the save window
 * was closed without saving ("cancelled"): a caller says it downloaded only
 * on "saved". A save that fails throws.
 */
export async function saveStreamedResponse(
  response: Response,
  suggestedName: string,
  fileType: StreamedResponseFileType,
): Promise<"saved" | "cancelled"> {
  const streamed = await originPrivateFile();
  if (streamed) {
    const { root, tempName, handle, writable } = streamed;
    try {
      await pipeArchiveResponseToSink(response, writableSink(writable));
      const file = await handle.getFile?.();
      if (!file) throw new Error("The browser could not reopen the completed archive.");
      const saved = await triggerBrowserFileDownload(file, suggestedName, {
        revokeAfterMs: 60_000,
        cleanup: () => root.removeEntry(tempName),
      });
      if (saved === "failed") throw new Error("The file couldn't be saved on this device.");
      return saved;
    } catch (error) {
      await root.removeEntry(tempName).catch(() => undefined);
      throw error;
    }
  }
  const globalWithPicker = globalThis as typeof globalThis & {
    showSaveFilePicker?: (options: Record<string, unknown>) => Promise<FileSystemFileHandleLike>;
  };
  if (globalWithPicker.showSaveFilePicker) {
    let writable: FileSystemWritableLike;
    try {
      const handle = await globalWithPicker.showSaveFilePicker({
        suggestedName,
        types: [{
          description: fileType.description,
          accept: { [fileType.mimeType]: fileType.extensions },
        }],
      });
      writable = await handle.createWritable();
    } catch (error) {
      await response.body?.cancel(error).catch(() => undefined);
      throw error;
    }
    await pipeArchiveResponseToSink(response, writableSink(writable));
    return "saved";
  }
  // No file to stream into — a private window's, or a browser whose files
  // can't be written as they come (Safari's in WebKit's private and test
  // windows, 2026-12-02: the export came down and the save failed): the
  // file is read whole and downloaded as one.
  const file = new Blob([await response.blob()], { type: fileType.mimeType });
  const saved = await triggerBrowserFileDownload(file, suggestedName, { revokeAfterMs: 60_000 });
  if (saved === "failed") throw new Error("The file couldn't be saved on this device.");
  return saved;
}

/**
 * A file in the origin's private storage a download streams into, with
 * what writes it; none where the browser has no such storage or refuses
 * it, nothing of the download read yet.
 */
async function originPrivateFile() {
  const storageWithDirectory = navigator.storage as StorageManager & {
    getDirectory?: () => Promise<FileSystemDirectoryHandleLike>;
  };
  if (!storageWithDirectory?.getDirectory) return null;
  let root: FileSystemDirectoryHandleLike | null = null;
  const tempName = `.leafen-export-${newId()}.tmp`;
  try {
    root = await storageWithDirectory.getDirectory();
    const handle = await root.getFileHandle(tempName, { create: true });
    if (typeof handle.createWritable !== "function") throw new TypeError("No writable file.");
    return { root, tempName, handle, writable: await handle.createWritable() };
  } catch {
    await root?.removeEntry(tempName).catch(() => undefined);
    return null;
  }
}

export async function saveNativeArchiveResponse(response: Response, suggestedName: string) {
  return saveStreamedResponse(response, suggestedName, {
    description: i18next.t("common:fileTypes.leafenArchive"),
    mimeType: NATIVE_ARCHIVE_MIME,
    extensions: [".leafen.zip"],
  });
}
