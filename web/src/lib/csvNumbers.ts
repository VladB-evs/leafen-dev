/**
 * A CSV cell's number text as its importer writes numbers, as the server
 * reads it (workspace_import_csv_numbers.go), and as a number typed into a
 * cell reads (numberFormat.ts readTypedNumber): where they write a decimal
 * comma the point and the comma swap roles first ("169,64" 169.64,
 * "2.150.000,00" 2150000). Then a comma is the decimal mark before its last
 * one or two digits, the whole number before it digits alone or grouped in
 * threes by points or by commas ("1,234,56" 1234.56), or before more digits
 * after a whole number grouped by points ("1.234,567" 1234.567); before one
 * or two digits after a whole number grouped otherwise it is no number
 * ("12,3456,78"); any other comma is a thousands mark left out ("1,234"
 * 1234). Its text with a point for the decimal mark, or null.
 */
export function csvNumberText(value: string, decimalComma: boolean): string | null {
  let text = decimalComma ? value.replace(/[.,]/gu, (mark) => (mark === "." ? "," : ".")) : value;
  let sign = "";
  if (text.startsWith("-") || text.startsWith("+")) [sign, text] = [text[0], text.slice(1)];
  const comma = text.lastIndexOf(",");
  if (comma >= 0) {
    const whole = text.slice(0, comma), fraction = text.slice(comma + 1);
    const decimal = `${sign}${whole.replace(/[.,]/gu, "")}.${fraction}`;
    if (/^\d{1,2}$/u.test(fraction)) return grouped(whole) ? decimal : null;
    if (/^\d+$/u.test(fraction) && whole.includes(".") && grouped(whole)) return decimal;
  }
  return sign + text.replaceAll(",", "");
}

// Digits alone, or one to three digits then groups of three, all parted by points or all by commas.
function grouped(whole: string) {
  if (!/[.,]/u.test(whole)) return /^\d*$/u.test(whole);
  return /^\d{1,3}(?:\.\d{3})+$/u.test(whole) || /^\d{1,3}(?:,\d{3})+$/u.test(whole);
}
