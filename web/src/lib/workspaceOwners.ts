import { request } from "@/apiTransport";
import type { Session } from "@/types";

type WorkspaceOwnerChange = { workspaceId: string; userId: string; owner: boolean; changed: boolean };

/**
 * Makes a member an owner of the workspace beside its other owners, or an
 * owner a member again: the server keeps one owner at least, and the owner it
 * names, made a member, hands it to another owner (workspace_owner_members.go).
 */
export async function setWorkspaceMemberOwner(session: Session, workspaceId: string, userId: string, owner: boolean, signal?: AbortSignal) {
  const result = await request<WorkspaceOwnerChange>(
    `/workspaces/${encodeURIComponent(workspaceId)}/members/${encodeURIComponent(userId)}/owner`,
    { method: "PUT", body: JSON.stringify({ owner }), signal }, session,
  );
  if (result.userId !== userId || result.owner !== owner) throw new Error("Invalid workspace owner response.");
}
