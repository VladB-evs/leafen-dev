import { useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useTranslation } from "react-i18next";
import type { CommentAttachment } from "@/commentWire.generated";
import { DotsHorizontal, DownloadCircleIcon, FileText, OpenInNew, Trash } from "@/icons/leafen";
import { filePreviewWidth, useWorkspaceFile, useWorkspaceFileUrl } from "@/lib/fileUrls";
import { useImageLoadFailure } from "@/lib/imageLoadFailure";
import { nativeWorkspaceFileLocator } from "@/lib/workspaceFileTransport";
import { placeAtPoint, popoverBackdropStyle, popoverPlacementStyle, usePopoverPlacement } from "@/lib/popoverPlacement";
import { NativeMenuItem, useNativeMenu } from "@/lib/nativeMenu";
import { RowMenuEditedFoot } from "../RowMenuEditedFoot";
import { formatFileSize } from "../database/files";
import { ImageLoadFailure } from "../editor/ImageLoadFailure";
import { HoverTip } from "../IconTipButton";
import styles from "./CommentAttachments.module.css";
import { CommentAttachmentSlider } from "./CommentAttachmentSlider";
import { CommentPictureView } from "./CommentPictureView";
import { triggerBrowserLinkDownload } from "@/lib/browserFileDownload";
import { useFileOpening } from "@/components/apps/fileOpenRule";
import { useProductPages } from "@/components/product/productPagesContext";
import { inlineStartX } from "@/lib/readingDirection";
import { fieldEnter } from "@/lib/fieldKeyBoundary";

function openFile(url: string) {
  if (url) window.open(url, "_blank", "noopener,noreferrer");
}

function downloadFile(url: string, name: string) {
  if (url) void triggerBrowserLinkDownload(url, name);
}

/**
 * A comment's files after its text, as Notion's (seen 2026-09-30; laid out
 * as seen 2026-11-29 in Chrome at 1440, dpr 1): its pictures first — up to
 * three under each other, each whole within 240 square; four as 48 squares
 * cut to fill on one line, 4 apart; from five the first three so and the
 * fourth under a "+N" naming the rest — then its other files' chips on one
 * sliding line, each in a frame 6 wide (CommentAttachmentSlider). A picture,
 * or the "+N" from the fourth, opens the comment's pictures in the picture
 * view (CommentPictureView); a chip, with its name and size, opens by the
 * one rule a file opens by (fileOpenRule.ts) — Leafen's preview of a Word,
 * Excel, PowerPoint or PDF file, as Notion's opens its preview (seen
 * 2026-11-29, a Word and a PDF file, two tabs) with its "페이지에 추가", with
 * no app, which has no place to save a comment's file back to — else
 * downloads, and its "…"
 * offers deleting it from the comment (the comment's writer), viewing the
 * original and downloading.
 */
export function CommentAttachmentList({ comment, attachments, canRemove, editor, onRemove }: {
  /** The comment holding the files, for its preview's "페이지에 추가". */
  comment: CommentPlace;
  attachments?: readonly CommentAttachment[];
  canRemove: boolean;
  editor?: CommentFileEditor;
  onRemove: (fileId: string) => void;
}) {
  const [viewing, setViewing] = useState<number | null>(null);
  if (!attachments?.length) return null;
  const pictures = attachments.filter((file) => file.contentType.startsWith("image/"));
  const files = attachments.filter((file) => !file.contentType.startsWith("image/"));
  const small = pictures.length > 3;
  const rest = pictures.length > 4 ? pictures.length - 3 : 0;
  const faces = (small ? pictures.slice(0, 4) : pictures).map((file, index) => (
    <CommentImage key={file.id} file={file} small={small} rest={index === 3 ? rest : 0} onOpen={() => setViewing(index)} />
  ));
  return (
    <div className={styles.list} data-comment-attachments>
      {pictures.length ? <div className={small ? styles.pictureRow : styles.pictures}>{faces}</div> : null}
      {viewing !== null && pictures.length ? (
        <CommentPictureView pictures={pictures} at={viewing} onStep={setViewing} onClose={() => setViewing(null)} />
      ) : null}
      {files.length ? (
        <CommentAttachmentSlider>
          {files.map((file) => (
            <span key={file.id} className={styles.chipFrame}>
              <CommentFileChip comment={comment} file={file} canRemove={canRemove} editor={editor} onRemove={() => onRemove(file.id)} />
            </span>
          ))}
        </CommentAttachmentSlider>
      ) : null}
    </div>
  );
}

// A picture that couldn't be loaded shows the page's failure state at the
// picture's size, as an image in Notion's pages and feed does (seen
// 2026-10-21); Notion's own comment files don't go missing. The fourth of
// five or more carries "+N" over it, white bold on a 40% black veil (seen
// 2026-11-29), and is named by it.
function CommentImage({ file, small, rest, onOpen }: { file: CommentAttachment; small: boolean; rest: number; onOpen: () => void }) {
  const { t } = useTranslation("commentsPanel");
  const shown = useWorkspaceFile(nativeWorkspaceFileLocator(file.id), ["data:image/"], { width: filePreviewWidth(small ? 48 : 240) });
  const url = shown.url;
  const failure = useImageLoadFailure(url, shown.failedStatus);
  if (failure.failed) {
    return (
      <div className={styles.imageFailed} data-small={small || undefined} title={file.name} data-comment-attachment={file.id}>
        <ImageLoadFailure url={url} refused={shown.failedStatus} />
      </div>
    );
  }
  if (!url) return <span className={styles.imagePlaceholder} data-small={small || undefined} data-comment-attachment={file.id} aria-hidden="true" />;
  return (
    <button type="button" className={styles.picture} data-small={small || undefined} onClick={onOpen}
      aria-label={rest ? t("attachments.morePictures", { count: rest }) : undefined} aria-haspopup="dialog">
      <img className={styles.image} data-small={small || undefined} src={url} alt={file.name} title={rest ? undefined : file.name}
        data-comment-attachment={file.id} onError={failure.fail} />
      {rest ? <span className={styles.morePictures} aria-hidden="true">+{rest}</span> : null}
    </button>
  );
}

/** Who put a comment's files there and when: its writer, as Notion's file menu foot. */
/** Who wrote a comment's file in; `bot` for a connection, named alone on its face, as an integration's edit is. */
export type CommentFileEditor = { id: string; name: string; at?: string | null; bot?: boolean };

/** Where a comment is: its ID, its page (a database page's own) and workspace. */
export type CommentPlace = { id: string; pageId: string; workspaceId: string };

function CommentFileChip({ comment, file, canRemove, editor, onRemove }: {
  comment: CommentPlace;
  file: CommentAttachment;
  canRemove: boolean;
  editor?: CommentFileEditor;
  onRemove: () => void;
}) {
  const { t } = useTranslation("commentsPanel");
  const url = useWorkspaceFileUrl(nativeWorkspaceFileLocator(file.id));
  const session = useProductPages()?.session;
  const opening = useFileOpening({ session, file: { name: file.name, contentType: file.contentType, fileId: file.id },
    preview: session && url ? { resolve: async () => url, download: () => downloadFile(url, file.name),
      pageId: comment.pageId, workspaceId: comment.workspaceId, commentFile: { commentId: comment.id, fileId: file.id } } : null });
  const press = () => (opening ? opening.open() : downloadFile(url, file.name));
  // Opened where it was pressed, as Notion's file menu (seen 2026-11-06);
  // from the keyboard, under its "…".
  const [menuAt, setMenuAt] = useState<{ x: number; y: number } | null>(null);
  const menuOpen = menuAt !== null;
  const host = useRef<HTMLDivElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const close = () => setMenuAt(null);
  const place = usePopoverPlacement(menuRef, menuAt ? (size, viewport) => placeAtPoint(menuAt, size, viewport) : null,
    [menuAt], undefined, { kind: "menu", onEscape: close, onOutsidePress: close, inside: () => [host.current] });
  // As Notion's: "파일", then 삭제 in the menu's own color with "Del", 원본
  // 보기 and 다운로드 with their marks, and under a line who put it there
  // and when.
  const actions = [
    ...(canRemove ? [{ id: "delete", label: t("attachments.delete"), icon: <Trash size="regular" aria-hidden="true" />, hint: "Del", choose: onRemove }] : []),
    { id: "view", label: t("attachments.viewOriginal"), icon: <OpenInNew size="regular" aria-hidden="true" />, hint: "", choose: () => openFile(url) },
    { id: "download", label: t("attachments.downloadItem"), icon: <DownloadCircleIcon size="regular" aria-hidden="true" />, hint: "", choose: () => downloadFile(url, file.name) },
  ];
  const picker = useNativeMenu({ items: actions, open: menuOpen, menuRef, label: t("attachments.file"), quietOnPointer: true,
    keyOf: item => item.id, textOf: item => item.label, onAction: item => { close(); item.choose(); } });

  return (
    <div ref={host} className={styles.chip} role="button" tabIndex={0} data-comment-attachment={file.id}
      aria-label={opening ? t("file.previewNamed", { ns: "blockItem", fileName: file.name }) : t("attachments.download", { name: file.name })}
      aria-haspopup={opening ? "dialog" : undefined}
      onClick={press}
      onKeyDown={(event) => {
        if (event.target !== event.currentTarget || (!fieldEnter(event) && event.key !== " ")) return;
        event.preventDefault();
        press();
      }}>
      <span className={styles.chipIconBox}><FileText size="regular" aria-hidden="true" /></span>
      <span className={styles.chipText}>
        <HoverTip label={file.name} placement="top" className={styles.chipName}>{file.name}</HoverTip>
        <span className={styles.chipSize}>{formatFileSize(file.size)}</span>
      </span>
      <button type="button" className={styles.more} aria-haspopup="menu" aria-expanded={menuOpen}
        aria-label={t("attachments.more", { name: file.name })}
        onClick={(event) => {
          event.stopPropagation();
          if (menuOpen) { close(); return; }
          const box = event.currentTarget.getBoundingClientRect();
          setMenuAt(event.detail === 0 ? { x: inlineStartX(box, 0, event.currentTarget), y: box.bottom + 4 } : { x: event.clientX, y: event.clientY + 1 });
        }}>
        <DotsHorizontal size="regular" aria-hidden="true" />
      </button>
      {menuOpen && typeof document !== "undefined" ? createPortal(
        <>
          <button type="button" className={styles.menuBackdrop} style={popoverBackdropStyle(place)} tabIndex={-1}
            aria-label={t("actions.closeMenu")} onClick={close} />
          <div {...picker.menuProps} ref={menuRef} className={styles.menu} style={popoverPlacementStyle(place)}
            onKeyDown={(event) => {
              // "Del" deletes it from the comment, as the menu says.
              if (canRemove && (event.key === "Delete" || event.key === "Backspace")) {
                event.preventDefault(); close(); onRemove(); return;
              }
              picker.menuProps.onKeyDown?.(event);
            }}>
            <div className={styles.menuLabel}>{t("attachments.file")}</div>
            {actions.map(item => <NativeMenuItem key={item.id} state={picker.state} itemKey={item.id} className={styles.menuItem}>
              {({ labelProps }) => <>{item.icon}<span {...labelProps}>{item.label}</span>{item.hint ? <span className={styles.menuHint}>{item.hint}</span> : null}</>}
            </NativeMenuItem>)}
            {editor ? <RowMenuEditedFoot name={editor.name} editorId={editor.id} at={editor.at} marker="comment-file-foot"
              via={editor.bot ? { name: editor.name, integration: true } : undefined} /> : null}
          </div>
        </>,
        document.body,
      ) : null}
    </div>
  );
}
