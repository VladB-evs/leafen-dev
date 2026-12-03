/** The tool a Leafen file brought into a workspace with pages moves by (LeafenArchiveMoveWindow). */
export const LEAFEN_FILE_TOOL = "leafen:archive";

/** The words that tell the person what to do with a bundle's source. */
export type BundleSourceWord = "scanFailed" | "fileFailed" | "importAgain";

const toolWords: Record<BundleSourceWord, string> = {
  scanFailed: "importDialog:tools.scanFailed",
  fileFailed: "importDialog:tools.failure.file",
  importAgain: "importDialog:history.toolAgain",
};

const leafenFileWords: Record<BundleSourceWord, string> = {
  scanFailed: "importDialog:archive.moveScanFailed",
  fileFailed: "importDialog:archive.moveFileFailed",
  importAgain: "importDialog:archive.moveAgain",
};

/**
 * Where a move from a bundle tells the person what to do with its source,
 * it says it by the kind of source, here alone: another tool's bundle is
 * sent again from its app and imported again from its card under "다른
 * 도구에서 가져오기"; a Leafen file is exported from Leafen again and chosen
 * again under Leafen in Import. Every other word names the source by its
 * name (2026-12-02: a Leafen file's move said what changed in "the tool" is
 * updated, and to open the tool's card to import it again).
 */
export function bundleSourceWord(sourceTool: string | undefined, word: BundleSourceWord): string {
  return (sourceTool === LEAFEN_FILE_TOOL ? leafenFileWords : toolWords)[word];
}
