import type { HTMLAttributes, ReactNode } from "react";
import { appReadsFromRight, wordsDirection, wordsReadBothWays } from "@/lib/textDirection";
import styles from "./MiddleTitle.module.css";

// The end of a long title kept whole: its last 24 letters, half of a shorter
// one (Notion's, seen 2026-11-12: 52 + 24, 69 + 24, 18 + 19 letters).
const KEPT_END = 24;

/**
 * A page's title in what a search found, as Notion's lists that find pages by
 * their words draw it — the move list's and the @ menu's (seen 2026-11-12):
 * on one line, too long, its start is cut with "…" and its end stays, at most
 * half the line wide and cut with "…" itself past that. A title that fits
 * reads whole. A list not searched cuts its titles at the end. It takes the
 * width of its line, which its list gives it.
 *
 * The title is its words once, whole, laid unseen over the line: a screen
 * reader and a row named by it (`aria-labelledby`) read "Meeting Notes
 * Archive", not the two drawn pieces as two words ("Meeting No tes Archive").
 * The pieces are drawn from their attributes, so they add no words of their
 * own to the row.
 *
 * Two pieces laid side by side read as the whole only while its letters read
 * one way, the pieces then laid that way: an English title in an Arabic list
 * ("Raspberry Pi") or an Arabic one in a Korean list lies its own way, at the
 * frame's start. A title holding letters of both ways ("طلب النور — Raspberry
 * Pi CM4") is drawn whole, cut at its end: cut in two, each piece took its own
 * order and the line read "…berry Pi CM4 × 50Rasp — طلب النور". It reads its
 * own way under a right-to-left screen and the frame's under a left-to-right
 * one, as a value does (lib/textDirection.ts ownWords).
 */
export function MiddleTitle({ title, after, className, ...rest }: {
  title: string;
  /** What follows the words on their line (a verified page's mark), right after them. */
  after?: ReactNode;
} & HTMLAttributes<HTMLSpanElement>) {
  const letters = Array.from(title);
  const both = wordsReadBothWays(title);
  const cut = both ? letters.length : letters.length - Math.min(KEPT_END, Math.ceil(letters.length / 2));
  const frame = appReadsFromRight() ? "rtl" : "ltr";
  const laid = both && frame === "ltr" ? frame : wordsDirection(title);
  const against = laid !== frame;
  return (
    <span {...rest} className={className ? `${styles.title} ${className}` : styles.title}
      dir={against ? laid : undefined} data-against-frame={against ? "" : undefined}>
      <span className={styles.whole}>{title}</span>
      <span className={styles.start} data-words={letters.slice(0, cut).join("")} aria-hidden="true" />
      {cut < letters.length ? <span className={styles.end} data-words={letters.slice(cut).join("")} aria-hidden="true" /> : null}
      {after ? <span className={styles.after}>{after}</span> : null}
    </span>
  );
}
