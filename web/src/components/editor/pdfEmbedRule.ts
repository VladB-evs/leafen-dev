import { isManagedFileBlock, type GraphBlock } from "@/contentGraph";
import { normalizedFileContentType } from "@/lib/fileSecurity";
import { embedServiceOf } from "./embedServices";
import { blockWebAddress } from "./mediaBlockUrl";
import { blockTypeForPastedAssetUrl } from "./mediaEmbeds";

/**
 * Whether an embed shows a PDF (PdfEmbed): an uploaded one, or a link to one,
 * read from the address as a pasted link's kind is (blockTypeForPastedAssetUrl).
 * A service's embed, and a service's link in a plain one, draw as the
 * service's (embedServiceOf).
 */
export function embedShowsPdf(block: GraphBlock) {
  if (block.type !== "embed") return false;
  if (isManagedFileBlock(block)) return normalizedFileContentType(String(block.content.contentType ?? "")) === "application/pdf";
  const url = embedServiceOf(block) ? "" : blockWebAddress(block.content.url);
  return Boolean(url) && blockTypeForPastedAssetUrl(url) === "pdf";
}
