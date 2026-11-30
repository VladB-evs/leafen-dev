import { csvFileColumns, exportedFileAt } from "./csvExportFiles";
import { readCSVRecords } from "./csvImportModel";
import { withoutRowPropertyTable } from "./htmlExportExtras";
import { htmlReferenceHrefs } from "./importDocumentConverters";
import { isRelativeImportHref, markdownReferenceHrefs, resolveArchivePath } from "./importReferences";
import { readImportText } from "./importText";
import type { ZipFileEntry } from "./zipArchiveReader";

/**
 * The paths in a ZIP its documents bring in, resolved as their conversion
 * resolves them (archiveImportPlan.ts), so an image a page shows isn't also
 * listed as not imported (2026-11-06: a page's picture was listed as
 * "지원하지 않는 형식"): what its Markdown and HTML documents show or link to,
 * the styles and scripts an HTML document draws itself with, which are no
 * attachment of the import (htmlDrawingHrefs), and the files an export's CSV
 * names in its files properties (csvExportFiles.ts). An exported row page's
 * properties table isn't converted (withoutRowPropertyTable), so what only it
 * links stays an attachment. `kindOf` is a document's kind, null for an
 * entry that isn't read as one.
 */
export async function archiveEntriesUsed(entries: readonly ZipFileEntry[], kindOf: (entry: ZipFileEntry) => string | null, exported: boolean) {
  const used = new Set<string>();
  const names = new Set(entries.map((entry) => entry.name));
  for (const entry of entries) {
    const kind = kindOf(entry);
    if (kind !== "markdown" && kind !== "html" && !(kind === "csv" && exported)) continue;
    let text: string;
    try {
      text = await readImportText(await entry.blob());
    } catch {
      continue;
    }
    if (kind === "csv") {
      for (const path of csvFileColumns(readCSVRecords(text), (href) => exportedFileAt(entry.name, href, (other) => names.has(other))).files) used.add(path);
      continue;
    }
    const slash = entry.name.lastIndexOf("/");
    const directory = slash >= 0 ? entry.name.slice(0, slash) : "";
    const own = kind === "html" && exported ? withoutRowPropertyTable(text) : text;
    for (const href of kind === "markdown" ? markdownReferenceHrefs(text) : [...htmlReferenceHrefs(own), ...htmlDrawingHrefs(own)]) {
      const path = resolveArchivePath(directory, href);
      if (path) used.add(path);
    }
  }
  return used;
}

/**
 * The relative styles and scripts an HTML document draws itself with: an
 * HTML export's KaTeX, which draws its equations when the file is opened
 * (workspace_export_document_html_equations.go).
 */
function htmlDrawingHrefs(html: string) {
  const document = new DOMParser().parseFromString(html, "text/html");
  return Array.from(document.querySelectorAll("link[rel~=stylesheet][href], script[src]"))
    .map((element) => (element.getAttribute("src") ?? element.getAttribute("href") ?? "").trim())
    .filter(isRelativeImportHref);
}
