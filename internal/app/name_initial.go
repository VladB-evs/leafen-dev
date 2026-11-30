package app

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// nameInitial is a name's first letter as a picture draws it, the server's
// pair of the web app's rule (web/src/lib/nameInitial.ts): the first letter a
// reader sees — an emoji whole with its joined parts and skin tone, a letter
// with its marks, a conjunct joined by its virama ("क्षि"), a flag's two
// regional letters — in upper case unless that makes one letter two ("ß"
// stays), "?" for a name with none.
func nameInitial(name string) string {
	text := strings.TrimSpace(name)
	if text == "" {
		return "?"
	}
	first, size := utf8.DecodeRuneInString(text)
	end, previous := size, first
	for end < len(text) {
		next, width := utf8.DecodeRuneInString(text[end:])
		joins := unicode.In(next, unicode.Mn, unicode.Mc, unicode.Me) ||
			(next >= 0xFE00 && next <= 0xFE0F) || (next >= 0xE0100 && next <= 0xE01EF) || // variation selectors
			(next >= 0x1F3FB && next <= 0x1F3FF) || // skin tones
			(next >= 0xE0020 && next <= 0xE007F) || // tag letters (subdivision flags)
			next == 0x200D || previous == 0x200D || // a zero-width joiner and what it joins
			nameInitialVirama(previous) && unicode.IsLetter(next) ||
			nameInitialRegional(first) && nameInitialRegional(next) && end == size
		if !joins {
			break
		}
		end += width
		previous = next
	}
	letter := text[:end]
	upper := strings.ToUpper(letter)
	if utf8.RuneCountInString(upper) > utf8.RuneCountInString(letter) {
		return letter
	}
	return upper
}

// nameInitialVirama is a sign that joins the consonant after it into one
// letter in the Indic scripts (Devanagari ् and its kin).
func nameInitialVirama(r rune) bool {
	switch r {
	case 0x094D, 0x09CD, 0x0A4D, 0x0ACD, 0x0B4D, 0x0BCD, 0x0C4D, 0x0CCD, 0x0D4D, 0x0DCA:
		return true
	}
	return false
}

func nameInitialRegional(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }
