import { request } from "./apiTransport";
import type { DatabaseContainerPickerResponse } from "./lib/databaseContainerPicker";
import { guestWorkspace } from "./lib/guestWorkspaces";
import type { Session } from "./types";

/** The databases a page, a block or a relation can link to; a guest's workspace lists none (guestWorkspaces). */
export function createDatabaseContainersApi() {
  return {
    databaseContainerSources: (
      session: Session,
      workspaceId: string,
      queryValue: string,
      // `first`: sources to list before the rest, as a block's own under "추천"; `addsRows`: only those rows may be added to (no People), as a new database's starter asks.
      options: { cursor?: string; limit?: number; signal?: AbortSignal; first?: readonly string[]; addsRows?: boolean } = {},
    ): Promise<DatabaseContainerPickerResponse> => {
      if (guestWorkspace(workspaceId)) return Promise.resolve({ items: [] });
      const query = new URLSearchParams({
        q: queryValue,
        limit: String(options.limit ?? 25), ...(options.addsRows ? { adds: "rows" } : {}),
      });
      if (options.cursor) query.set("cursor", options.cursor);
      if (options.first?.length) query.set("first", options.first.join(","));
      return request<DatabaseContainerPickerResponse>(
        `/workspaces/${encodeURIComponent(workspaceId)}/database-containers?${query}`,
        { signal: options.signal },
        session,
      );
    },
  };
}
