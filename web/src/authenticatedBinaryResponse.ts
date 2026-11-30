export type BinaryResponseSession = {
  token: string;
};

export type BinaryResponseErrorEnvelope = {
  error?: {
    code?: unknown;
    message?: unknown;
    reference?: unknown;
  };
};

export type AuthenticatedBinaryResponseOptions = {
  apiRoot: string;
  fetch?: typeof globalThis.fetch;
  /** Where a request's address goes: the active server, by default as is. */
  resolveUrl?: (url: string) => string;
  /** A failed answer's error; its text tells one another than Leafen gave at this address (lib/addressNotLeafen.ts). */
  throwResponseError: (
    body: BinaryResponseErrorEnvelope | null,
    status: number,
    retryAfter?: number,
    text?: string,
  ) => never;
};

function bodyOf(text: string): BinaryResponseErrorEnvelope | null {
  try {
    return JSON.parse(text) as BinaryResponseErrorEnvelope;
  } catch {
    return null;
  }
}

export function createAuthenticatedBinaryResponseRequest(
  options: AuthenticatedBinaryResponseOptions,
) {
  // Read when a request goes, so the page's bounds hold (lib/requestDeadline.ts).
  const fetchResponse = options.fetch ?? ((input: RequestInfo | URL, init?: RequestInit) => globalThis.fetch(input, init));
  const resolveUrl = options.resolveUrl ?? ((url: string) => url);
  return async (
    path: string,
    session: BinaryResponseSession,
    init: RequestInit = {},
  ): Promise<Response> => {
    if (Object.keys(init).length === 0) {
      const response = await fetchResponse(resolveUrl(`${options.apiRoot}${path}`), {
        headers: { authorization: `Bearer ${session.token}` },
      });
      if (!response.ok) {
        const text = await response.clone().text().catch(() => "");
        options.throwResponseError(bodyOf(text), response.status, undefined, text);
      }
      return response;
    }
    const headers = new Headers(init.headers);
    headers.set("authorization", `Bearer ${session.token}`);
    const response = await fetchResponse(resolveUrl(`${options.apiRoot}${path}`), {
      ...init,
      headers,
    });
    if (!response.ok) {
      const text = await response.clone().text().catch(() => "");
      options.throwResponseError(bodyOf(text), response.status, undefined, text);
    }
    return response;
  };
}
