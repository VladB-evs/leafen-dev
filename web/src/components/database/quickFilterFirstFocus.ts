/**
 * Where a quick filter's editor puts the focus as it opens, as Notion's: on its value field, a checkbox's states with
 * the first lit, or else its first control (a date's "시작일 ⌄"), ringed when keys opened it; a phone's sheet on
 * itself. Measured after the press only (no script in the page before it), Notion in Chrome 1440: 2026-11-15, a select
 * filter added from the toolbar, "z" typed went into its option search; 2026-11-17, a date's added with ↓ Enter or its
 * pill pressed, Enter opened "시작일 / 종료일" (the ring only by keys), a number's added by keys took "5".
 *
 * A date's value field is its day or its range's start, never a relative date's count nor a day named from today (its
 * field takes no typing): those open on "시작일 ⌄" (seen 2026-12-03 in Chrome in two tabs at different times, judged by
 * the screen and one typed letter: "지난 1 주" or "오늘" opened, "9" went nowhere and the ring came onto "시작일 ⌄"; a
 * day's and a range's field took the "9").
 */
export function focusQuickFilterEditor(editor: HTMLElement | null, phone: boolean) {
  const field = editor?.querySelector<HTMLElement>(
    "input:not([type='hidden'], :disabled, [data-relative-date-count]), textarea, [data-quick-filter-states]");
  (field ?? (phone ? null : editor?.querySelector<HTMLElement>("button:not(:disabled)")) ?? editor)?.focus();
}
