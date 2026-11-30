import { addressReach } from "./addressReach";
import { linkOrigin } from "./serverOrigin";

/**
 * The address phones and computers on the server's own network open it at
 * right now, or "" when it opens on this computer only (or at an address
 * anyone reaches): the judgement the invitation's hint makes too
 * (LocalAddressHint). Where there is one — an office NAS opened at its LAN
 * address — the words on what an outside address adds say that devices on
 * the same network get in already, and that the address is for getting in
 * from elsewhere (an office's phones had joined at the LAN address while the
 * address step said a phone can't get in).
 */
export function sameNetworkOrigin(): string {
  const origin = linkOrigin();
  return addressReach(origin) === "home" ? origin : "";
}
