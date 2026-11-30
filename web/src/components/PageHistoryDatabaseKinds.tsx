import type { CSSProperties, ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { PageHistoryRowMark } from "@/lib/pageHistoryChanges";
import type { Page } from "@/lib/types";
import type { PageHistoryDatabase, PageHistoryDatabaseProperty, PageHistoryDatabaseView } from "@/pageHistoryWire.generated";
import sheet from "./database/databaseSheet";
import { projectBoardColumns } from "./database/boardViewModel";
import titleStyles from "./database/CardRowTitle.module.css";
import { CardTitleIcon } from "./database/CardTitleIcon";
import { PageIconGlyph } from "./page/PageIcon";
import { chipStyle } from "./database/colors";
import { statusGroupTitle } from "./database/StatusGroupLabel";
import { isTableGroupProperty } from "./database/tableGrouping";
import { orderViewProperties } from "./database/viewPropertyOrder";
import { PageHistoryCellValue } from "./PageHistoryCellValue";
import type { PageHistoryMarks } from "./usePageHistoryMarks";
import styles from "./PageHistoryDatabaseKinds.module.css";

/** The layouts a version's preview draws as their own, as Notion's preview does; others show as its table. */
const KINDS = new Set(["list", "board", "gallery"]);

type KindProps = {
  database: PageHistoryDatabase;
  view: PageHistoryDatabaseView;
  /** Its rows with what the version changed in each. */
  rows: readonly PageHistoryRowMark[];
  colorOf?: PageHistoryMarks["color"];
  workspaceId?: string;
};

/**
 * A version's database drawn as the view chosen lays it out, read only, as
 * Notion's preview draws it (seen 2026-11-30 in Chrome at 1440, dpr 1, two
 * tabs at different times): a list as its rows, a board as its groups'
 * columns of cards, a gallery as its cards, each as the view draws them on
 * the page, by its shown properties, without its "+ 새 페이지", handles or
 * hover; a row the version added on its author's tint. A calendar, a
 * timeline and the other layouts show as the table (undefined here).
 */
export function PageHistoryDatabaseKind(props: KindProps): ReactNode {
  if (!KINDS.has(props.view.type)) return undefined;
  return (
    <div className={styles.kind} data-history-database-kind={props.view.type} data-page-history-database-view={props.database.blockId}>
      {props.view.type === "list" ? <HistoryList {...props} /> : props.view.type === "board" ? <HistoryBoard {...props} /> : <HistoryGallery {...props} />}
    </div>
  );
}

/** Whether the preview draws this view of the database as its own layout: a board only by a property's options. */
export function pageHistoryDrawsKind(database: PageHistoryDatabase, view: PageHistoryDatabaseView | undefined) {
  if (!view || !KINDS.has(view.type)) return false;
  return view.type !== "board" || OPTION_GROUPS.has(boardGroupOf(database.properties ?? [], view)?.type ?? "");
}

// The kinds a board groups by when its settings name none, in Notion's order (viewLayoutDefaults boardGroupDefault).
const BOARD_GROUP_PREFERENCE = ["status", "select", "person", "multi_select", "relation"];
// The groups the preview draws as a board's columns: a property's options.
const OPTION_GROUPS = new Set(["status", "select", "multi_select"]);

/** The property a board groups by: the one its settings name, else its default (viewLayoutDefaults boardGroupPropertyId). */
function boardGroupOf(properties: readonly PageHistoryDatabaseProperty[], view: PageHistoryDatabaseView) {
  const own = properties.find((property) => property.id === view.display?.groupBy);
  if (own && isTableGroupProperty(own)) return own;
  for (const type of BOARD_GROUP_PREFERENCE) {
    const found = properties.find((property) => property.type === type);
    if (found) return found;
  }
  return undefined;
}

/**
 * The properties a view shows, in its order, its title among them, as the
 * view lists them on the page (queryProjection visibleViewProperties): those
 * it lists, else all it doesn't hide; a view brought from Notion its listed
 * ones in their order, the title too.
 */
function shownProperties(properties: readonly PageHistoryDatabaseProperty[], view: PageHistoryDatabaseView) {
  const display = view.display ?? {};
  const ids = (key: string) => Array.isArray(display[key]) ? (display[key] as unknown[]).map(String) : undefined;
  const imported = typeof display.notionViewId === "string" || Array.isArray(display.notionPropertySettings);
  const visible = ids("visibleProperties") ?? (view.type === "gallery" && Array.isArray(display.notionPropertySettings) ? [] : undefined);
  const hidden = new Set(ids("hiddenProperties") ?? []);
  const ordered = orderViewProperties(properties, ids("propertyOrder"));
  if (visible && imported) {
    const byId = new Map(properties.map((property) => [property.id, property]));
    const listed = visible.flatMap((id) => byId.get(id) ? [byId.get(id)!] : []);
    const title = ordered.find((property) => property.type === "title");
    return title && !listed.includes(title) ? [title, ...listed] : listed;
  }
  return ordered.filter((property) => property.type === "title" || (visible ? visible.includes(property.id) : !hidden.has(property.id)));
}

function rowTitle(row: PageHistoryRowMark["row"], properties: readonly PageHistoryDatabaseProperty[]) {
  const title = properties.find((property) => property.type === "title");
  return String(row.values[title?.id ?? ""]?.value ?? "").trim();
}

function rowPage(row: PageHistoryRowMark["row"], workspaceId?: string) {
  return { icon: row.icon ?? "", iconType: (row.iconType || "none") as Page["iconType"], workspaceId: workspaceId ?? "", hasContent: row.hasContent === true, kind: "page" as const };
}

/** What a list shows before its title and after it, as the list's own (listViewModel listRowSides). */
function listSides(shown: readonly PageHistoryDatabaseProperty[]) {
  const titleAt = shown.findIndex((property) => property.type === "title");
  const beside = (property: PageHistoryDatabaseProperty) => property.type !== "title";
  return { leading: shown.slice(0, Math.max(titleAt, 0)).filter(beside), others: shown.slice(titleAt + 1).filter(beside) };
}

/** A row's change on its author's tint, as the table marks it (PageHistoryDatabaseTable). */
function marked({ row, change }: PageHistoryRowMark, colorOf?: PageHistoryMarks["color"]) {
  return {
    "data-history-row": row.id,
    "data-history-row-change": change,
    style: change ? { "--history-change-color": colorOf?.({ row: row.id }) } as CSSProperties : undefined,
  };
}

function Value({ property, mark, properties }: { property: PageHistoryDatabaseProperty; mark: PageHistoryRowMark; properties: readonly PageHistoryDatabaseProperty[] }) {
  const { row } = mark;
  return <PageHistoryCellValue property={property} cell={row.values[property.id]}
    version={{ id: row.id, title: rowTitle(row, properties), values: row.values, properties }} />;
}

/**
 * A list's rows, as the list draws them (DatabaseSecondaryViews .listRow,
 * Notion's preview, measured 2026-11-30 at 1440: 30px rows 2px apart from
 * 5px under the tab bar, the page's 18px icon 6px in, the name 14px at 500
 * after it; what the view lists before its title before it, the rest at the
 * row's end).
 */
function HistoryList({ database, view, rows, colorOf, workspaceId }: KindProps) {
  const { t } = useTranslation("common");
  const properties = database.properties ?? [];
  const { leading, others } = listSides(shownProperties(properties, view));
  const field = (mark: PageHistoryRowMark) => (property: PageHistoryDatabaseProperty) => (
    <span key={property.id} className={sheet.listField} data-value-type={property.type}
      data-history-cell-changed={mark.changed?.has(property.id) ? "true" : undefined}>
      <span className={styles.listValue}><Value property={property} mark={mark} properties={properties} /></span>
    </span>
  );
  // A value's share of the row, past which it ends in "…", as the list's own (ListViewRow valueShare).
  const share = { "--list-value-share": `${Math.floor(100 / (leading.length + others.length + 1))}cqi` } as CSSProperties;
  return (
    <div className={sheet.list}>
      {rows.map((mark) => (
        <div key={mark.row.id} className={styles.listLine}>
          <div className={`${sheet.listRow} ${styles.listRow}`} {...marked(mark, colorOf)} style={{ ...share, ...marked(mark, colorOf).style }}>
            {leading.length ? <span className={sheet.listLead}>{leading.map(field(mark))}</span> : null}
            {view.display?.showPageIcons === false ? null : (
              <span className={sheet.listIcon}><PageIconGlyph page={rowPage(mark.row, workspaceId)} size={18} fallback="file" /></span>
            )}
            <span className={sheet.listTitle}>{rowTitle(mark.row, properties) || t("labels.untitled")}</span>
            <span className={sheet.listMeta}>{others.map(field(mark))}</span>
          </div>
        </div>
      ))}
    </div>
  );
}

/** A card's title and the values it shows under it, as a board's and a gallery's card draws them. */
function CardBody({ mark, shown, properties, workspaceId, titleClass, metaClass, pageIcons }: {
  mark: PageHistoryRowMark; shown: readonly PageHistoryDatabaseProperty[]; properties: readonly PageHistoryDatabaseProperty[];
  workspaceId?: string; titleClass: string; metaClass: string; pageIcons: boolean;
}) {
  const { t } = useTranslation("common");
  const values = shown.filter((property) => property.type !== "title" && mark.row.values[property.id]?.value != null);
  return (
    <>
      <span className={`${titleClass} ${titleStyles.title}`}>
        <CardTitleIcon row={rowPage(mark.row, workspaceId)} show={pageIcons} size={18} className={sheet.cardTitleIcon} />
        {rowTitle(mark.row, properties) || t("labels.untitled")}
      </span>
      {values.length ? (
        <div className={metaClass}>
          {values.map((property) => (
            <span key={property.id} className={sheet.cardLine} data-history-cell-changed={mark.changed?.has(property.id) ? "true" : undefined}>
              <Value property={property} mark={mark} properties={properties} />
            </span>
          ))}
        </div>
      ) : null}
    </>
  );
}

/**
 * A gallery's cards, as the gallery draws them (DatabaseSecondaryViews
 * .gallery, Notion's preview, measured 2026-11-30 at 1440: 284px cards 16px
 * apart in a 884px row, 16px under the tab bar, a card with no preview its
 * 15px title 8px and 10px in). A page's preview over its card isn't drawn.
 */
function HistoryGallery({ database, view, rows, colorOf, workspaceId }: KindProps) {
  const properties = database.properties ?? [];
  const shown = shownProperties(properties, view);
  const size = typeof view.display?.cardSize === "string" ? view.display.cardSize : undefined;
  return (
    <div className={sheet.gallery} data-size={size}>
      {rows.map((mark) => (
        <div key={mark.row.id} className={styles.cardMark} {...marked(mark, colorOf)}>
          <div className={`${sheet.galleryCard} ${styles.card}`} data-wrap={view.display?.wrap === true ? "true" : undefined}>
            <div className={sheet.galleryBody}>
              <CardBody mark={mark} shown={shown} properties={properties} workspaceId={workspaceId}
                titleClass={sheet.galleryTitle} metaClass={sheet.galleryMeta} pageIcons={view.display?.showPageIcons !== false} />
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}

/**
 * A board's columns by the property it groups by, each its option's chip
 * over its cards, the one for no value last, as the board draws them
 * (DatabaseBoardGroups, Notion's preview, seen 2026-11-30 at 1440: 276px
 * columns 12px apart on their options' washes, 260px cards); one grouped by
 * a property with no options shows as the table (pageHistoryDrawsKind).
 */
function HistoryBoard({ database, view, rows, colorOf, workspaceId }: KindProps) {
  const { t } = useTranslation("boardView");
  const properties = database.properties ?? [];
  const shown = shownProperties(properties, view);
  const group = boardGroupOf(properties, view);
  const listed = group?.config.options;
  const options = (Array.isArray(listed) ? listed : []) as Array<{ id: string; name: string; color?: string }>;
  const hidden = new Set(Array.isArray(view.display?.hiddenGroups) ? (view.display.hiddenGroups as unknown[]).map(String) : []);
  const columns = projectBoardColumns({
    rows, options: options.map((option) => ({ id: option.id, name: option.name, color: option.color, ...(group?.type === "status" ? { statusOption: true } : {}) })),
    membership: (mark: PageHistoryRowMark) => {
      const value = group ? mark.row.values[group.id]?.value : undefined;
      return Array.isArray(value) ? value.map(String) : value == null || value === "" ? [] : [String(value)];
    },
    emptyLabel: t("noValue", { groupName: group?.name ?? "" }),
  }).filter((column) => !hidden.has(column.key) && (column.key !== "__none" || column.rows.length > 0 || group?.type !== "status"));
  const size = typeof view.display?.cardSize === "string" ? view.display.cardSize : undefined;
  return (
    <div className={`${sheet.board} ${styles.board}`} data-size={size} data-column-colors={String(view.display?.boardColumnColors !== false)}>
      {columns.map((column) => (
        <section key={column.key} className={sheet.boardCol} data-group-color={column.color}>
          <header className={sheet.boardColHead}>
            <span className={styles.boardHead}>
              {statusGroupTitle(column, column.label) ?? (column.color ? <span className={sheet.chip} style={chipStyle(column.color)}>
                <span className={sheet.chipText}>{column.label}</span></span> : <span className={sheet.boardNoGroup}>{column.label}</span>)}
            </span>
          </header>
          <div className={sheet.boardCards}>
            {column.rows.map((mark) => (
              <div key={mark.row.id} className={`${sheet.boardCardSlot} ${styles.cardMark}`} {...marked(mark, colorOf)}>
                <div className={`${sheet.card} ${styles.card}`} data-size={size}>
                  <CardBody mark={mark} shown={shown} properties={properties} workspaceId={workspaceId}
                    titleClass={sheet.cardTitle} metaClass={sheet.cardMeta} pageIcons={view.display?.showPageIcons !== false} />
                </div>
              </div>
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}
