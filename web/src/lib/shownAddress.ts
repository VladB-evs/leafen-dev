import type { TFunction } from "i18next";

/**
 * An address as a device list, a sign-in history or the audit log shows it:
 * as written, or — where a container's port mapping hid the person's own
 * address and the request came as its network's gateway (the server says
 * addressHidden, internal/app/container_gateway_address.go) — the gateway's
 * address saying so, which would read as a place otherwise.
 */
export function shownAddress(t: TFunction, ip: string | undefined, hidden: boolean | undefined): string {
  if (!ip) return "";
  return hidden ? t("workspaceSettingsDialog:addressHidden", { address: ip }) : ip;
}
