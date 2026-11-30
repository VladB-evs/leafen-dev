package app

import (
	"slices"
	"strings"
)

// The public API's "v1" update_content finds old_str by other rules than "v2"
// (seen on Notion's API 2026-11-29, on pages of its own): the page's Markdown
// and old_str are both read without the backslash before a character
// Notion's Markdown escapes — \ * ~ ` $ [ ] < > { } | ^ — inside code too. So
// "a*b" finds a paragraph's "a\*b", "k\[v\]" finds a code block's "k[v]", and
// a paragraph's "r a\*b" and a code block's "r a*b" are two places for
// "r a*b". Any other backslash is text: "1\_000", "\- x", "semi\;" and
// "hash\#" found nothing on pages without them, and ":smile:" not
// "\:smile\:". new_str is written as the Markdown it is.
//
// Leafen's "v1" also escapes what would otherwise read as emphasis or start a
// block, where Notion's writes it bare: _ anywhere, # - + at a line's start
// and the . of a number there (notion_page_markdown_text.go). Those
// backslashes, outside code, may be left out of old_str too.

// notionMarkdownVersion1OverEscapes are the characters whose backslash "v1"
// reads over on both sides.
const notionMarkdownVersion1OverEscapes = "\\*~`$[]<>{}|^"

// notionMarkdownVersion1Byte is a byte of Markdown as "v1" compares it: where
// it stands in the text, and whether it is a backslash old_str may leave out.
type notionMarkdownVersion1Byte struct {
	value      byte
	start, end int
	optional   bool
}

// notionMarkdownVersion1Bytes reads text for comparing, optional telling the
// backslashes old_str may leave out.
func notionMarkdownVersion1Bytes(text string, optional map[int]bool) []notionMarkdownVersion1Byte {
	read := make([]notionMarkdownVersion1Byte, 0, len(text))
	for at := 0; at < len(text); at++ {
		if text[at] == '\\' && at+1 < len(text) && strings.IndexByte(notionMarkdownVersion1OverEscapes, text[at+1]) >= 0 {
			read = append(read, notionMarkdownVersion1Byte{value: text[at+1], start: at, end: at + 2})
			at++
			continue
		}
		read = append(read, notionMarkdownVersion1Byte{value: text[at], start: at, end: at + 1, optional: optional[at]})
	}
	return read
}

// notionMarkdownVersion1LeafenEscapes are where a page's Markdown holds a
// backslash Notion's "v1" wouldn't write, outside code.
func notionMarkdownVersion1LeafenEscapes(page string) map[int]bool {
	escapes := map[int]bool{}
	fence, offset := "", 0
	for _, line := range strings.SplitAfter(page, "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		start := offset
		offset += len(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if ticks := len(trimmed) - len(strings.TrimLeft(trimmed, "`")); ticks >= 3 {
			fence = trimmed[:ticks]
			continue
		}
		code := notionMarkdownInlineCodeRanges(line)
		lead := len(line) - len(trimmed)
		number := lead
		for number < len(line) && line[number] >= '0' && line[number] <= '9' {
			number++
		}
		for at := 0; at+1 < len(line); at++ {
			if line[at] != '\\' {
				continue
			}
			next := line[at+1]
			if strings.IndexByte(notionMarkdownVersion1OverEscapes, next) >= 0 {
				at++
				continue
			}
			if notionMarkdownInRanges(code, at) {
				continue
			}
			if next == '_' || at == lead && strings.IndexByte("#-+", next) >= 0 || at == number && number > lead && next == '.' {
				escapes[start+at] = true
			}
		}
	}
	return escapes
}

// notionMarkdownVersion1Matches are the stretches of a page's Markdown that a
// "v1" old_str names, none overlapping.
func notionMarkdownVersion1Matches(page, old string) []notionMarkdownStretch {
	// A stored file's address is the page's own (notion_page_markdown_file_matches.go).
	wanted := notionMarkdownVersion1Bytes(notionMarkdownFileAddressesRebased(page, old), nil)
	if len(wanted) == 0 {
		return nil
	}
	read := notionMarkdownVersion1Bytes(page, notionMarkdownVersion1LeafenEscapes(page))
	found := []notionMarkdownStretch{}
	for at := 0; at < len(read); {
		end, matched := notionMarkdownVersion1MatchAt(read, at, wanted)
		if !matched {
			at++
			continue
		}
		found = append(found, notionMarkdownStretch{start: read[at].start, end: read[end-1].end})
		at = end
	}
	return found
}

// notionMarkdownVersion1MatchAt tells whether wanted reads from the page's
// byte at, and where it then ends: an optional backslash wanted leaves out is
// read over.
func notionMarkdownVersion1MatchAt(read []notionMarkdownVersion1Byte, at int, wanted []notionMarkdownVersion1Byte) (int, bool) {
	// Most places don't start it: tell that before anything else.
	if first := read[at]; first.value != wanted[0].value && !first.optional {
		return 0, false
	}
	place := at
	for index := 0; index < len(wanted); index++ {
		if place < len(read) && read[place].optional {
			// Given as written, the backslash is one wanted holds before the
			// same character; otherwise it is read over.
			if wanted[index].value == '\\' && index+1 < len(wanted) && place+1 < len(read) &&
				wanted[index+1].value == read[place+1].value {
				place++
				continue
			}
			place++
		}
		if place >= len(read) || read[place].value != wanted[index].value {
			return 0, false
		}
		place++
	}
	return place, true
}

// notionMarkdownFinder finds the stretches of a page's Markdown an
// update_content old_str names.
type notionMarkdownFinder func(page, old string) []notionMarkdownStretch

// finder is how the request's Markdown version finds old_str: "v1" by its own
// rules (above), "v2" as written or as the page writes what it says
// (notion_page_markdown_written_reads.go).
func (input notionPageMarkdownUpdateRequest) finder() notionMarkdownFinder {
	if input.MarkdownVersion != notionMarkdownVersion2 {
		return notionMarkdownVersion1Matches
	}
	return func(page, old string) []notionMarkdownStretch {
		text := notionMarkdownFound(page, old, input.reread)
		found := []notionMarkdownStretch{}
		for at := 0; text != ""; {
			next := strings.Index(page[at:], text)
			if next < 0 {
				break
			}
			found = append(found, notionMarkdownStretch{start: at + next, end: at + next + len(text)})
			at += next + len(text)
		}
		return found
	}
}

// notionMarkdownReplacedStretches is page with each stretch, in order and
// none overlapping, replaced with text.
func notionMarkdownReplacedStretches(page string, stretches []notionMarkdownStretch, text string) string {
	for _, stretch := range slices.Backward(stretches) {
		page = page[:stretch.start] + text + page[stretch.end:]
	}
	return page
}
