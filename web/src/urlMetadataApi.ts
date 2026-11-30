import { LeafenApiError, request, requestBinaryResponse, throwResponseError } from "./apiTransport";
import { fetchAskingAgain, waitUnlessAborted } from "./lib/serverBusy";
import type { Session } from "./types";
import {
  urlMetadataPaths,
  type UrlMetadataRequest,
  type UrlMetadataResponse,
} from "./urlMetadataWire.generated";

export function createUrlMetadataApi() {
  return {
    /** A link's page facts; `videoSize` also reads its video's shape (two more reads, for a video's frame only). */
    readUrlMetadata(
      session: Session,
      url: string,
      signal?: AbortSignal,
      options: { videoSize?: boolean } = {},
    ): Promise<UrlMetadataResponse> {
      const body: UrlMetadataRequest = options.videoSize ? { url, videoSize: true } : { url };
      return request<UrlMetadataResponse>(
        urlMetadataPaths.readUrlMetadata,
        { method: "POST", body: JSON.stringify(body), signal },
        session,
      );
    },
    /** A PDF a page links to, read through the server and checked to be a PDF. */
    readLinkedPdf(session: Session, url: string, signal?: AbortSignal): Promise<Response> {
      return inTurn(() => requestBinaryResponse(urlMetadataPaths.readLinkedPdf, session, {
        method: "POST", body: JSON.stringify({ url }), headers: { "content-type": "application/json" }, signal,
      }), signal);
    },
  };
}

/** A published page's linked PDF, read by its block's address (publicFileUrls.ts) without signing in. */
export function readPublishedLinkedPdf(address: string, signal?: AbortSignal): Promise<Response> {
  return inTurn(async () => {
    const response = await fetchAskingAgain(() => fetch(address, { signal }), signal);
    if (!response.ok) {
      const text = await response.clone().text().catch(() => "");
      throwResponseError(bodyOfText(text), response.status, undefined, text);
    }
    return response;
  }, signal);
}

// The server reads only a few outside addresses at once for one reader and
// refuses more as too many (outbound_fetch_gate.go), so a page of several
// linked PDFs asks again, a little later each time, for about 30 seconds.
async function inTurn(read: () => Promise<Response>, signal?: AbortSignal): Promise<Response> {
  for (let attempt = 1; ; attempt += 1) {
    try {
      return await read();
    } catch (error) {
      if (attempt > 8 || !(error instanceof LeafenApiError && error.status === 429)) throw error;
      await waitUnlessAborted(Math.min(5, attempt) * 1000, signal);
    }
  }
}

function bodyOfText(text: string): Parameters<typeof throwResponseError>[0] {
  try {
    return JSON.parse(text) as Parameters<typeof throwResponseError>[0];
  } catch {
    return null;
  }
}
