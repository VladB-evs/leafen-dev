import type { Page, Workspace } from "@/types";

/**
 * Where private pages may go, as the server decides it, so nothing offers a
 * place it refuses. A member makes private pages and moves or imports pages
 * into them, unless restricted and their organization keeps them from making
 * them: then they keep the ones they have. A guest makes none, but one
 * waiting to be a member, where the organization lets them, makes private
 * pages meanwhile and moves their own around in them, moving none in.
 */
type PlaceRole = Pick<Workspace, "guest" | "pendingPrivatePages" | "noPrivatePages"> | null | undefined;

/** Whether the person may make a new private page there. */
export function makesPrivatePages(workspace: PlaceRole) {
  return workspace?.guest ? workspace.pendingPrivatePages === true : workspace?.noPrivatePages !== true;
}

/** Whether pages from elsewhere move, or are imported, into their private pages. */
export function takesPrivatePages(workspace: PlaceRole) {
  return !workspace?.guest && workspace?.noPrivatePages !== true;
}

/**
 * Whether one of their own private pages may move to the top of their private
 * pages from where it is: under another of them, or among the top ones.
 */
export function ownPrivatePageMovesToTop(workspace: PlaceRole, page: Pick<Page, "parentId">) {
  return makesPrivatePages(workspace) || !page.parentId;
}

/**
 * Whether the private pages' top won't take a page, or a copy of it, from
 * where it is: the sidebar draws no drop line there for one it won't.
 */
export function privateTopClosedTo(workspace: PlaceRole, sharedPageIds: ReadonlySet<string>) {
  return (page: Pick<Page, "id" | "parentId" | "teamspaceId">, copy: boolean) => {
    if (takesPrivatePages(workspace)) return false;
    const own = !page.teamspaceId && !sharedPageIds.has(page.id);
    return copy || !own || !ownPrivatePageMovesToTop(workspace, page);
  };
}
