import type { GraphReadItem } from "@/contentGraphWire.generated";

/**
 * The language a published page is written in, read from its words, so the
 * page carries it (`lang`) while Leafen's own words around it — the site's
 * bar, its menus and "Made with Leafen" — stay in the visitor's: a screen
 * reader reads the page in its own voice, the visitor's buttons in theirs
 * (2026-12-02: a page written in English read to a Turkish visitor in a
 * Turkish voice, its <html lang> the visitor's). A script only one language
 * writes names it; a script several write, and Latin, go by their letters and
 * most common words. Where the words don't tell (too few, or two languages
 * as likely) it is "", and the page is the visitor's language as before — as
 * it is where the visitor's language is one of the likeliest.
 */
export function contentLanguageOf(text: string, visitorLanguage: string): string {
  const visitor = visitorLanguage.toLowerCase().split("-")[0] ?? "";
  const letters = [...text.normalize("NFC")].filter((character) => /\p{L}/u.test(character));
  if (letters.length < 12) return "";
  const counts = new Map<string, number>();
  for (const character of letters) {
    const script = scriptOf(character);
    counts.set(script, (counts.get(script) ?? 0) + 1);
  }
  const [script] = [...counts.entries()].sort((a, b) => b[1] - a[1])[0] ?? [""];
  const candidates = scriptLanguages[script] ?? [];
  if (script === "Han" && (counts.get("Kana") ?? 0) > 0) return "ja";
  if (candidates.length === 1) return candidates[0];
  if (candidates.length === 0 && script !== "Latin") return "";
  const scores = scoreWords(text, script === "Latin" ? latinWords : otherWords, script);
  const ranked = [...scores.entries()].filter(([language]) => script === "Latin" || candidates.includes(language))
    .sort((a, b) => b[1] - a[1]);
  const [best, second] = ranked;
  if (!best || best[1] < 3) return candidates.includes(visitor) ? visitor : (script === "Latin" ? "" : candidates[0] ?? "");
  if (best[0] === visitor || (second && second[0] === visitor && second[1] * 1.5 > best[1])) return visitor;
  return !second || best[1] >= second[1] * 1.5 ? best[0] : "";
}

/** The words of a page read for its language: its title and its blocks' text. */
export function contentWordsOf(title: string, graph: readonly GraphReadItem[] | undefined): string {
  const words = [title];
  for (const item of graph ?? []) {
    if (item.kind !== "block") continue;
    const text = item.value.content.text;
    if (typeof text === "string" && text) words.push(text);
    if (words.length > 200) break;
  }
  return words.join("\n").slice(0, 6000);
}

function scriptOf(character: string): string {
  for (const [name, pattern] of scriptPatterns) if (pattern.test(character)) return name;
  return "Other";
}

const scriptPatterns: ReadonlyArray<[string, RegExp]> = [
  ["Latin", /\p{Script=Latin}/u], ["Hangul", /\p{Script=Hangul}/u], ["Kana", /[\p{Script=Hiragana}\p{Script=Katakana}]/u],
  ["Han", /\p{Script=Han}/u], ["Cyrillic", /\p{Script=Cyrillic}/u], ["Arabic", /\p{Script=Arabic}/u], ["Hebrew", /\p{Script=Hebrew}/u],
  ["Greek", /\p{Script=Greek}/u], ["Thai", /\p{Script=Thai}/u], ["Devanagari", /\p{Script=Devanagari}/u], ["Bengali", /\p{Script=Bengali}/u],
  ["Tamil", /\p{Script=Tamil}/u], ["Telugu", /\p{Script=Telugu}/u], ["Kannada", /\p{Script=Kannada}/u], ["Malayalam", /\p{Script=Malayalam}/u],
  ["Gujarati", /\p{Script=Gujarati}/u], ["Gurmukhi", /\p{Script=Gurmukhi}/u], ["Sinhala", /\p{Script=Sinhala}/u], ["Khmer", /\p{Script=Khmer}/u],
  ["Myanmar", /\p{Script=Myanmar}/u], ["Ethiopic", /\p{Script=Ethiopic}/u],
];

/** The languages each script is written in, of those Leafen speaks; one names the page outright. */
const scriptLanguages: Record<string, readonly string[]> = {
  Hangul: ["ko"], Kana: ["ja"], Han: ["zh"], Greek: ["el"], Hebrew: ["he"], Thai: ["th"], Bengali: ["bn"], Tamil: ["ta"],
  Telugu: ["te"], Kannada: ["kn"], Malayalam: ["ml"], Gujarati: ["gu"], Gurmukhi: ["pa"], Sinhala: ["si"], Khmer: ["km"],
  Myanmar: ["my"], Ethiopic: ["am"], Cyrillic: ["ru", "uk", "bg", "sr", "kk"], Arabic: ["ar", "fa", "ur"], Devanagari: ["hi", "mr", "ne"],
};

// Each language's most common short words, and the letters only it writes
// among its neighbours, each letter counting as one word.
const latinWords: Record<string, { words: string; letters?: string }> = {
  en: { words: "the and of to is in for with that this are be on from by will it as or an not you your we our" },
  nl: { words: "de het een van en is dat op te met voor zijn niet worden aan wordt ook bij naar maar als dit er we", letters: "ij" },
  de: { words: "der die und das ist nicht mit von den zu ein eine für auf sich wird auch dem des im werden sie wir", letters: "ßäöü" },
  fr: { words: "le la les des et est une un du pour dans que qui sur pas avec au ce sont nous vous il elle", letters: "çèêàùœ" },
  es: { words: "el la los las de y que en es por para una con del se no al como más su sus pero este esta", letters: "ñ¿¡" },
  pt: { words: "o a os as de e que em para com uma um não do da é no na dos das ao mais por se", letters: "ãõ" },
  it: { words: "il la di che e è per un una con del della non sono gli nel alla le dei anche più questo", letters: "ìò" },
  tr: { words: "ve bir bu için ile da de olarak daha gibi çok ne olan var değil ama sonra kadar her", letters: "ğşı" },
  sv: { words: "och att det är som en på för med av inte den till har ett om jag vi kan ska" },
  da: { words: "og at det er en på til for med af ikke den som har et de vi kan skal jeg", letters: "æø" },
  nb: { words: "og at det er en på til for med av ikke som har et de vi kan skal jeg ble", letters: "æø" },
  fi: { words: "ja on ei se että oli kun mutta myös tai ovat sen joka jos ole kanssa tämä" },
  pl: { words: "i w na nie z się jest do to że o jak ale po są dla przez od jako", letters: "łąęśźżćń" },
  cs: { words: "a je se na v že to s z do pro jako by ale jsou není jsme bude", letters: "řěů" },
  ro: { words: "și de la în a este că cu pe nu o un pentru mai sunt care din", letters: "șțăî" },
  hu: { words: "a az és hogy nem is egy van meg de csak már ha mint el ki", letters: "őű" },
  id: { words: "dan yang di ini itu dengan untuk dari tidak akan ke ada dalam juga pada kami" },
  vi: { words: "và của là có cho không những được một các này với trong người", letters: "ăơưđạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹ" },
};

const otherWords: Record<string, { words: string; letters?: string }> = {
  uk: { words: "і в на що не з до та як це за", letters: "іїєґ" },
  ru: { words: "и в не на что с по это как для из", letters: "ыэъё" },
  bg: { words: "и в не на да се за от че е с", letters: "" },
  sr: { words: "и у не на да се за од је са", letters: "ђћџљњј" },
  kk: { words: "және мен бұл үшін да де", letters: "әғқңөұүһі" },
  fa: { words: "و در به از که این با را است", letters: "پچژگ" },
  ur: { words: "اور کے میں کی ہے سے کو کا", letters: "ٹڈڑںے" },
  ar: { words: "في من على إلى أن هذا التي عن مع", letters: "ة" },
  hi: { words: "और के में की है से को का यह", letters: "" },
  mr: { words: "आणि आहे या की हे व त्या", letters: "ळ" },
  ne: { words: "र को मा छ यो पनि हो", letters: "" },
};

function scoreWords(text: string, profiles: Record<string, { words: string; letters?: string }>, script: string): Map<string, number> {
  const lower = text.toLowerCase();
  const tokens = lower.split(/[^\p{L}\p{M}'’]+/u).filter(Boolean);
  const scores = new Map<string, number>();
  for (const [language, profile] of Object.entries(profiles)) {
    if (script !== "Latin" && !(scriptLanguages[script] ?? []).includes(language)) continue;
    const words = new Set(profile.words.split(" "));
    let score = 0;
    for (const token of tokens) if (words.has(token)) score += 1;
    if (profile.letters) {
      if (profile.letters === "ij") score += (lower.match(/ij/gu)?.length ?? 0) / 2;
      else for (const character of lower) if (profile.letters.includes(character)) score += 1;
    }
    scores.set(language, score);
  }
  return scores;
}
