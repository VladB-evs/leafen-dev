import { api } from "@/api";
import {
  publicContentActions,
  publicContentSourceKinds,
  type PublicContentSnapshotResult,
} from "@/publicContentWire.generated";

/**
 * A public page's first read, asked for as the page loads, beside its code.
 * Asked for by the public page's screen once its code had come, the read
 * waited behind it: a first visit to a shared page over a NAS's 100 ms round
 * trip and 20 Mbps link asked for its content 2.1 s after the address (the
 * screen's code, 1.4 MB, took 0.75 s of it), and its rows showed at 2.9 s,
 * "Loading the screen…" up meanwhile (2026-12-02). The screen's first read
 * (usePublicContentDocument: the whole source, no page named) takes this one
 * in its stead, once (publicContentService.ts).
 */
type FirstRead = { source: string; read: Promise<PublicContentSnapshotResult> };
let first: FirstRead | null = null;

/** Starts the first read of a shared page's link, or a published site by its address's slug. */
export function startPublicFirstRead(source: { share: string } | { site: string }) {
  const request = "share" in source
    ? { action: publicContentActions.snapshot, sourceKind: publicContentSourceKinds.share, token: source.share }
    : { action: publicContentActions.snapshot, sourceKind: publicContentSourceKinds.site, siteSlug: source.site };
  const read = api.publicContentSnapshot(request);
  // A screen that never takes it (another address by then) leaves its failure unsaid.
  read.catch(() => undefined);
  first = { source: publicFirstReadSource(source), read };
}

/** The first read started for this source, given once; none for any other. */
export function takePublicFirstRead(source: { share: string } | { site: string }) {
  if (first?.source !== publicFirstReadSource(source)) return null;
  const { read } = first;
  first = null;
  return read;
}

function publicFirstReadSource(source: { share: string } | { site: string }) {
  return "share" in source ? `share:${source.share}` : `site:${source.site}`;
}
