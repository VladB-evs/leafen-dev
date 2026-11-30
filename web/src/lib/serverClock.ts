// The server's clock as this device reads it, and how long is left of what
// the server gave a deadline. A code or link the server makes ends at an
// instant on its own clock (expiresAt); this device's clock may be seconds
// off it — a server in a container or another computer — so a countdown
// measured on the device alone read a ten-minute code "for 11 more
// minutes" and a five-minute sign-in "6". Each answer's Date header says
// the server's time (to the second); the difference is kept, and a
// countdown reads what is left on the server's clock, to the nearest whole
// unit and never past what the server gave.

let offset = 0;

/** Keeps the server's clock against this device's, from an answer's Date header and when the request went and came back. */
export function noteServerClock(dateHeader: string | null, sentAt: number, receivedAt: number) {
  if (!dateHeader) return;
  const server = Date.parse(dateHeader);
  if (Number.isNaN(server)) return;
  // The header names its second; the middle of it, at the middle of the round trip.
  offset = server + 500 - (sentAt + receivedAt) / 2;
}

/** The server's time now, as this device reads it. */
export function serverNow(now = Date.now()) {
  return now + offset;
}

/** What is left, in milliseconds, until an instant on the server's clock. */
export function leftOnServer(expiresAt: number, now = Date.now()) {
  return expiresAt - serverNow(now);
}

/**
 * How many whole units (a minute, a day) are left until an instant on the
 * server's clock, to the nearest — one while any is left — and none once it
 * has passed: a ten-minute code reads 10 as it comes and never 11.
 */
export function unitsLeft(expiresAt: number, unit: number, now = Date.now()) {
  const left = leftOnServer(expiresAt, now);
  return left <= 0 ? 0 : Math.max(1, Math.round(left / unit));
}
