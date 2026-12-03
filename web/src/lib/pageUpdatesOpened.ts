import { useSidebarLayout } from "@/components/shell/AppShell";
import { opensPageUpdates } from "./pageAnalyticsPanelService";
import { usePageCommentAccess } from "./pageActionAccessContext";

/**
 * Whether the page's "…" offers its updates to this reader: one who may edit
 * it, and on a phone one who may comment on it too (opensPageUpdates).
 */
export function useOpensPageUpdates(pageId: string, canEdit: boolean): boolean {
  const { phone } = useSidebarLayout(true);
  const comments = usePageCommentAccess(pageId, phone && !canEdit);
  return opensPageUpdates(canEdit, phone && comments === true);
}
