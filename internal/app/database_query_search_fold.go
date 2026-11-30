package app

import "strings"

// foldDatabaseViewSearchText is text as a database view's search and its
// filters' "contains" compare it, as the screen's (foldViewSearchText in
// web/src/lib/viewSearchText.ts): as search across the workspace folds it
// (foldSearchLetters — "cafe" finds "café", "line" "ＬＩＮＥ", "مورد"
// "مُورِّد", "strasse" "Straße"), either side, its letters left decomposed, so a
// Hangul syllable finds the syllables it begins ("해" finds "행").
func foldDatabaseViewSearchText(value string) string {
	for index := 0; index < len(value); index++ {
		if value[index] >= 0x80 {
			return foldSearchLetters(value)
		}
	}
	return strings.ToLower(value)
}
