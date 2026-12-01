package app

import (
	"regexp"
	"strconv"
)

// A CSV column of amounts in one currency comes in as a number in that
// currency, as Notion's ZIP import reads one (seen 2026-12-01 in three
// imports at different times, Notion's own Markdown & CSV export among
// them): every filled value is the currency's sign as an en-US screen writes
// it — "$", "£", "€", "¥", "₹", "₩", "₪", "₱", "₫", "A$", "CA$", "CN¥",
// "HK$", "MX$", "NT$", "NZ$", "R$", or the code where that screen writes one,
// "CHF", "SGD", "TRY", "RUB" — then a space or none, a minus or none, and
// digits with or without a point. A thousands comma ("£1,234.50"), a minus
// before the sign ("-£12.25"), a sign of another screen ("US$320.00",
// "AU$320.00", "JP¥320", "₺320.00"), a sign after the digits ("320,00 €"), a
// bare number or another currency among them keep the column text. Notion
// writes an empty cell of such a column as 0; it stays empty here, as an
// empty number cell does, so a missing fee doesn't read as a fee of nothing.

// workspaceImportCSVAmountSigns is each currency's sign, by the number format
// it shows in.
var workspaceImportCSVAmountSigns = map[string]string{
	"$": "dollar", "A$": "australian_dollar", "CA$": "canadian_dollar", "SGD": "singapore_dollar",
	"€": "euro", "£": "pound", "¥": "yen", "RUB": "ruble", "₹": "rupee", "₩": "won", "CN¥": "yuan",
	"R$": "real", "TRY": "lira", "IDR": "rupiah", "CHF": "franc", "HK$": "hong_kong_dollar",
	"NZ$": "new_zealand_dollar", "SEK": "krona", "NOK": "norwegian_krone", "MX$": "mexican_peso",
	"ZAR": "rand", "NT$": "new_taiwan_dollar", "DKK": "danish_krone", "PLN": "zloty", "THB": "baht",
	"HUF": "forint", "CZK": "koruna", "₪": "shekel", "CLP": "chilean_peso", "₱": "philippine_peso",
	"AED": "dirham", "COP": "colombian_peso", "SAR": "riyal", "MYR": "ringgit", "RON": "leu",
	"ARS": "argentine_peso", "UYU": "uruguayan_peso", "PEN": "peruvian_sol", "₫": "vietnamese_dong",
	"PKR": "pakistani_rupee", "NGN": "nigerian_naira",
}

var workspaceImportCSVAmountPattern = regexp.MustCompile(`^(\D+?)\s*(-?)\s*(\d+(?:\.\d+)?)$`)

// workspaceImportCSVAmount reads an amount so written: its number and the
// number format of its currency.
func workspaceImportCSVAmount(value string) (float64, string, bool) {
	match := workspaceImportCSVAmountPattern.FindStringSubmatch(value)
	if match == nil {
		return 0, "", false
	}
	format, ok := workspaceImportCSVAmountSigns[match[1]]
	if !ok {
		return 0, "", false
	}
	number, err := strconv.ParseFloat(match[2]+match[3], 64)
	return number, format, err == nil
}

// workspaceImportCSVAmountsFormat is the number format a column takes whose
// filled values are all amounts in one currency; "" for any other column.
func workspaceImportCSVAmountsFormat(values []string) string {
	format := ""
	for _, value := range values {
		_, currency, ok := workspaceImportCSVAmount(value)
		if !ok || format != "" && currency != format {
			return ""
		}
		format = currency
	}
	return format
}
