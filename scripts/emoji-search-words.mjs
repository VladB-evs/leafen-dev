// How the emoji picker's search words are written, shared by the catalog's
// generator (generate-emoji-catalog.mjs) and the per-language name tables'
// (generate-emoji-names.mjs).

// Notion's emoticons are emojibase's, except that ":D" is 😀's rather than
// 😄's (its Korean and English words, read 2026-11-16).
const EMOTICON_OWNERS = new Map([[':D', '1F600']])
export const rootOrder = new Intl.Collator('en')

export function emoticonsOf(entry) {
  const own = (Array.isArray(entry.emoticon) ? entry.emoticon : entry.emoticon ? [entry.emoticon] : [])
    .filter((emoticon) => (EMOTICON_OWNERS.get(emoticon) ?? entry.hexcode) === entry.hexcode)
  const given = [...EMOTICON_OWNERS].filter(([, owner]) => owner === entry.hexcode).map(([emoticon]) => emoticon)
  return [...own, ...given.filter((emoticon) => !own.includes(emoticon))]
}

// A word as Notion's lists keep it, and as its search reads a filter
// (emojiSearchText in emojiCatalogModel.ts): lowercase — in the word's own
// language where its casing differs (Turkish "I" is "ı") — each "_" a space,
// a "-" before a letter a space ("upside down face"), one ending a word after
// a letter or number dropped, spaces run together ("-_-": "- -").
export function searchText(word, locale) {
  const lower = locale ? word.toLocaleLowerCase(locale) : word.toLowerCase()
  return lower.replace(/_/g, ' ').replace(/([a-z0-9])-$/g, '$1').replace(/-([a-z])/g, ' $1')
    .replace(/\s+/g, ' ').trim()
}

// Words as Notion's lists keep them, each once, in their order.
export function eachOnce(words, locale) {
  return [...new Set(words.filter(Boolean).map((word) => searchText(word.normalize('NFC'), locale)).filter(Boolean))]
}

// A flag's region code, which emojibase gives a country's or region's flag
// as a word ("AC" for 🇦🇨, "gbeng" for 🏴󠁧󠁢󠁥󠁮󠁧󠁿): its regional indicator or tag
// letters.
function regionCode(entry) {
  return String.fromCodePoint(...entry.hexcode.split('-').map((hex) => Number.parseInt(hex, 16)).flatMap((point) => {
    if (point >= 0x1F1E6 && point <= 0x1F1FF) return [point - 0x1F1E6 + 0x61]
    if (point >= 0xE0061 && point <= 0xE007A) return [point - 0xE0000]
    return []
  }))
}

// An emoji's words in the root collation's order, a flag's region code left
// out as Notion's lists leave it (read 2026-11-17; typed: "tt" finds 🇹🇹
// beside 🇰🇳 and 🇾🇹 in their order, "flag" every country's flag but the
// ten with a short name of their own ("jp") at one rank).
export function tagsOf(entry) {
  const code = regionCode(entry)
  return (entry.tags ?? []).filter((tag) => !code || tag.toLowerCase() !== code).sort(rootOrder.compare)
}
