import { i18next } from "@/i18n";
import { enterpriseDLPErrorCodes } from "@/enterpriseDLPWire.generated";
import { errorField } from "./errorField";

// The DLP rules a refusal names as its cause, by their names in the settings.
const DLP_OUTBOUND_RULES: Record<string, string> = {
  public_sharing: "enterprise_blockPublicSharing", external_sharing: "enterprise_blockExternalSharing",
  file_downloads: "enterprise_blockFileDownloads", exports: "enterprise_blockExports",
};

/**
 * Which rule of the organization's DLP policy refused and, for a sensitive
 * term, the start of the line that holds it — never the term (the server's
 * enterprise_dlp_refusal.go) — so the line is found without trying each one
 * again; null where the refusal names neither.
 */
export function dlpRuleRefusal(error: unknown): string | null {
  if (errorField(error, "code") !== enterpriseDLPErrorCodes.policyBlocked) return null;
  const cause = errorField(error, "causeKey"), line = errorField(error, "reason");
  if (cause === "sensitive_terms" && typeof line === "string" && line) return i18next.t("settingsErrors:backend.dlpTermInLine", { line });
  if (cause === "unchecked") return i18next.t("settingsErrors:backend.dlpTooMuchToCheck");
  const rule = typeof cause === "string" ? DLP_OUTBOUND_RULES[cause] : undefined;
  return rule ? i18next.t("settingsErrors:backend.dlpRuleBlocks", { rule: i18next.t(`workspaceSettingsDialog:${rule}`) }) : null;
}
