import type { Workspace } from "@/types";

/**
 * The workspaces the person is only a guest of, one waiting to be a member
 * included, as the start-up read says. The server lists the databases to link
 * or relate to for members alone, so a guest's are asked for none
 * (databaseContainersApi): their windows show no sources rather than a failed
 * read.
 */
let guestOf: ReadonlySet<string> = new Set();

export function noteGuestWorkspaces(workspaces: readonly Pick<Workspace, "id" | "guest">[] = []) {
  guestOf = new Set(workspaces.filter(({ guest }) => guest).map(({ id }) => id));
}

export function guestWorkspace(workspaceId: string) {
  return guestOf.has(workspaceId);
}
