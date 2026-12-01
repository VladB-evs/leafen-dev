import type { GraphProperty, GraphRow, GraphView } from "@/contentGraph";
import { databaseStarterLabel as label, databaseStarterProperties, type DatabaseStarterAuthor, type DatabaseStarterTemplate } from "@/lib/databaseStarterCatalog";
import { formatDateForProperty, formatTimestampForProperty } from "./dateUtils";
import { databaseStarterPreviewModel } from "./databaseStarterPreviewModel";
import { tableColumnSettings } from "./tablePropertyMenuModel";
import { projectVisibleProperties, tableColumnWidth } from "./tableViewModel";
import { compareTableGroups, tableGrouper } from "./tableGrouping";
import { chipStyle } from "./colors";
import { PropertyIcon } from "./PropertyIcon";
import { propertyDescription } from "./propertyDescription";
import { InfoIcon } from "../icons";
import sheet from "./databaseSheet";
import { statusGroupTitle } from "./StatusGroupLabel";
import titleStyles from "./CardRowTitle.module.css";
import { CardTitleIcon } from "./CardTitleIcon";
import styles from "./DatabaseStarterGallery.module.css";
import { PageIconGlyph } from "@/components/page/PageIcon";
import { displayDate } from "@/lib/displayDate";

type Option = { id: string; name: string; color?: string; colorFromGroup?: boolean };
function options(property: GraphProperty): Option[] {
  return Array.isArray(property.config.options) ? property.config.options as Option[] : [];
}
/**
 * An option's pill. The customizer's preview draws the made view's own (the
 * table's chip, a status's round with its dot), as Notion's preview is its
 * view (seen 2026-11-28 in Chrome at 1440, two tabs): its table cells and its
 * board's group heads alike. A thumbnail draws it small in the chip's
 * colours, a status's with its dot, as Notion's sketch in a suggestion's tip
 * (seen the same day).
 */
function OptionPill({ option, status, small, format }: { option: Option; status: boolean; small: boolean; format: (text: string) => string }) {
  if (small) return <span className={styles.tag} style={chipStyle(option.color)} data-status={status || undefined}>
    {status ? <i className={styles.statusDot} aria-hidden="true" /> : null}{format(option.name)}</span>;
  return <span className={sheet.chip} style={chipStyle(option.color)} data-status-chip={status ? "" : undefined}>
    <span className={sheet.chipText}>{format(option.name)}</span></span>;
}
function value(property: GraphProperty, format: (text: string) => string, small: boolean, row?: GraphRow, sample = 0,
  model?: ReturnType<typeof databaseStarterPreviewModel>, author?: DatabaseStarterAuthor) {
  const raw = row?.values[property.id]?.value;
  if (property.type === "select" || property.type === "status") {
    const option = row ? options(property).find(o => o.id === raw) : options(property)[sample % (options(property).length || 1)];
    return option ? <OptionPill option={option} status={property.type === "status"} small={small} format={format} /> : null;
  }
  if (row && property.type === "multi_select") {
    const ids = Array.isArray(raw) ? raw : [];
    if (!options(property).some(o => ids.includes(o.id))) return null;
    return <span className={styles.pills}>{options(property).filter(o => ids.includes(o.id)).map(o => <OptionPill key={o.id} option={o} status={false} small={small} format={format} />)}</span>;
  }
  if (row && property.type === "formula") return model?.formula(property, row);
  if (row && property.type === "button") return <span className={styles.tag}>{format(String((property.config.button as {label?: string})?.label ?? property.name))}</span>;
  if (property.type.endsWith("_by")) return <span><span className={styles.avatar} />{row ? author?.name : null}</span>;
  if (row && (property.type === "created_time" || property.type === "last_edited_time")) return formatTimestampForProperty(property.type === "created_time" ? row.createdAt : row.updatedAt, property);
  // A sketch's person is a face before a bar, as Notion's (seen 2026-11-28).
  if (!row) return property.type === "person" || property.type.endsWith("_by")
    ? <span className={styles.person}><span className={styles.avatar} /><span className={styles.skeleton} /></span> : <span className={styles.skeleton} />;
  if (typeof raw === "string" || typeof raw === "number") return format(String(raw));
  if (property.type === "date") return formatDateForProperty(raw, property);
  return null;
}

/** Metadata thumbnails never fetch rows. The customizer uses the exported examples. */
export function DatabaseStarterPreview({ title, icon, properties, rows, view, thumbnail = false, heading = true, titled = false, localize = true, author }: {
  title: string; icon?: string; properties: readonly GraphProperty[]; rows?: readonly GraphRow[]; view?: GraphView; thumbnail?: boolean; heading?: boolean;
  /** A thumbnail with its template's mark and name over it (a suggestion's tip: useStarterTip). */
  titled?: boolean;
  localize?: boolean;
  author?: DatabaseStarterAuthor;
}) {
  const format = localize ? label : (text: string) => text;
  const shown = thumbnail ? properties.slice(0, 3) : projectVisibleProperties({properties, ...tableColumnSettings(view?.config ?? {})});
  const model = databaseStarterPreviewModel(properties, rows ?? [], view, author?.id);
  const examples: (GraphRow | undefined)[] = rows ? model.rows : Array.from({ length: 3 }, () => undefined);
  const display = (p: GraphProperty, row?: GraphRow, i = 0) => value(p, format, thumbnail, row, i, model, author);
  const name = properties.find(p => p.type === "title");
  const titleNode = thumbnail ? titled ? <strong><span className={styles.sketchMark}><StarterTemplateIcon icon={icon} size={14} /></span>{title}</strong> : null
    : heading ? <strong><StarterTemplateIcon icon={icon} size={20} /> {title}</strong> : null;
  if (!thumbnail && view?.type === "list") {
    const status = properties.find(p => p.id === view.config.statusCheckboxPropertyId);
    return <div className={styles.preview}>{titleNode}{examples.map((row, i) => <div className={styles.listRow} key={row?.id ?? i}>
      {status ? <span className={styles.completion} aria-hidden="true">
      {row?.values[status.id]?.value === options(status).at(-1)?.id ? "✓" :
        row?.values[status.id]?.value === options(status)[1]?.id ? "−" : ""}
      </span> :
        null}
      {name ? display(name, row, i) : null}
    </div>)}</div>;
  }
  if (!thumbnail && view?.type === "timeline") {
    const start = properties.find(p => p.id === view.config.timelineBy), end = properties.find(p => p.id === view.config.timelineEndBy);
    const date = (p: GraphProperty | undefined, row?: GraphRow) => { const v = p && row?.values[p.id]?.value; return v && typeof v === "object" && "start" in v ? Date.parse(String(v.start)) : NaN; };
    const dates = examples.flatMap(row => [date(start, row), date(end, row)]).filter(Number.isFinite);
    const first = dates.length ? Math.min(...dates) : 0, last = dates.length ? Math.max(...dates) : 1, span = Math.max(last-first, 86400000);
    const group = properties.find(p => p.id === view.config.groupBy);
    const groups = group ? options(group).map(option => ({option, rows: examples.filter(row => row?.values[group.id]?.value === option.id)})) : [{option: undefined, rows: examples}];
    return <div className={styles.preview}>{titleNode}<div className={styles.timelineHeader}>{displayDate(dates.length ? first : Date.now())}<span>{dates.length ? displayDate(last) : ""}</span></div>
      {groups.map(({option, rows: groupedRows}) => <div key={option?.id ?? "all"}>{option ? <span className={styles.tag} data-color={option.color}>{format(option.name)}</span> : null}
      {groupedRows.map((row, i) => <div className={styles.timelineRow} key={row?.id ?? i}><span>{name ? display(name, row, i) : null}</span><div>
        {Number.isFinite(date(start,row)) ? <i style={{left: ((date(start,row)-first)/span*80)+"%",width:Math.max(5,Number.isFinite(date(end,row)) ? (date(end,row)-date(start,row))/span*80 : 5)+"%"}} /> : null}
      </div></div>)}</div>)}</div>;
  }
  if (view?.type === "board" && !thumbnail) {
    // The customizer's board is drawn as the made board, as Notion's preview
    // is its board (seen 2026-11-28 in Chrome at 1440, dark, dpr 2, two tabs):
    // its columns, heads and cards in the board's own parts, each card its
    // title with its page's icon over the view's shown properties that hold
    // a value, the grouping one left out as the board leaves it.
    const group = properties.find(p => p.id === view.config.groupBy);
    const cardProps = shown.filter(p => p.type !== "title" && p.id !== group?.id);
    return <div className={styles.preview} data-board>
      {titleNode}
      <div className={sheet.board} data-column-colors="true">{(group ? options(group) : [{ id: "", name: "" } as Option]).map(option => <section key={option.id}
        className={sheet.boardCol} data-group-color={option.colorFromGroup ? "default" : option.color}>
        <header className={sheet.boardColHead}><span className={sheet.boardGroupBtn}>{group?.type === "status"
          ? statusGroupTitle({ statusOption: true, color: option.color }, format(option.name))
          : <OptionPill option={option} status={false} small={false} format={format} />}</span></header>
        <div className={sheet.boardCards}>{examples.filter(row => !group || row?.values[group.id]?.value === option.id).map((row, i) => <div key={row?.id ?? i} className={sheet.boardCardSlot}>
          <article className={sheet.card} data-size="medium" data-starter-card>
            <span className={`${sheet.cardTitle} ${titleStyles.title}`} data-row-title="">{row ? <CardTitleIcon show size={18} className={sheet.cardTitleIcon}
              row={{ icon: row.icon ?? "", iconType: row.iconType, workspaceId: "", kind: "page", hasContent: false } as Parameters<typeof CardTitleIcon>[0]["row"]} /> : null}
              <span data-search-text>{name ? display(name, row, i) : null}</span></span>
            <div className={sheet.cardMeta}>{cardProps.map(p => <div key={p.id} className={sheet.cardLine}>{display(p, row, i)}</div>)}</div>
          </article></div>)}</div>
      </section>)}</div>
    </div>;
  }
  if (view?.type === "board") {
    const group = properties.find(p => p.id === view.config.groupBy);
    return <div className={styles.preview} data-board data-thumbnail>
      {titleNode}
      {/* A sketch's column: its group's pill (a status's with its dot) over a bar. */}
      <div className={styles.board}>{(group ? options(group) : [{ id: "", name: "" }]).map(option => <div key={option.id} data-color={option.color}>
        <OptionPill option={option} status={group?.type === "status"} small format={format} />
        <div className={styles.boardCard}>{shown.filter(p => p.type === "title").map(p => <strong key={p.id}>{display(p)}</strong>)}</div>
      </div>)}</div>
    </div>;
  }
  const groupProperty = !thumbnail && view?.type === "table" ? properties.find(p => p.id === view.config.groupBy) : undefined;
  const grouper = groupProperty ? tableGrouper({ ...groupProperty, name: format(groupProperty.name) }, { config: view?.config ?? {} }) : undefined;
  const groups = new Map<string, { descriptor: ReturnType<NonNullable<typeof grouper>>; rows: typeof examples }>();
  if (grouper && groupProperty) for (const row of examples) {
    const descriptor = grouper(row?.values[groupProperty.id]?.value);
    const group = groups.get(descriptor.key) ?? { descriptor, rows: [] };
    group.rows.push(row); groups.set(descriptor.key, group);
  }
  // A thumbnail's table is a sketch; the customizer's is drawn as the made
  // table (sheetTable): each column its view's width, each head its
  // property's mark, name and a described one's "i", the title in 500.
  const widths = shown.map(p => tableColumnWidth(view?.config ?? {}, p.id, p.type));
  const table = (entries: typeof examples) => thumbnail
    ? <table><thead><tr>{shown.map(p => <th key={p.id}>{format(p.name)}</th>)}</tr></thead>
      <tbody>{entries.map((row, i) => <tr key={row?.id ?? i}>{shown.map(p => <td key={p.id}>{display(p, row, i)}</td>)}</tr>)}</tbody></table>
    : <table className={styles.sheetTable} style={{ width: widths.reduce((sum, width) => sum + width, 0) }}>
      <colgroup>{shown.map((p, i) => <col key={p.id} style={{ width: widths[i] }} />)}</colgroup>
      <thead><tr>{shown.map(p => <th key={p.id}><span className={styles.sheetHead}>
        <span className={sheet.headGlyph}><span className={sheet.headGlyphIcon}><PropertyIcon property={p} size="regular" /></span></span>
        <span className={sheet.headName}>{format(p.name)}</span>
        {propertyDescription(p) ? <span className={sheet.headInfo}><InfoIcon size="tiny" /></span> : null}</span></th>)}</tr></thead>
      <tbody>{entries.map((row, i) => <tr key={row?.id ?? i}>{shown.map(p => <td key={p.id} data-title={p.type === "title" || undefined}>{display(p, row, i)}</td>)}</tr>)}</tbody></table>;
  return <div className={styles.preview} data-thumbnail={thumbnail || undefined}>
    {titleNode}
    <div className={styles.previewScroll}>
      {grouper ? [...groups.values()].sort((a, b) => compareTableGroups(a.descriptor, b.descriptor)).map(group => <div key={group.descriptor.key} data-starter-preview-group={group.descriptor.key}>
        <span className={styles.tag} data-color={group.descriptor.color}>{format(group.descriptor.label)}</span>{table(group.rows)}
      </div>) : table(examples)}
    </div>
  </div>;
}

/**
 * A template's sketch: its first view with no rows over the properties its
 * card names, the add window's card's and a suggestion's tip (useStarterTip)
 * alike; `titled` puts its mark and name over it.
 */
export function StarterSketch({ template, titled = false }: { template: DatabaseStarterTemplate; titled?: boolean }) {
  const properties = template.previewPropertyIds
    ? template.previewPropertyIds.flatMap(id => template.properties.find(p => p.id === id) ?? [])
    : databaseStarterProperties(template, template.features.filter(f => f.defaultOn).map(f => f.key));
  return <DatabaseStarterPreview title={label(template.name)} icon={template.icon} view={template.views[0]} properties={properties} thumbnail titled={titled} />;
}

/** A template's icon: a built-in one ("checkmark:green", the task tracker's as Notion's, seen 2026-11-05) drawn, an emoji written. */
export function StarterTemplateIcon({ icon, size }: { icon?: string; size: number }) {
  if (!icon) return null;
  return /^[a-z0-9-]+:[a-z]+$/.test(icon) ? <PageIconGlyph page={{ icon, iconType: "icon" }} size={size} /> : <>{icon}</>;
}
