import type { OrganizationProfile } from "@/lib/types";
import { foldSearchText } from "@/lib/textMatch";

/**
 * The people a search of the organization's people answered for exactly the
 * words typed, by id: each stands in a picker as the server found them. The
 * server finds a person by their name or by an address of theirs
 * (organization_people.go), and for a guest or a restricted member picking
 * in a workspace it sends no address back, so a person found by theirs — a
 * Korean name found by "@Doh", "@Park" from dohyun.park@… — has nothing on
 * screen holding the words. Each picker ("@" menu, a person property's
 * picker, a to-do's assignees) checked what it sees again and dropped them,
 * and a guest could mention no one whose name was in another script
 * (2026-11-29). People from elsewhere — an earlier search standing in while
 * the next is on its way, the people on the page — still stand only where
 * what the reader sees of them holds the words.
 */
export function peopleAnsweredFor(
  searched: { key: string | null; people: readonly OrganizationProfile[] },
  words: string,
): ReadonlySet<string> {
  if (searched.key !== words) return new Set();
  return new Set(searched.people.map((person) => person.userId?.trim() ?? "").filter(Boolean));
}

/**
 * Text a picker searches a person by — their name, an address the reader
 * sees — as it holds what was typed: either side read as search reads it
 * (foldSearchText), as the server finds people (organization_people_match.go)
 * — "nguyen" finds "Nguyễn Văn An", "elodie" "Élodie", in any case.
 */
export function personTextHolds(text: string, typed: string): boolean {
  const words = foldSearchText(typed.trim());
  return !words || foldSearchText(text).includes(words);
}
