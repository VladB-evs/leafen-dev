import { createContext, createElement, useContext, type ReactNode } from "react";

// The page a discussion is on, where it isn't the page its comments are kept
// on: a database row's own page, whose comments are kept on the page holding
// the database. A comment box's "@" asks whether the people it offers would
// be told on this page, and invites to it (mentionInvite.ts), so a guest the
// row's page alone is shared with isn't offered an invite to the database.
const CommentPageContext = createContext<string | undefined>(undefined);

export function useCommentPage() {
  return useContext(CommentPageContext);
}

/** What's drawn, its comment boxes on `page`. */
export function onCommentPage(page: string, node: ReactNode) {
  return createElement(CommentPageContext.Provider, { value: page }, node);
}
