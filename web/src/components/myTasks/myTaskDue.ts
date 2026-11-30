import type { DatabaseMyTask, DatabaseMyTaskDue } from "@/databaseToolbarConfigWire.generated";
import { dateOnWritersClock } from "@/lib/writerClock";

// A task's due date in "내 작업": the whole date its database keeps — its
// days, the time zone it keeps its times on, its reminder and its deadline —
// read, shown and written whole, so a change made there keeps what it didn't
// change and takes its new day's offset on its zone, as the task's own table
// does (2026-11-29: "내 작업" carried the days alone, and a day changed there
// lost the date's reminder, deadline and zone and kept its old offset).

const PARTS = ["start", "end", "timeZone", "reminder", "deadline"] as const;

/** A date value — "start", "start/end" or {start, end, timeZone, reminder, deadline} — as a due date, or null for none. */
export function dueValue(value: unknown): DatabaseMyTaskDue | null {
  if (typeof value === "string") {
    const [start = "", end = ""] = value.split("/").map((part) => part.trim());
    return start ? { start, ...(end ? { end } : {}) } : null;
  }
  if (!value || typeof value !== "object" || Array.isArray(value)) return null;
  const date = value as Record<string, unknown>;
  if (typeof date.start !== "string" || !date.start.trim()) return null;
  return Object.fromEntries(PARTS.flatMap((part) =>
    typeof date[part] === "string" && date[part] ? [[part, date[part]]] : [])) as DatabaseMyTaskDue;
}

/**
 * A date written to a task's due date — a cell's, a pasted one, a step of
 * ⌘Z — as its database will keep it: its times on the clock they were set on
 * (writerClock.ts), the rule every view of a database writes a date by.
 */
export const dueWritten = (value: unknown): DatabaseMyTaskDue | null => dueValue(dateOnWritersClock(value));

/** A task's due date as its database keeps it, or null. */
export const dueOf = (task: DatabaseMyTask): DatabaseMyTaskDue | null =>
  task.due ?? (task.dueStart ? dueValue({ start: task.dueStart, end: task.dueEnd }) : null);

/** A task with a due date over its own: the whole date, and its days as the list's own order reads them. */
export function taskWithDue(task: DatabaseMyTask, due: DatabaseMyTaskDue | null): DatabaseMyTask {
  const shown: DatabaseMyTask = { ...task, dueStart: due?.start ?? "", dueEnd: due?.end ?? "" };
  if (due) shown.due = due;
  else delete shown.due;
  return shown;
}

/** Whether two due dates are one date, part for part. */
export const sameDue = (left: DatabaseMyTaskDue | null, right: DatabaseMyTaskDue | null) =>
  PARTS.every((part) => (left?.[part] ?? "") === (right?.[part] ?? ""));
