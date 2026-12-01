import { ChevronRight } from "@/icons/leafen";
import type { RichTextParts } from "@/lib/richTextSummary";
import type { TextSpan } from "@/lib/types";
import { PersonValueLookArea } from "../database/PersonBadge";
import { RichTextLine } from "../database/RichTextCellText";
import { HistoryValue, PAGE_HISTORY_PEOPLE_TYPES, type PageHistoryProperty } from "../PageHistoryProperties";
import styles from "./UpdatePropertyValue.module.css";

/**
 * A database page's property value in an update, the one part the page's
 * updates tab and the workspace's updates draw it with, as Notion's both
 * draw it (seen 2026-11-13): a text by its words, those the update added
 * marked; any other as its cell shows it — an option as its 18px chip in
 * 12px type, a number in its format — after the one it replaced and a
 * faint 14px "›", 6px either side ("1234.5 › 7", "완료 › 진행 중", Notion's
 * both, seen 2026-11-14). Several options sit 4px apart and several people
 * 8px apart, each their 18px face and 12px name as a card's, with nothing
 * between them (Notion's page updates, seen 2026-11-30 in two tabs at two
 * times: two people after "비어 있음 ›", "Alpha Beta"). A cleared value is
 * its old one, which the caller strikes.
 */
export function UpdatePropertyValue({ property, value, was, words, spans }: {
  property: PageHistoryProperty;
  /** The value shown, as stored: the new one, or the old one where it was cleared. */
  value: unknown;
  /** The value it replaced, as stored, for a kind other than words; none where it had none. */
  was?: unknown;
  /** A text's words split around what the update added to them, and its spans so. */
  words?: RichTextParts<string>;
  spans?: RichTextParts<TextSpan[]>;
}) {
  if (words) return (
    <>
      <RichTextLine text={words.before} spans={spans?.before} />
      {words.added ? <span data-added><RichTextLine text={words.added} spans={spans?.added} /></span> : null}
      <RichTextLine text={words.after} spans={spans?.after} />
    </>
  );
  // A box unchecked held nothing to replace.
  const replaced = !(was === null || was === undefined || was === "" || was === false || (Array.isArray(was) && was.length === 0));
  const people = PAGE_HISTORY_PEOPLE_TYPES.has(property.type);
  const part = (shown: unknown) => (
    <span className={styles.part} data-update-people={people ? "" : undefined}><HistoryValue property={property} value={shown} /></span>
  );
  return (
    <PersonValueLookArea look="card">
      <span className={styles.value}>
        {replaced ? <>{part(was)}<ChevronRight size="tiny" aria-hidden="true" /></> : null}
        {part(value)}
      </span>
    </PersonValueLookArea>
  );
}
