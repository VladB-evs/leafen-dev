import { errorField } from "./errorField";

/**
 * Whether a durable job's start failed with the server's refusal — an answer
 * of 400 to 499 (the destination only viewable, the page locked or busy, the
 * request invalid, signed out): such a start started nothing, so the intent a
 * client keeps of it (durableJobMemory.ts), to send it again under the same
 * request ID when its answer never came, is let go. Kept, a block refused
 * there was held to that one destination: moved or copied anywhere else
 * after, it went nowhere, "can't be moved" said with no request sent
 * (2026-12-01). A start with no answer, a proxy's, or the server's own
 * failure (500 and up) may have started, and keeps its intent.
 */
export function startRefused(error: unknown): boolean {
  const status = errorField(error, "status");
  return typeof status === "number" && status >= 400 && status < 500;
}
