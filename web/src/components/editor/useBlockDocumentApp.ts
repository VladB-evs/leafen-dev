import type { GraphBlock } from "@/contentGraph";
import type { AppOpenedFile } from "@/components/apps/AppFileOpener";
import { useFileDocumentApp, type FileDocumentApp } from "@/components/apps/fileOpenRule";
import type { NativeEditorGraphAdapter } from "./editorRuntimeTypes";

/** A file block's file as an app opens it: editing while the person may change the page. */
export function blockAppFile(adapter: NativeEditorGraphAdapter, block: GraphBlock): AppOpenedFile {
  return {
    workspaceId: adapter.workspaceId, pageId: adapter.pageId, blockId: block.id, fileId: String(block.content.fileId ?? ""),
    name: String(block.content.name ?? ""), contentType: String(block.content.contentType ?? ""), size: Number(block.content.size ?? 0),
    canEdit: !adapter.readOnly,
    version: block.content.sha256 ? `sha256:${String(block.content.sha256)}` : `file:${String(block.content.fileId ?? "")}`,
  };
}

/**
 * The document app for a file block's format, when the person has one, and
 * opening the file with it (fileOpenRule.ts): a reader, or anyone at a
 * phone's width, would otherwise have no block menu to open an HWP with,
 * and its name would open a blank tab.
 */
export function useBlockDocumentApp(adapter: NativeEditorGraphAdapter, block: GraphBlock): FileDocumentApp | undefined {
  const fileId = typeof block.content.fileId === "string" ? block.content.fileId : "";
  return useFileDocumentApp(adapter.session, { name: String(block.content.name ?? ""), contentType: String(block.content.contentType ?? ""), fileId },
    () => blockAppFile(adapter, block));
}
