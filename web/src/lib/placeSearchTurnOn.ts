import { api } from "@/api";
import { settingsDraft } from "@/components/admin/administratorSettingsDraft";
import { refreshRuntimeConfig } from "@/lib/runtimeConfigService";
import type { Session } from "@/types";

/**
 * The public Photon server komoot runs (OpenStreetMap's places, no key, fair
 * use): what a place window's "장소 검색 켜기" attaches. Nothing is sent to it
 * until an administrator presses that line; then the server sends it each
 * search's words, as for any provider an administrator attaches.
 */
export const PHOTON_PUBLIC_SEARCH = "https://photon.komoot.io/api";

/**
 * Whether a server's administrator is offered place search in a place window:
 * only where no provider is attached or named by the environment. One read per
 * sign-in; turning search on reads it again.
 */
const offeredFor = new Map<string, Promise<boolean>>();

export function placeSearchOffered(session: Session): Promise<boolean> {
  let reading = offeredFor.get(session.token);
  if (!reading) {
    reading = api.administratorSettings(session).then(({ placeSearch }) => !placeSearch.configured && !placeSearch.effectiveEnabled
      && !placeSearch.environmentConfigured && !placeSearch.environmentDisabled, () => false);
    offeredFor.set(session.token, reading);
  }
  return reading;
}

/**
 * Turns the server's place search on with Photon's public server, keeping
 * every other setting as saved, and lets every open place window know.
 */
export async function turnOnPhotonPlaceSearch(session: Session): Promise<void> {
  const settings = await api.administratorSettings(session);
  offeredFor.delete(session.token);
  await api.saveAdministratorSettings(session, {
    ...settingsDraft(settings),
    placeSearch: { enabled: true, provider: "photon", endpoint: PHOTON_PUBLIC_SEARCH, apiKey: "", apiKeyId: "", clearConfig: false },
  });
  await refreshRuntimeConfig();
}
