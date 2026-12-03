// A server's address as this client keeps and compares it: its origin. Its
// host is a name of letters, digits, hyphens and underscores between dots
// (an international name as its xn-- form), or an address in brackets: a
// browser's address parser takes more as a host — Chrome reads
// "https://not an address" as the host "not%20an%20address", and "a!b" or
// "a,b" as they are — which no server is found at, so a field said Leafen
// didn't answer there rather than that it isn't an address.
const HOST_NAME = /^(?:\[[0-9a-f:.]+\]|[a-z0-9_-]+(?:\.[a-z0-9_-]+)*\.?)$/u;

/** A server's profile ID: its origin, or "" for an address that isn't a web server's. */
export function serverProfileId(address: string): string {
  try {
    const url = new URL(address.trim());
    return (url.protocol === "https:" || url.protocol === "http:") && HOST_NAME.test(url.hostname) ? url.origin : "";
  } catch {
    return "";
  }
}
