import type { PrintPaperFormat } from "./printExportDocument";
import { footTitles } from "./webKitPrintSheets";

/** The export's papers' widths in CSS pixels, as Chrome sizes them. */
const PAPER_WIDTH_PX: Readonly<Record<PrintPaperFormat, number>> = {
  A4: 793.7, A3: 1122.52, Letter: 816, Legal: 816, Tabloid: 1056,
};

/** How much narrower than the paper a title's box at a sheet's foot is: 0.375in on each side and 18px for the number. */
const TITLE_BOX_INSET_PX = 90;

/**
 * Centers each sheet's number on its title's lines, as Notion's PDF export's
 * foot does, where Chrome draws the foot from the document's margin boxes
 * (the browser and the Windows app; the Mac app draws its own,
 * desktop/print_file_darwin.m). CSS can't make the number's box follow the
 * title's beside it, so each title is laid out here as its box sets it
 * (workspace_export_print_sheets.go) and the number's foot raised by half the
 * lines over one.
 */
export function centerSheetNumbers(printed: Document, paper: PrintPaperFormat) {
  const css = Array.from(printed.querySelectorAll("style"), (style) => style.textContent ?? "").join("\n");
  const font = /@bottom-right\{content:counter\(page\);font:([^;]+);/u.exec(css)?.[1];
  const padding = /@bottom-right\{content:counter\(page\);[^}]*padding-bottom:([\d.]+in)/u.exec(css)?.[1];
  const line = font ? parseFloat(/\/([\d.]+)px/u.exec(font)?.[1] ?? "") : NaN;
  if (!font || !padding || !Number.isFinite(line)) return;
  const box = printed.createElement("div");
  box.style.cssText = `all:initial;display:block;position:absolute;visibility:hidden;font:${font}`;
  box.style.inlineSize = `${(PAPER_WIDTH_PX[paper] ?? PAPER_WIDTH_PX.A4) - TITLE_BOX_INSET_PX}px`;
  printed.documentElement.append(box);
  const { own, pages } = footTitles(printed);
  const rules: string[] = [];
  for (const { name, title } of [{ name: "", title: own }, ...pages]) {
    const page = name ? ` ${name}` : "";
    box.style.lineHeight = `${new RegExp(`@page${page}\\{@bottom-left\\{line-height:(\\d+)px\\}\\}`, "u").exec(css)?.[1] ?? line}px`;
    box.textContent = title;
    // Each page says its own, or one of a line would take the unnamed rule's raise.
    rules.push(`@page${page}{@bottom-right{padding-bottom:calc(${padding} + ${Math.max(0, box.offsetHeight - line) / 2}px)}}`);
  }
  box.remove();
  const style = printed.createElement("style");
  style.textContent = rules.join("");
  printed.head.append(style);
}
