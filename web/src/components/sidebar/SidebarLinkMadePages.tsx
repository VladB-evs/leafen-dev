import { useTranslation } from "react-i18next";
import { PageIconGlyph } from "@/components/page/PageIcon";
import { untitledPageDisplayTitle } from "@/lib/pageTitle";
import { useLinkMadePages, type LinkMadePage } from "./linkMadePages";
import { PageTreeItem } from "./PageTreeItem";
import { usePageTreeRowContext } from "./pageTreeContext";
import { treeEmptyChildrenIndent, treeRowIndent } from "./pageTreeIndent";
import { usePageTreeSelection } from "./pageTreeRowStore";
import { styles as treeStyles } from "./sidebarStyles";

const samePages = (left: readonly LinkMadePage[], right: readonly LinkMadePage[]) => (
  left.length === right.length && left.every((page, index) => page === right[index])
);

/**
 * What stands under an open page link's row at `depth`: the pages made with
 * the row's "+" — each a line from the press, its row once it is made, while
 * it stays in the linked page — and with none, a line saying no pages are
 * inside, whatever the linked page holds.
 */
export function SidebarLinkMadePages({ linkBlockId, targetPageId, workspaceId, depth }: {
  linkBlockId: string; targetPageId: string; workspaceId: string; depth: number;
}) {
  const { t } = useTranslation("pageTreeItem");
  const { store } = usePageTreeRowContext();
  const made = useLinkMadePages(linkBlockId);
  const shown = usePageTreeSelection(store, (state) => made.filter(({ pageId }) => {
    const page = pageId ? state.pagesById[pageId] : undefined;
    return !pageId || Boolean(page && page.parentId === targetPageId && !page.inTrash && !page.archivedAt);
  }), samePages);
  if (shown.length === 0) {
    return (
      <div className={treeStyles.treeEmptyChildren} style={{ paddingInlineStart: treeEmptyChildrenIndent(depth) }}
        data-tree-empty-children="true" aria-hidden="true">{t("noPagesInside")}</div>
    );
  }
  const unmade = { id: "", workspaceId, icon: "", iconType: "none" as const, kind: "page" as const, hasContent: false };
  return <>{shown.map(({ key, pageId }) => (pageId ? <PageTreeItem key={key} pageId={pageId} depth={depth + 1} listCopy="link" /> : (
    <div key={key} className={treeStyles.treeRow} role="treeitem" aria-level={depth + 2} aria-busy="true" data-tree-link-pending="true"
      style={{ paddingInlineStart: treeRowIndent(depth + 1) }}>
      <span className={treeStyles.treeLeading} aria-hidden="true">
        <span className={treeStyles.treeIcon}><PageIconGlyph page={unmade} size={18} /></span>
      </span>
      <span className={treeStyles.treeTitle}>{untitledPageDisplayTitle("page")}</span>
    </div>
  )))}</>;
}
