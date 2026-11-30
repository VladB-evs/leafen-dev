import { useEffect, useRef, useState } from "react";
import { request } from "@/apiTransport";
import { appPlatformErrorCodes, appPlatformOperations, type AppHTMLFrame } from "@/appPlatformWire.generated";
import type { Session } from "@/types";
import { errorField } from "@/lib/errorField";
import type { PublicFileUrl } from "@/lib/publicFileUrls";
import { serverPath } from "@/lib/serverOrigin";
import { onSharingSecurityChanged } from "@/lib/sharingSecurityEvents";

/** Where an uploaded HTML file's frame is: its ticketed address once given, or why there is none. */
export type HtmlFrameState = { kind: "loading" } | { kind: "ready"; url: string } | { kind: "off" } | { kind: "failed" } | { kind: "signedOut" };

/**
 * An uploaded HTML file's frame, for its embed and its preview window: a
 * one-time ticket the server opens in a frame with no origin — no bridge and
 * none of Leafen's data — asked of the file's route by a person, or of the
 * public route on a published page.
 */
export function useHtmlFrame(fileId: string, session: Session | null | undefined, publicFileUrl: PublicFileUrl | null): HtmlFrameState {
  const [state, setState] = useState<HtmlFrameState>({ kind: "loading" });
  // User HTML switched off or on in the settings window over this page takes
  // effect here at once, not at the next opening; another switch there
  // leaves a running frame as it is.
  const [policyGeneration, setPolicyGeneration] = useState(0);
  const shown = useRef(state.kind);
  shown.current = state.kind;
  useEffect(() => onSharingSecurityChanged(({ userHtml }) => {
    if (userHtml === (shown.current !== "off")) return;
    setPolicyGeneration((n) => n + 1);
  }), []);

  useEffect(() => {
    if (!fileId || (!session && !publicFileUrl)) {
      setState({ kind: fileId ? "signedOut" : "failed" });
      return undefined;
    }
    let live = true;
    setState({ kind: "loading" });
    // A published page asks its own public route; a person, the file's.
    const issue = publicFileUrl
      ? fetch(`${publicFileUrl(fileId)}/html-frame`).then(async (response) => {
        const body = await response.json().catch(() => null) as (AppHTMLFrame & { error?: { code?: string } }) | null;
        if (!response.ok) throw new Error(body?.error?.code ?? "failed");
        return body as AppHTMLFrame;
      })
      : request<AppHTMLFrame>(appPlatformOperations.htmlFrame.path.replace("{id}", encodeURIComponent(fileId)),
        { method: appPlatformOperations.htmlFrame.method }, session!);
    issue.then(
      (frame) => { if (live) setState({ kind: "ready", url: serverPath(frame.frameUrl) }); },
      (failure: unknown) => {
        if (!live) return;
        const code = failure instanceof Error ? failure.message : "";
        const refused = code === appPlatformErrorCodes.htmlOff || errorField(failure, "code") === appPlatformErrorCodes.htmlOff;
        setState({ kind: refused ? "off" : "failed" });
      },
    );
    return () => { live = false; };
  }, [session, fileId, publicFileUrl, policyGeneration]);

  return state;
}
