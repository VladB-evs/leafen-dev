import { BUSINESS_CALENDARS, type BusinessCalendar } from "../../shared/businessCalendar.generated";

export { BUSINESS_CALENDARS };

// The calendar a formula's nextWorkday() or addWorkdays() counts on when it
// names none: its workspace's, as the server says it (the workspace's
// workdayCalendar, business_calendar.go) — South Korea's where the
// workspace's owner keeps Seoul's time zone, else weekends alone. It is the
// owner's, never the viewer's, so every screen, the server, an agent and an
// export give one date for one formula.

const WEEKENDS_ONLY: BusinessCalendar = { weekend: [6, 0], years: [], holidays: {} };

let workspaceCalendar = "";

/** Keeps the open workspace's calendar's code, "" for weekends alone. */
export function setWorkspaceWorkdayCalendar(code: string | undefined) {
  workspaceCalendar = (code ?? "").toUpperCase();
}

/** The calendar a code names, the workspace's for ""; undefined for one Leafen hasn't. */
export function workdayCalendar(code: string): BusinessCalendar | undefined {
  const named = code || workspaceCalendar;
  return named ? BUSINESS_CALENDARS[named] : WEEKENDS_ONLY;
}
