// What a page's going does to its requests (lib/pageLeaving.ts). From the
// moment the browser asks the page to go, it cuts off what the page has out
// and refuses what the page asks till the next address shows: WebKit says so
// in the console for each request ("Fetch API cannot load … due to access
// control checks."), Firefox for an answer's body cut off ("Failed to read
// data from the ReadableStream"), and each read failed as if the server were
// away. So a read asked then waits till the page proves to stay, and one cut
// off then goes again once it does: whoever waits on it waits on, quietly,
// and a page that goes takes the wait with it. A change asked then goes as
// one that outlives the page, which the browser lets through, when its body
// is small enough for one.

import { pageGoing, whenPageStays } from "./pageLeaving";
import { isReadRequest } from "./readRequests";

const API_ROOT_PATH = "/api/leafen/v1";
// A request that outlives the page carries 64 KB at most (fetch's keepalive
// limit); a text this many characters long fits even at three bytes each.
const OUTLIVING_TEXT_MOST = 20_000;

const requestOf = (input: RequestInfo | URL) => (typeof Request !== "undefined" && input instanceof Request ? input : null);

/** Whether a request only reads — a GET or a HEAD, or one of the API's reads sent as a POST — and isn't made to outlive the page. */
function onlyReads(input: RequestInfo | URL, init: RequestInit) {
  const request = requestOf(input);
  if ((init.keepalive ?? request?.keepalive) === true) return false;
  const method = (init.method ?? request?.method ?? "GET").toUpperCase();
  if (method === "GET" || method === "HEAD") return true;
  if (method !== "POST") return false;
  try {
    const base = typeof location === "undefined" ? "http://localhost/" : location.href;
    const path = new URL(request?.url ?? String(input), base).pathname;
    const at = path.indexOf(`${API_ROOT_PATH}/`);
    return at >= 0 && isReadRequest(method, path.slice(at + API_ROOT_PATH.length));
  } catch {
    return false;
  }
}

function fitsOutliving(input: RequestInfo | URL, init: RequestInit) {
  if (requestOf(input)) return false;
  const body = init.body;
  return body == null || (typeof body === "string" && body.length <= OUTLIVING_TEXT_MOST);
}

/** How a request goes as the page stands: a read asked while it goes `waits`; a change asked then outlives it. */
export function asPageStands(input: RequestInfo | URL, init: RequestInit): { waits: boolean; init: RequestInit } {
  if (!pageGoing()) return { waits: false, init };
  if (onlyReads(input, init)) return { waits: true, init };
  return { waits: false, init: init.keepalive !== true && fitsOutliving(input, init) ? { ...init, keepalive: true } : init };
}

/** Whether a failed request was a read the page's going cut off, its asker still waiting, that can go again. */
export function readCutAsPageGoes(input: RequestInfo | URL, init: RequestInit, signal?: AbortSignal | null) {
  return pageGoing() && !signal?.aborted && onlyReads(input, init) && !requestOf(input)?.body;
}

/** Whether an answer's body that failed was cut off by the page's going, its asker still waiting. */
export function bodyCutAsPageGoes(signal?: AbortSignal | null) {
  return pageGoing() && !signal?.aborted;
}

/** Settles once the page proves to stay; fails as its asker gives up. */
export function untilPageStays(signal?: AbortSignal | null): Promise<void> {
  const reason = () => signal?.reason ?? new DOMException("Aborted", "AbortError");
  if (signal?.aborted) return Promise.reject(reason());
  return new Promise<void>((resolve, reject) => {
    const stop = () => reject(reason());
    signal?.addEventListener("abort", stop, { once: true });
    void whenPageStays().then(() => {
      signal?.removeEventListener("abort", stop);
      resolve();
    });
  });
}
