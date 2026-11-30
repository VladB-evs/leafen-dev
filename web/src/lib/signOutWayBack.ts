import { api } from "@/api";
import type { Session } from "@/types";

/**
 * Whether signing out of this browser asks first: the account has no way
 * back in without it (the server's account state, account_way_back.go: no
 * password with an email, no reset link the server mails, no passkey or
 * sign-in provider, no other device signed in, not the server's
 * administrator), so the one question says what is lost and how to come
 * back. With a way back it goes at once. Unread, it asks as it did when only
 * an email was known: when the account has none.
 */
export async function signOutAsks(session: Session, accountEmail: string | undefined): Promise<boolean> {
  try {
    return !(await api.readAccountState(session)).wayBack;
  } catch {
    return !accountEmail;
  }
}
