import { CommentsPanel, type CommentsPanelProps } from "../CommentsPanel";
import { commentsPanelAsks, commentsPanelKey, type OpenCommentsDetail } from "../comments/commentPanelEvents";

type Asked = keyof ReturnType<typeof commentsPanelAsks>;

/**
 * A database page's discussions, opened as its body asked (DatabaseRowPage's
 * OPEN_COMMENTS_EVENT) — a row's page on its own, in a view's peek, or a
 * template being edited. The panel reads the opening as a page's does
 * (commentsPanelAsks): one opened at a comment's address leaves its thread
 * without a ring and, loaded or at a copied link, chooses its block with no
 * field given the caret; the words a phone's tools quote take no pending
 * mark; a simple table's rows open their discussions with it.
 */
export function RowPageCommentsPanel({ detail, rowId, ...panel }: Omit<CommentsPanelProps, Asked | "rowId"> & {
  /** What the opening asked; none for the row's discussions as they are. */
  detail?: OpenCommentsDetail;
  rowId: string;
}) {
  const asked = detail ?? { pageId: rowId };
  return <CommentsPanel key={commentsPanelKey(asked)} {...commentsPanelAsks(asked)} rowId={rowId} {...panel} />;
}
