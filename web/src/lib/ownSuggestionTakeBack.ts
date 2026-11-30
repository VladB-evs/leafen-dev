import type { CommentService } from "./commentService";

/**
 * Rejects the person's own open suggestion the page's comments hold, as
 * their undo in suggesting mode takes back one an edit started; false when
 * it is not there or already settled.
 */
export async function takeBackOwnSuggestion(service: CommentService, pageId: string, suggestionId: string) {
  const comment = service.getSnapshot(pageId).comments.find((item) => item.id === suggestionId);
  if (!comment || comment.resolved) return false;
  await service.settle(pageId, comment, "reject");
  return true;
}
