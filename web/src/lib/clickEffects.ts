import { prefersReducedMotion } from "./motion";

/** What a page button may show over the window once a press of it has run, kept as its block's `clickEffect`. */
export const CLICK_EFFECTS = ["confetti", "fireworks", "hearts", "stars", "snow"] as const;
export type ClickEffect = (typeof CLICK_EFFECTS)[number];

export function clickEffectOf(content: Record<string, unknown>): ClickEffect | null {
  return CLICK_EFFECTS.find((effect) => effect === content.clickEffect) ?? null;
}

type Point = { x: number; y: number };
type Particle = {
  x: number; y: number; vx: number; vy: number; gravity: number; drag: number;
  size: number; tone: Tone; glyph?: string; round?: boolean; angle: number; spin: number; sway: number;
  /** Seconds before it appears, and how long it then stays. */
  delay: number; life: number;
};

/** The theme's accent colours, each particle one of them (`--c-accent-…`). */
const TONES = ["red", "orange", "yellow", "green", "blue", "purple", "pink"] as const;
type Tone = (typeof TONES)[number];
const between = (low: number, high: number) => low + Math.random() * (high - low);
const oneOf = <T,>(values: readonly T[]) => values[Math.floor(Math.random() * values.length)]!;
const many = (count: number, make: () => Particle) => Array.from({ length: count }, make);

function particle(at: Point, angle: number, speed: number, rest: Partial<Particle>): Particle {
  return { x: at.x, y: at.y, vx: Math.cos(angle) * speed, vy: Math.sin(angle) * speed, gravity: 0, drag: 0,
    size: 8, tone: oneOf(TONES), angle: between(0, Math.PI * 2), spin: 0, sway: 0, delay: 0, life: 2, ...rest };
}

/** An effect's particles, from the pressed button or over the window. */
const EFFECTS: Record<ClickEffect, (from: Point, width: number, height: number) => Particle[]> = {
  confetti: (from) => many(150, () => particle(from, between(-Math.PI * 0.85, -Math.PI * 0.15), between(300, 900),
    { gravity: 900, drag: 1.6, size: between(6, 11), spin: between(-12, 12), life: between(1.6, 2.8) })),
  fireworks: (_, width, height) => Array.from({ length: 5 }, (__, burst) => {
    const at = { x: between(width * 0.15, width * 0.85), y: between(height * 0.15, height * 0.5) }, tone = oneOf(TONES);
    return many(60, () => particle(at, between(0, Math.PI * 2), between(40, 420),
      { gravity: 160, drag: 2.2, size: between(3, 6), round: true, tone, delay: burst * 0.28, life: between(0.9, 1.5) }));
  }).flat(),
  hearts: (from) => many(36, () => particle({ x: from.x + between(-50, 50), y: from.y }, -Math.PI / 2 + between(-0.5, 0.5), between(90, 260),
    { gravity: -40, drag: 0.5, size: between(16, 30), glyph: "♥", tone: oneOf(["red", "pink"]),
      angle: 0, sway: between(20, 60), delay: between(0, 0.5), life: between(1.5, 2.6) })),
  stars: (from) => many(48, () => particle(from, between(0, Math.PI * 2), between(150, 560),
    { gravity: 220, drag: 2, size: between(14, 28), glyph: "★", tone: oneOf(["yellow", "orange"]),
      spin: between(-6, 6), life: between(1, 1.8) })),
  snow: (_, width) => many(160, () => particle({ x: between(0, width), y: -20 }, Math.PI / 2, between(120, 260),
    { gravity: 20, size: between(10, 22), glyph: "❄", tone: "blue",
      spin: between(-2, 2), sway: between(15, 45), delay: between(0, 1.4), life: between(2.5, 4) })),
};

/** Draws an effect on a canvas of its own over the window, which takes no press and goes once the last particle has. */
export function playClickEffect(effect: ClickEffect, from: Point) {
  if (prefersReducedMotion()) return;
  const width = window.innerWidth, height = window.innerHeight, scale = window.devicePixelRatio || 1;
  const canvas = document.createElement("canvas");
  const context = canvas.getContext("2d");
  if (!context) return;
  canvas.width = width * scale; canvas.height = height * scale;
  canvas.setAttribute("aria-hidden", "true");
  canvas.dataset.clickEffect = effect;
  Object.assign(canvas.style, { position: "fixed", top: "0", left: "0", width: `${width}px`, height: `${height}px`,
    pointerEvents: "none", zIndex: "2147483647" });
  document.body.append(canvas);
  const theme = getComputedStyle(canvas);
  const paint = new Map(TONES.map((tone) => [tone, theme.getPropertyValue(`--c-accent-${tone}`).trim()]));
  context.scale(scale, scale);
  context.textAlign = "center"; context.textBaseline = "middle";
  const particles = EFFECTS[effect](from, width, height);
  const start = performance.now();
  let last = start;
  const frame = (now: number) => {
    const time = (now - start) / 1000, step = Math.min((now - last) / 1000, 0.05);
    last = now;
    context.clearRect(0, 0, width, height);
    let left = false;
    for (const one of particles) {
      const age = time - one.delay;
      if (age >= one.life) continue;
      left = true;
      if (age < 0) continue;
      const slow = Math.exp(-one.drag * step);
      one.vx *= slow; one.vy = one.vy * slow + one.gravity * step;
      one.x += (one.vx + Math.sin(age * 4 + one.delay * 9) * one.sway) * step; one.y += one.vy * step;
      one.angle += one.spin * step;
      context.save();
      context.globalAlpha = Math.min(1, (one.life - age) / (one.life * 0.35));
      context.fillStyle = paint.get(one.tone)!;
      context.translate(one.x, one.y);
      context.rotate(one.glyph && !one.spin ? 0 : one.angle);
      if (one.glyph) {
        context.font = `${one.size}px sans-serif`;
        context.fillText(one.glyph, 0, 0);
      } else if (one.round) {
        context.beginPath(); context.arc(0, 0, one.size / 2, 0, Math.PI * 2); context.fill();
      } else {
        // A strip of paper, turning over as it falls.
        context.fillRect(-one.size / 2, -one.size / 4, one.size, (one.size / 2) * Math.abs(Math.cos(age * 9 + one.delay)) + 1);
      }
      context.restore();
    }
    if (left) window.requestAnimationFrame(frame);
    else canvas.remove();
  };
  window.requestAnimationFrame(frame);
}
