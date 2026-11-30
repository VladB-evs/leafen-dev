import type { PasskeyCapability } from "@/authWire.generated";

/**
 * Why passkeys can't be used on this server, as its capability says
 * (internal/app/auth_passkey_config.go): no address of its own, a quick
 * tunnel's that changes when Leafen restarts, a number such as 127.0.0.1,
 * or an address neither https nor localhost. The words' key.
 */
export function passkeyUnavailableKey(capability: PasskeyCapability | null | undefined): string {
  switch (capability?.reason) {
    case "no-address": return "workspaceSettingsDialog:passkeyUnavailableNoAddress";
    case "temporary-address": return "workspaceSettingsDialog:passkeyUnavailableTemporaryAddress";
    case "ip-address": return "workspaceSettingsDialog:passkeyUnavailableIPAddress";
  }
  return "workspaceSettingsDialog:passkeyUnavailable";
}
