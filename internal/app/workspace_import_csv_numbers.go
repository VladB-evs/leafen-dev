package app

import (
	"regexp"
	"strings"
)

// A CSV cell's number reads as its importer writes numbers, as a number
// typed into a cell does (web numberFormat.ts readTypedNumber): where they
// write a decimal comma — their language's, or the account's "1.000.000,00"
// — the CSV window says so (decimalComma, csvDecimalComma) and the point
// and the comma swap roles first, so "169,64" is 169.64 and "2.150.000,00"
// 2150000; read as written in English they came in as 16964 and nothing,
// saying nothing. Then a comma is the decimal mark before its last one or two
// digits, the whole number before it digits alone or grouped in threes by
// points or by commas ("1,234,56" 1234.56), or before more digits after a
// whole number grouped by points ("1.234,567" 1234.567); before one or two
// digits after a whole number grouped otherwise it is no number
// ("12,3456,78"); any other comma is a thousands mark left out ("1,234"
// 1234). web/src/lib/csvImportModel.ts reads the same.

var (
	workspaceImportCSVGroupedPattern = regexp.MustCompile(`^\d{1,3}(?:\.\d{3})+$|^\d{1,3}(?:,\d{3})+$`)
	workspaceImportCSVFewDigits      = regexp.MustCompile(`^\d{1,2}$`)
	workspaceImportCSVAllDigits      = regexp.MustCompile(`^\d*$`)
)

// workspaceImportCSVNumberText is a number's text with a point for its
// decimal mark and no thousands marks, read so; false for none.
func workspaceImportCSVNumberText(text string, decimalComma bool) (string, bool) {
	if decimalComma {
		text = strings.Map(func(mark rune) rune {
			switch mark {
			case '.':
				return ','
			case ',':
				return '.'
			}
			return mark
		}, text)
	}
	sign := ""
	if strings.HasPrefix(text, "-") || strings.HasPrefix(text, "+") {
		sign, text = text[:1], text[1:]
	}
	if comma := strings.LastIndex(text, ","); comma >= 0 {
		whole, fraction := text[:comma], text[comma+1:]
		grouped := workspaceImportCSVGrouped(whole)
		decimal := sign + strings.NewReplacer(".", "", ",", "").Replace(whole) + "." + fraction
		if workspaceImportCSVFewDigits.MatchString(fraction) {
			return decimal, grouped
		}
		if fraction != "" && workspaceImportCSVAllDigits.MatchString(fraction) && strings.Contains(whole, ".") && grouped {
			return decimal, true
		}
	}
	return sign + strings.ReplaceAll(text, ",", ""), true
}

// workspaceImportCSVGrouped is whether a whole number is digits alone, or
// one to three digits then groups of three, all parted by points or all by
// commas.
func workspaceImportCSVGrouped(whole string) bool {
	if !strings.ContainsAny(whole, ".,") {
		return workspaceImportCSVAllDigits.MatchString(whole)
	}
	return workspaceImportCSVGroupedPattern.MatchString(whole)
}
