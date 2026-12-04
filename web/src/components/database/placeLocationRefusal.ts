import { isPackagedClient } from "@/lib/packagedOrigins";

/** What Leafen runs in, for where its location permission is turned back on. */
export type LocationRefusalPlace = "MacApp" | "WindowsApp" | "Iphone" | "Android" | "Browser";

/** Each place's words (propertyCell). */
export const LOCATION_REFUSAL_WORDS = {
  MacApp: "placeLocationRefusedMacApp",
  WindowsApp: "placeLocationRefusedWindowsApp",
  Iphone: "placeLocationRefusedIphone",
  Android: "placeLocationRefusedAndroid",
  Browser: "placeLocationRefusedBrowser",
} as const satisfies Record<LocationRefusalPlace, string>;

/**
 * Where a refused "현재 위치" sends the person to turn location on for
 * Leafen: the system's settings for Leafen's own app — macOS lists it under
 * Location Services once it has asked — and the site's settings in a
 * browser.
 */
export function locationRefusalPlace(
  agent = typeof navigator === "undefined" ? "" : navigator.userAgent ?? "",
  packaged = isPackagedClient(),
  touches = typeof navigator === "undefined" ? 0 : navigator.maxTouchPoints ?? 0,
): LocationRefusalPlace {
  if (!packaged) return "Browser";
  if (/android/iu.test(agent)) return "Android";
  // An iPad's app says it is a Mac, with a touch screen.
  if (/iphone|ipad|ipod/iu.test(agent) || (/macintosh/iu.test(agent) && touches > 1)) return "Iphone";
  return /windows/iu.test(agent) ? "WindowsApp" : "MacApp";
}
