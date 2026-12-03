import { useEffect, useState } from "react";
import { api } from "@/api";
import type { MCPConnectionListKeyDays } from "@/mcpConnectionListWire.generated";
import { PERSONAL_ACCESS_TOKEN_LIFETIMES, type PersonalAccessTokenLifetime } from "@/lib/personalAccessTokens";
import type { Session } from "@/types";

/** Each lifetime's days, as the server counts them. */
const LIFETIME_DAYS: Record<PersonalAccessTokenLifetime, number> = { "7d": 7, "30d": 30, "90d": 90, "180d": 180, "1y": 365 };

/**
 * The days an organization holds a key to, from the connection list's
 * `keyDays` (internal/app/mcp_connection_list_key_days.go): for one
 * workspace's key that workspace's, for an agent connection — which reaches
 * all the person's workspaces — the fewest of them; 0 when none holds keys.
 */
export function heldKeyDays(keyDays: MCPConnectionListKeyDays[] | undefined, workspaceId?: string) {
  const held = (keyDays ?? []).filter((entry) => !workspaceId || entry.workspaceId === workspaceId).map((entry) => entry.days);
  return held.length ? Math.min(...held) : 0;
}

/** The lifetimes a key may be given where keys are held to `days` (0: all); the shortest stays when none fits. */
export function keyLifetimesWithin(days: number): PersonalAccessTokenLifetime[] {
  const within = PERSONAL_ACCESS_TOKEN_LIFETIMES.filter((lifetime) => !days || LIFETIME_DAYS[lifetime] <= days);
  return within.length ? within : [PERSONAL_ACCESS_TOKEN_LIFETIMES[0]];
}

/** The lifetime chosen if it is offered, else the longest offered: what a key made now gets. */
export function keyLifetimeOffered(chosen: PersonalAccessTokenLifetime, days: number): PersonalAccessTokenLifetime {
  const offered = keyLifetimesWithin(days);
  return offered.includes(chosen) ? chosen : offered[offered.length - 1];
}

/**
 * The days an organization of any of the person's workspaces — or of the one
 * named — holds keys to, read once as a screen that makes a key opens: what
 * an agent connection, or a token of that workspace, made there gets at
 * most. 0 until read, or when none holds keys.
 */
export function useHeldKeyDays(session: Session, workspaceId?: string) {
  const [days, setDays] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    void api.listMCPConnections(session, undefined, 1, controller.signal)
      .then((page) => { if (!controller.signal.aborted) setDays(heldKeyDays(page.keyDays, workspaceId)); }, () => undefined);
    return () => controller.abort();
  }, [session, workspaceId]);
  return days;
}
