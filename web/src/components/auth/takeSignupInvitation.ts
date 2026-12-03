import { api } from "@/api";
import { isPageBusyRefusal } from "@/lib/pageBusy";
import { requestWorkspaceOpen } from "@/lib/profileRegistry";
import { dropSignupInvitationFromAddress } from "@/lib/signupInvitation";
import type { Session } from "@/types";

/**
 * A guest invite link (pgl_, page_guest_links.go) taken by any account signed
 * in, which it lets into its pages; an email invitation's link taken by the
 * signed-in account that holds its address (2026-11-11: an account made before a page was shared with its
 * address met "사용 권한 없음") or holds none, which takes it, as Notion's invitation lets an existing
 * account in: the server proves the address by the link's token and lets the
 * account into what the address was invited to; an invitation by name (nin_)
 * taken by the signed-in account it names, its name holding the invitation's or held by it, which joins its workspace
 * (2026-12-02: an account on the server had no way to use one). Says where to
 * go — the page a page's invitation shares; the workspace it let the account
 * into otherwise, which the app then opens on (lib/profileRegistry.ts) — or
 * null where the invitation isn't the account's, which is then said as before
 * (SignedInLinkNotice.tsx); refused hears why the take was refused, for a
 * link whose page is held a while.
 */
export async function takeSignupInvitation(
  session: Session, token: string, refused?: (caught: unknown) => void,
): Promise<{ pageId?: string; workspaceId?: string } | null> {
  if (!token.startsWith("inv_") && !token.startsWith("pgl_") && !token.startsWith("nin_")) return null;
  try {
    const taken = await api.takeSignupInvitation(session, token);
    dropSignupInvitationFromAddress();
    // Asked for, as a switch asks: the next start opens it once the list holds it, whatever it showed before.
    if (taken.workspaceId && !taken.pageId) requestWorkspaceOpen(taken.workspaceId);
    return taken;
  } catch (caught) {
    refused?.(caught);
    return null;
  }
}

/**
 * takeSignupInvitation as an account signs in with the invitation's link in
 * the address (AuthGate.tsx): a guest invite link one of whose pages an
 * operation holds a while isn't taken, and the app opens again signed in at
 * returnPath with the link, where its card says so and to open it again once
 * that's done (SignedInLinkNotice.tsx) — true then, the page already going
 * there (2026-11-23: signing in through such a link went in without the page
 * and without a word). An invitation by name the account couldn't take
 * (written for another name, used meanwhile) opens again with its link the
 * same way, its card saying whose it is or why it ended, rather than the
 * account's own workspace without a word (2026-12-02).
 */
export async function takeSignupInvitationSigningIn(session: Session, token: string, returnPath: string): Promise<boolean> {
  let held = false, unusedByName = false;
  await takeSignupInvitation(session, token, (caught) => { held = isPageBusyRefusal(caught); unusedByName = token.startsWith("nin_"); });
  if (!held && !unusedByName) return false;
  // Loaded again, as the address may differ from the one on screen by its hash alone.
  window.history.replaceState(null, "", `${returnPath.split("#")[0]}#invitation=${encodeURIComponent(token)}`);
  window.location.reload();
  return true;
}
