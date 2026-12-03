import { isPublicAnonymousPath, isPublicFormPath } from "./router";

const REAUTH_RETURN_PATH_KEY = "leafen:auth:reauth-return-to";

interface ReauthReturnPathRecord {
  userId: string;
  path: string;
}

function privateRelativePath(value: unknown): string | null {
  if (typeof value !== "string" || !value.startsWith("/")) return null;
  if (value.startsWith("//") || value.startsWith("/\\")) return null;
  try {
    const parsed = new URL(value, "https://leafen.invalid");
    if (parsed.origin !== "https://leafen.invalid") return null;
    if (parsed.pathname.startsWith("/auth/")) return null;
    // The root alone is home, no place of its own. Its query names one — a
    // workspace (lib/workspaceAddress.ts), a teamspace's settings, a peeked
    // page — which a link opened signed out keeps through the sign-in, as a
    // page's address does (2026-12-02: the "added you to a workspace" email
    // and notice opened the workspace last shown). What comes after "#" on
    // the root is a sign-in's own (an invitation, a handoff), not a place.
    if (parsed.pathname === "/") return parsed.search ? `/${parsed.search}` : null;
    // A form's link is a place to come back to: signed in, it opens as a page of the app.
    if (isPublicAnonymousPath(parsed.pathname) && !isPublicFormPath(parsed.pathname)) return null;
    return `${parsed.pathname}${parsed.search}${parsed.hash}`;
  } catch {
    return null;
  }
}

function shownPlace() {
  return privateRelativePath(`${window.location.pathname}${window.location.search}${window.location.hash}`);
}

// A sign-in through a provider (Google, OIDC, a company's SAML) leaves this
// page for the provider's and comes back at its own return address: the
// place the sign-in screen showed goes over that one round trip twice — with
// the sign-in's request to the server, which hands it back on the return
// address as "place" (internal/app/auth_provider_place.go), and with this
// tab. The server's copy outlasts a return to another of its addresses: one
// started at localhost or a LAN address comes back to the public address,
// whose tab storage is another's; the tab's copy covers a refusal that comes
// back before the server found the request. It is taken as the page loads
// and kept only by a load that is the provider's return — a sign-in given up
// on (the browser's Back, another address typed) leaves nothing for a later
// one.
const PROVIDER_DEPARTURE_KEY = "leafen:auth:provider-departure";
const PROVIDER_RETURN_PATHS = new Set(["/auth/callback", "/auth/saml/callback"]);
const PROVIDER_PLACE_PARAM = "place";

/** The address this load came to when it is a provider's return, else null. */
function providerReturnLoad(): URL | null {
  // Where the page loaded, which a refused return has already left (initialAuthEntry.ts).
  let loaded: URL | null = null;
  try {
    const entry = window.performance?.getEntriesByType?.("navigation")[0];
    if (entry?.name) loaded = new URL(entry.name);
  } catch {
    loaded = null;
  }
  try {
    // The address bar's, then.
    loaded ??= new URL(`${window.location.pathname}${window.location.search}`, "https://leafen.invalid");
  } catch {
    return null;
  }
  return PROVIDER_RETURN_PATHS.has(loaded.pathname) ? loaded : null;
}

/** The return address shows no place of its own once read. */
function dropPlaceFromAddress() {
  const { pathname, search, hash } = window.location;
  if (!PROVIDER_RETURN_PATHS.has(pathname)) return;
  const query = new URLSearchParams(search);
  if (!query.has(PROVIDER_PLACE_PARAM)) return;
  query.delete(PROVIDER_PLACE_PARAM);
  const rest = query.toString();
  try {
    window.history.replaceState(window.history.state, "", `${pathname}${rest ? `?${rest}` : ""}${hash}`);
  } catch {
    // The address keeps it; the place was read all the same.
  }
}

function takeProviderDeparture(): string | null {
  if (typeof window === "undefined") return null;
  const returned = providerReturnLoad();
  const carried = privateRelativePath(returned?.searchParams.get(PROVIDER_PLACE_PARAM));
  dropPlaceFromAddress();
  try {
    const kept = window.sessionStorage.getItem(PROVIDER_DEPARTURE_KEY);
    window.sessionStorage.removeItem(PROVIDER_DEPARTURE_KEY);
    return returned ? carried ?? privateRelativePath(kept) : null;
  } catch {
    return carried;
  }
}

/** The provider's start address with the place, for the server to hand back. */
function withProviderPlace(url: string, place: string | null) {
  if (!place) return url;
  const hashAt = url.indexOf("#");
  const address = hashAt < 0 ? url : url.slice(0, hashAt);
  const hash = hashAt < 0 ? "" : url.slice(hashAt);
  return `${address}${address.includes("?") ? "&" : "?"}${PROVIDER_PLACE_PARAM}=${encodeURIComponent(place)}${hash}`;
}

let providerDeparture = takeProviderDeparture();

/**
 * Leaves for a provider's sign-in at `url`, the place this sign-in started
 * from going with its request and with the tab: the place the screen shows,
 * else the one this load came back with (a provider that refused, tried
 * again).
 */
export function leaveForSignInProvider(url: string) {
  const place = shownPlace() ?? providerDeparture;
  try {
    if (place) window.sessionStorage.setItem(PROVIDER_DEPARTURE_KEY, place);
    else window.sessionStorage.removeItem(PROVIDER_DEPARTURE_KEY);
  } catch {
    // Without storage the server's copy brings the place back.
  }
  window.location.assign(withProviderPlace(url, place));
}

/**
 * The person signed out on purpose: no place is kept for the next sign-in,
 * which opens the start page, as a first one does (useStartPage); their other
 * tabs learn it was asked for from lib/signOutMarks.ts.
 */
export function forgetReauthReturnPathForSignOut() {
  if (typeof window === "undefined") return;
  providerDeparture = null;
  try {
    window.sessionStorage.removeItem(REAUTH_RETURN_PATH_KEY);
    window.sessionStorage.removeItem(PROVIDER_DEPARTURE_KEY);
  } catch {
    // Without storage the sign-in screen's own address, the root, is the place.
  }
}

export function rememberReauthReturnPath(userId: string) {
  if (typeof window === "undefined") return;
  const normalizedUserId = userId.trim();
  const path = shownPlace();
  try {
    if (!normalizedUserId || !path) {
      window.sessionStorage.removeItem(REAUTH_RETURN_PATH_KEY);
      return;
    }
    const record: ReauthReturnPathRecord = { userId: normalizedUserId, path };
    window.sessionStorage.setItem(REAUTH_RETURN_PATH_KEY, JSON.stringify(record));
  } catch {
    // Restricted storage falls back to the ordinary workspace-home route.
  }
}

/**
 * Where the sign-in under way goes on: a link opened on the sign-in screen
 * names its place, over the place a renewed sign-in left.
 */
export function returnAfterSignInTo(path: string) {
  if (typeof window === "undefined") return;
  const place = privateRelativePath(path);
  if (!place) return;
  window.history.replaceState(null, "", place);
  try {
    const record = JSON.parse(window.sessionStorage.getItem(REAUTH_RETURN_PATH_KEY) ?? "null") as Partial<ReauthReturnPathRecord> | null;
    if (record?.userId) window.sessionStorage.setItem(REAUTH_RETURN_PATH_KEY, JSON.stringify({ userId: record.userId, path: place }));
  } catch {
    // The address the sign-in screen shows keeps the place.
  }
}

function consumeReauthReturnPath(userId: string) {
  if (typeof window === "undefined") return "/";
  let raw: string | null = null;
  try {
    raw = window.sessionStorage.getItem(REAUTH_RETURN_PATH_KEY);
    window.sessionStorage.removeItem(REAUTH_RETURN_PATH_KEY);
  } catch {
    return "/";
  }
  if (!raw) return "/";
  try {
    const record = JSON.parse(raw) as Partial<ReauthReturnPathRecord>;
    if (record.userId !== userId.trim()) return "/";
    return privateRelativePath(record.path) ?? "/";
  } catch {
    return "/";
  }
}

/**
 * Where a sign-in goes on: the address a renewed sign-in left, else the
 * private address the person opened while signed out (a page, an app's
 * place), else the one a provider's sign-in left from, else home — as a link
 * opened before signing in keeps its place.
 */
export function signInReturnPath(userId: string) {
  const returned = consumeReauthReturnPath(userId);
  const departed = providerDeparture;
  providerDeparture = null;
  if (returned !== "/" || typeof window === "undefined") return returned;
  return shownPlace() ?? departed ?? "/";
}
