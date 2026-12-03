import type { DbProperty, ViewFilter } from "@/lib/types";
import { dateRangeFilterValue } from "@/shared/database/queryFilterPolicy";
import { DateFilterCalendar, useRangePick } from "./DateFilterEditor";
import { PhoneDateField } from "./PhoneDateField";
import { dateFilterLabels } from "./databaseFilterLabels";
import { effectiveFilterOperator } from "./databaseFilterPolicy";
import styles from "./DatabasePhoneFilterValues.module.css";
import screenStyles from "./PhoneRuleDateScreens.module.css";

/**
 * "범위 내": its fields over the month, its ends picked in turn (useRangePick); "ⓧ" empties one alone, no press of
 * its label raising the keyboard. In a filter's sheet the month is a card under them; on a rule's screen of its own
 * (`onScreen`, PhoneRuleRangeScreen) the fields keep their white boxes and the month runs across the screen.
 */
export function PhoneDateRangeFilterValue({ filter, property, onScreen = false, onChange }: {
  filter: ViewFilter;
  property: DbProperty;
  onScreen?: boolean;
  onChange(patch: Partial<ViewFilter>): void;
}) {
  const dateLabels = dateFilterLabels();
  const operator = effectiveFilterOperator(property, filter.operator);
  const range = dateRangeFilterValue(filter.value);
  const write = (next: { start?: string; end?: string }) => onChange({
    operator, value: { ...(next.start ? { start: next.start } : {}), ...(next.end ? { end: next.end } : {}) },
  });
  const { due, setDue, pick } = useRangePick(range, write);
  const ends = [
    { part: "start" as const, day: range.start, label: dateLabels.rangeStartFor(property.name) },
    { part: "end" as const, day: range.end, label: dateLabels.rangeEndFor(property.name) },
  ];
  return (
    <div className={onScreen ? screenStyles.range : styles.stack} data-date-filter-value="range">
      {ends.map(({ part, day, label }) => (
        <label key={part} className={styles.rangeField} data-range-part={part}>
          <PhoneDateField className={styles.dayValue} value={day} ariaLabel={label} onFocus={() => setDue(part)}
            onChange={(next) => write({ ...range, [part]: next ?? undefined })} onClear={() => write({ ...range, [part]: undefined })} />
        </label>
      ))}
      <div className={onScreen ? screenStyles.rangeCalendar : styles.card}>
        <DateFilterCalendar phone start={range.start} end={range.end} due={due} onPick={pick} />
      </div>
    </div>
  );
}
