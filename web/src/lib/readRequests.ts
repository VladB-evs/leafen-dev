import { READS_SENT_AS_POSTS } from "./readsSentAsPosts.generated";

// Whether a request reads, by its kind: a GET, a HEAD or an OPTIONS, and
// the reads sent as a POST — for what an address can't carry (a backup's
// place and password, a setup code, a link's token) or for their size (a
// database's query). The server reads the same list
// (contracts/reads-sent-as-posts.json): its data-epoch guard lets them
// through whatever history this device's copies are from, so a restored
// server is never refused a read here (apiTransport.ts) that it would
// answer. A read the server didn't answer changed nothing there: it is
// never told as a change whose outcome isn't known (lib/uncertainWrites.ts),
// whose words say it may not have been saved, but as a server that couldn't
// be reached, whatever screen asked it.
const READ_PATH = new RegExp(`^(?:${READS_SENT_AS_POSTS
  .map((path) => path.split(/\{[^/}]+\}/u).map((part) => part.replace(/[.*+?^$()|[\]\\]/gu, "\\$&")).join("[^/]+"))
  .join("|")})$`, "u");

/** Whether a request to `path` (under the API root, with its query if any) by `method` reads. */
export function isReadRequest(method: string, path: string): boolean {
  if (method === "GET" || method === "HEAD" || method === "OPTIONS") return true;
  return method === "POST" && READ_PATH.test(path.split(/[?#]/u, 1)[0]);
}
