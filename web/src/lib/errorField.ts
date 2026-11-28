/**
 * One field of a failure whose shape isn't known, read so the reading
 * itself can't fail: undefined for what isn't an object, and for a field
 * whose read throws (a getter's, a proxy's). What the product says of a
 * failure — its words, its reference, the disk's refusal — never becomes a
 * failure of its own, nor carries what the thrown words held out to a
 * screen or a log. The web build refuses a failure's field read any other
 * way (scripts/check-error-field-reads.mjs).
 */
export function errorField(error: unknown, name: string): unknown {
  if ((typeof error !== "object" || error === null) && typeof error !== "function") {
    return undefined;
  }
  try {
    return Reflect.get(error, name);
  } catch {
    return undefined;
  }
}
