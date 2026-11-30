// A request's amount in the currency of the page it is about, written as Leafen writes that page's number: the
// amount property's number format names the currency (by the format menu's names). One about no page, or whose
// amount property is a plain number, is written as a number alone — every amount read "원" whatever it was.
const CURRENCIES = {
  dollar: "USD", australian_dollar: "AUD", canadian_dollar: "CAD", singapore_dollar: "SGD", euro: "EUR",
  pound: "GBP", yen: "JPY", ruble: "RUB", rupee: "INR", won: "KRW", yuan: "CNY", real: "BRL", lira: "TRY",
  rupiah: "IDR", franc: "CHF", hong_kong_dollar: "HKD", new_zealand_dollar: "NZD", krona: "SEK",
  norwegian_krone: "NOK", mexican_peso: "MXN", rand: "ZAR", new_taiwan_dollar: "TWD", danish_krone: "DKK",
  zloty: "PLN", baht: "THB", forint: "HUF", koruna: "CZK", shekel: "ILS", chilean_peso: "CLP",
  philippine_peso: "PHP", dirham: "AED", colombian_peso: "COP", riyal: "SAR", ringgit: "MYR", leu: "RON",
  argentine_peso: "ARS", uruguayan_peso: "UYU", peruvian_sol: "PEN", vietnamese_dong: "VND",
  pakistani_rupee: "PKR", nigerian_naira: "NGN", bitcoin: "BTC",
};

// The currency a number property's format names, "" for none.
export function currencyOf(format) {
  return Object.hasOwn(CURRENCIES, String(format ?? "")) ? CURRENCIES[format] : "";
}

// The amount in the reader's language, in its currency when one is known.
export function money(value, currency, locale) {
  const number = Number(value || 0);
  if (currency === "BTC") return `₿${number.toLocaleString(locale)}`;
  if (currency) {
    try {
      return new Intl.NumberFormat(locale, { style: "currency", currency }).format(number);
    } catch {
      // A code this browser doesn't know: the number alone.
    }
  }
  return number.toLocaleString(locale);
}
