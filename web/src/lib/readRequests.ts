// Whether a request reads, by its kind: a GET, a HEAD or an OPTIONS, and
// the reads sent as a POST — for what an address can't carry (a backup's
// place and password, a setup code, a link's token) or for their size (a
// database's query). A read the server didn't answer changed nothing there:
// it is never told as a change whose outcome isn't known
// (lib/uncertainWrites.ts), whose words say it may not have been saved, but
// as a server that couldn't be reached, whatever screen asked it. The
// server keeps the reads a read-only key may send as a POST
// (user_key_read_scope.go, userKeyWritesThatRead); these are those, and
// those asked before anyone signs in or on a code typed in.
const READS_SENT_AS_POSTS = [
  // Before anyone signs in, or on a code or link typed in.
  "/setup/restore/place",
  "/setup/restore/progress",
  "/setup/restore/agent/state",
  "/auth/saml/find",
  "/auth/password-reset/check",
  "/workspace-invites/read",
  "/mcp/device-connections/find",
  "/mcp-services/probe",
  // A read-only key's (the server's userKeyWritesThatRead).
  "/data-sources/{}/properties/{}/access/preview",
  "/forms/places/search",
  "/page-analytics",
  "/page-past-viewers",
  "/pages/{}/link-targets",
  "/pages/{}/copy-mentions",
  "/pages/{}/text-stored",
  "/pages/{}/database-dependency-graph",
  "/pages/{}/database-query",
  "/pages/{}/places/search",
  "/pages/{}/places/reverse",
  "/url-metadata",
  "/url-metadata/pdf",
  "/workspaces/{}/change-probe",
  "/workspaces/{}/file-usage-report",
  "/workspaces/{}/library-pages",
  "/workspaces/{}/people/lookup",
  "/collaboration-state/{}/lacks",
  "/collaboration-state/{}/missing",
  "/offline-page-marks",
  "/deadline-notices/states",
];

const READ_PATH = new RegExp(`^(?:${READS_SENT_AS_POSTS
  .map((path) => path.split("{}").map((part) => part.replace(/[.*+?^$()|[\]\\]/gu, "\\$&")).join("[^/]+"))
  .join("|")})$`, "u");

/** Whether a request to `path` (under the API root, with its query if any) by `method` reads. */
export function isReadRequest(method: string, path: string): boolean {
  if (method === "GET" || method === "HEAD" || method === "OPTIONS") return true;
  return method === "POST" && READ_PATH.test(path.split(/[?#]/u, 1)[0]);
}
