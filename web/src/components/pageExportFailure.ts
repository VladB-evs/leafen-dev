import type { TFunction } from "i18next";
import { isDiagnosticReference } from "@/lib/diagnosticTrace";
import { errorField } from "@/lib/errorField";
import { workspaceExportErrorCodes } from "@/workspaceExportWire.generated";

/**
 * An export the server made whose file this device couldn't keep — no room
 * in the browser's storage, a storage the browser refuses to a private
 * window: the server's part went well, so the words say the save failed, not
 * the export.
 */
export const PAGE_EXPORT_SAVE_FAILED = "LEAFEN_PAGE_EXPORT_SAVE_FAILED";

// What each failure the server keeps on its job says to the person: one that
// a try again mends, one only the server's keeper can, one of access. The
// rest keep the general words.
const CAUSES: Record<string, string> = {
  [workspaceExportErrorCodes.sourceChanged]: "pageExport:failure.changed",
  [workspaceExportErrorCodes.storageUnavailable]: "pageExport:failure.storage",
  [workspaceExportErrorCodes.databaseBusy]: "pageExport:failure.busy",
  LEAFEN_PERMISSION_DENIED: "pageExport:failure.permission",
  [PAGE_EXPORT_SAVE_FAILED]: "pageExport:failure.save",
};

/**
 * What a failed page export says (PageExportDialog): its cause, as the
 * export's job or the device's save names it, and the reference its cause is
 * kept under in the server's log, so a failure no try mends can be found
 * (2026-12-02: a large tree's export said only "try again", twice).
 */
export function pageExportFailureWords(caught: unknown, t: TFunction): string {
  const code = [errorField(caught, "causeCode"), errorField(caught, "code")]
    .find((value): value is string => typeof value === "string" && value in CAUSES);
  const words = String(t(code ? CAUSES[code] : "pageExport:failed"));
  const reference = errorField(caught, "diagnosticReference");
  return isDiagnosticReference(reference) ? `${words} ${String(t("pageExport:failure.reference", { reference }))}` : words;
}
