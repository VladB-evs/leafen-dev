// Sentences the screen sets one after another — a translated line and the
// next, a line and the button that ends it — meet with the gap the first one's
// end calls for: a space in most languages, none after a full-width stop,
// comma, colon or closing bracket (。、！？：」), as Japanese and Chinese write
// them ("…からの招待です。名前を決めれば…", not "…です。 名前…").
const FULL_WIDTH_END = /[、。〉》」』】〕〗〙〛！），．：；？］｝｠｣]$/u;

/** The gap after `before` when another sentence or control follows it: " ", or "" after a full-width mark. */
export function sentenceGap(before: string): "" | " " {
  return FULL_WIDTH_END.test(before.trimEnd()) ? "" : " ";
}

/** Sentences joined as one line, the empty ones left out, each gap the one its sentence's end calls for. */
export function joinSentences(parts: readonly (string | false | null | undefined)[]): string {
  let line = "";
  for (const part of parts) {
    if (!part) continue;
    line = line ? `${line.trimEnd()}${sentenceGap(line)}${part}` : part;
  }
  return line;
}
