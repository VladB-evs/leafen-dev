import { useEffect, useRef } from "react";
import i18next from "i18next";
import { copyText } from "@/lib/copyText";
import { useOptionalProductToast } from "@/lib/productToast";
import type { CommentDraftSource } from "./commentDraftStore";
import { commentDraftEmpty, spansToPlainTextSafe } from "./commentModel";

// How much of the words the notice shows; the copy takes them whole.
const SHOWN_WORDS = 140;

/**
 * Commenting on the page ending while words are being written — its share
 * turned to "can view" meanwhile — takes its comment boxes away as the page
 * turns read-only, but not the words: they stay in their stores and come back
 * in the boxes should commenting come back, and a notice that stays until it
 * is closed says why the boxes went, shows the start of the words and copies
 * them whole (2026-12-02: a long reply vanished with its box, and Enter then
 * sent nothing without a word).
 */
export function useCommentDraftsKeptOnEnd(canComment: boolean | undefined, drafts: () => readonly CommentDraftSource[]) {
  const toast = useOptionalProductToast();
  const was = useRef(canComment);
  const read = useRef(drafts);
  read.current = drafts;
  useEffect(() => {
    const before = was.current;
    was.current = canComment;
    if (before !== true || canComment !== false || !toast) return;
    const words = read.current().map((draft) => draft.get()).filter((spans) => !commentDraftEmpty(spans))
      .map((spans) => spansToPlainTextSafe(spans).trim()).filter(Boolean);
    if (!words.length) return;
    const text = words.join("\n\n");
    const shown = text.length > SHOWN_WORDS ? `${text.slice(0, SHOWN_WORDS).trimEnd()}…` : text;
    toast.notify(i18next.t("commentsPanel:draft.commentingEnded"), "default", {
      label: i18next.t("commentsPanel:draft.copyWords"),
      icon: "none",
      autoDismissMs: null,
      dismissible: true,
      onClick: async () => {
        if (await copyText(text)) toast.notify(i18next.t("common:copiedToClipboard"), "success");
      },
    }, "none", `“${shown}”`);
  }, [canComment, toast]);
}
