import { request } from "@/apiTransport";
import type { Session } from "@/types";

// Signing a browser in by the person's agent (internal/app/agent_sign_in_requests.go):
// the sign-in screen asks for a short code and polls with its own secret
// until the agent approves, declines or the code runs out, and gives the
// request up when the person leaves it. The approval alone signs nothing
// in: it gives the agent a six-digit number, and the screen that asked
// signs in once that number is entered there (agent_sign_in_number.go).
// The account's switch says whether its agents may approve such a sign-in.

export type AgentSignInStart = { code: string; token: string; expiresAt: number; interval: number };
/** reason: "organization" when the account's organization keeps agents from approving its logins. */
export type AgentSignInWait = { status: "pending" | "approved" | "declined" | "expired"; expiresAt?: number; reason?: "organization" };
/** A number that signed nothing in: wrong with the tries left, the last wrong one, or the request's wait. */
export type AgentSignInNumberAnswer = { status: AgentSignInWait["status"] | "wrong" | "ended"; triesLeft?: number; expiresAt?: number };

export function isAgentSignInWait<Answer extends { status: string }>(value: Session | Answer): value is Answer {
  return "status" in value && !("token" in value);
}

export const agentSignInApi = {
  ask: () => request<AgentSignInStart>("/auth/agent-sign-in", { method: "POST", body: "{}" }),
  poll: (token: string) => request<AgentSignInWait>("/auth/agent-sign-in/poll", { method: "POST", body: JSON.stringify({ token }) }),
  // At the account's sign-in limit, replaceOldestSession ends its oldest sign-in for this one.
  confirm: (token: string, number: string, replaceOldestSession = false) => request<Session | AgentSignInNumberAnswer>(
    "/auth/agent-sign-in/confirm",
    { method: "POST", body: JSON.stringify(replaceOldestSession ? { token, number, replaceOldestSession } : { token, number }) },
  ),
  cancel: (token: string) => request<void>("/auth/agent-sign-in/cancel", { method: "POST", body: JSON.stringify({ token }) }),
  readSetting: (session: Session, signal?: AbortSignal) => request<{ allowed: boolean }>("/account/agent-sign-in", { signal }, session),
  setSetting: (session: Session, allowed: boolean) => request<{ allowed: boolean }>(
    "/account/agent-sign-in", { method: "PUT", body: JSON.stringify({ allowed }) }, session,
  ),
};
