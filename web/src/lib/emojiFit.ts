/**
 * Fits the page icons' emoji to their boxes (typography.css, the
 * `--emoji-fit` of `[data-emoji-glyph]`). Notion draws an emoji icon as a
 * picture the size of its box — a page's a 78px picture in an Android
 * phone's Chrome and in Notion's Android app alike, its 🌿 69.3 by 73.9 dp in
 * both (seen 2026-12-02 on the Galaxy A90 at 411, a page's, a database
 * page's and, 36px, a full-page database's head). Leafen draws the system's
 * emoji font: Apple's draws an emoji one em wide, its box's size, but the
 * A90's draws it 1.174 em, so a head's emoji stood about a sixth larger than
 * Notion's and pushed the title down. Where the font draws wider than one
 * em, the emoji's size is cut by that much, its drawn square its box again;
 * where it draws one em, nothing changes.
 */
export function fitEmojiToTheirBoxes(root: HTMLElement = document.documentElement) {
  const context = document.createElement("canvas").getContext("2d");
  if (!context) return;
  context.font = "100px sans-serif";
  const drawn = context.measureText("😀").width / 100;
  if (drawn > 1.02 && drawn < 2) root.style.setProperty("--emoji-fit", (1 / drawn).toFixed(4));
}
