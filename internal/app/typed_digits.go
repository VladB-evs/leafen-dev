package app

import (
	"strings"
	"unicode"
)

// A number, day or time a person brings is read from its text as a keyboard
// or a spreadsheet in their language writes it: full-width "１９，５００" from
// a Japanese, Chinese or Korean input method, or a script's own digits
// ("٧٥٠", "۷۵۰", "७५०", "๗๕๐"). The web reads a typed number so
// (web/src/lib/typedDigits.ts asciiDigitsText); the server reads a CSV's
// numbers and days by the same rule, so the window's preview and the import
// agree.

// asciiDigitsText is text with every decimal digit of any script as its
// ASCII digit, the full-width forms of ASCII as ASCII ("－１，２３４．５"
// "-1,234.5"), the ideographic space a space, and the Arabic decimal mark,
// thousands mark and percent sign as ".", "," and "%" ("١٨٬٧٥٠٫٥"
// "18,750.5"). Everything else stays as it is.
func asciiDigitsText(text string) string {
	plain := true
	for index := 0; index < len(text); index++ {
		if text[index] >= 0x80 {
			plain = false
			break
		}
	}
	if plain {
		return text
	}
	var folded strings.Builder
	folded.Grow(len(text))
	for _, character := range text {
		switch {
		case character < 0x80:
			folded.WriteRune(character)
		case character >= 0xff01 && character <= 0xff5e:
			folded.WriteRune(character - 0xfee0)
		case character == 0x3000:
			folded.WriteByte(' ')
		case character == 0x066b:
			folded.WriteByte('.')
		case character == 0x066c:
			folded.WriteByte(',')
		case character == 0x066a:
			folded.WriteByte('%')
		case unicode.Is(unicode.Nd, character):
			folded.WriteByte(byte('0' + asciiDigitValue(character)))
		default:
			folded.WriteRune(character)
		}
	}
	return folded.String()
}

// asciiDigitValue is a decimal digit's value: Unicode encodes each set of
// decimal digits as runs of ten from its zero, some back to back (the
// mathematical digits), so a digit is its distance from its run's start, by
// tens.
func asciiDigitValue(digit rune) int {
	start := digit
	for unicode.Is(unicode.Nd, start-1) {
		start--
	}
	return int(digit-start) % 10
}
