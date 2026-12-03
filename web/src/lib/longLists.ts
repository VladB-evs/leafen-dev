/**
 * Lists as long as what a person brings in — a file's rows, a column's files,
 * a block's lines — read one item at a time rather than spread into a call's
 * arguments: a browser takes only so many arguments, and a CSV of 200,000
 * rows chosen in the CSV window stopped with "Maximum call stack size
 * exceeded", its preview empty and nothing said.
 */

/** The greatest length among the items, and at least floor. */
export function longestLength(items: Iterable<{ readonly length: number }>, floor = 0): number {
  let longest = floor;
  for (const item of items) if (item.length > longest) longest = item.length;
  return longest;
}

/** Adds the items to the end of the list, in their order. */
export function appendEach<T>(list: T[], items: Iterable<T>): T[] {
  for (const item of items) list.push(item);
  return list;
}
