/**
 * Where a timeline's dependency link is drawn, from its predecessor bar's end
 * to its successor bar's start, along the reading direction — the one place
 * its line, arrowhead and ✕ are placed (TimelineDependencyArrows).
 *
 * As Notion's (read 2026-12-03 in Chrome at 1440, dpr 2, on an owner's
 * synthetic timeline: links forward, backward, up and down, at the month and
 * two-week zooms, grouped and not; the same at every one): the line starts 1
 * inside the predecessor's end and runs straight for 5; its tip stands 3
 * before the successor's start. Between them it is a straight slope from 21
 * past its start to 21 before its tip, its two corners rounded over 16 on
 * either side (their control points 8 from the corner). It comes in level for
 * the last 5: an open arrowhead (two 2px strokes, 5 back and 6 to either side
 * of the tip) on a line that stops 1.5 short of the tip, so the line does not
 * poke through it. Pointed at, the arrowhead gives way to the ✕ and the line
 * reaches the tip; the ✕'s 16px box stands 13 before the tip and 10 above
 * the line, its far side on the successor's start.
 */
export type TimelineDependencyEnds = { x1: number; y1: number; x2: number; y2: number };

const INTO_PREDECESSOR = 1;
const BEFORE_SUCCESSOR = 3;
const LEVEL = 5;
const CORNER = 16;
const SHORT_OF_TIP = 1.5;
const MARK_BEFORE_TIP = 13;
const MARK_ABOVE = 10;

const at = (value: number) => Math.round(value * 100) / 100;

/** The line's path (to the tip when `reaching`, else 1.5 short of it under the arrowhead) and the ✕'s top-start corner. */
export function timelineDependencyLine({ x1, y1, x2, y2 }: TimelineDependencyEnds, reaching: boolean) {
  const start = x1 - INTO_PREDECESSOR, tip = x2 - BEFORE_SUCCESSOR;
  // The slope's corners, and its direction from the first to the second.
  const fromX = start + LEVEL + CORNER, toX = tip - LEVEL - CORNER;
  const run = toX - fromX, rise = y2 - y1, length = Math.hypot(run, rise);
  const ux = length ? run / length : 1, uy = length ? rise / length : 0;
  const corner = Math.min(CORNER, length / 2), half = corner / 2;
  const end = reaching ? tip : tip - SHORT_OF_TIP;
  const d = [
    `M ${at(start)} ${at(y1)}`,
    `L ${at(fromX - corner)} ${at(y1)}`,
    `C ${at(fromX - half)} ${at(y1)} ${at(fromX + ux * half)} ${at(y1 + uy * half)} ${at(fromX + ux * corner)} ${at(y1 + uy * corner)}`,
    `L ${at(toX - ux * corner)} ${at(y2 - uy * corner)}`,
    `C ${at(toX - ux * half)} ${at(y2 - uy * half)} ${at(toX + half)} ${at(y2)} ${at(toX + corner)} ${at(y2)}`,
    `L ${at(end)} ${at(y2)}`,
  ].join(" ");
  return { d, mark: { x: at(tip - MARK_BEFORE_TIP), y: at(y2 - MARK_ABOVE) } };
}
