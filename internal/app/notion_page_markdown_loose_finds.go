package app

import "strings"

// Text a "v2" change looks for (notion_page_markdown_written_reads.go),
// as written and as read and written back, is found too with the escapes of
// most literal characters left out on either side, as Notion's finds it
// (seen 2026-11-30, the public API's "v2" update_content on a page of its
// own holding paragraphs and a table, each change read back as blocks):
// "3~5" finds "3\~5"; "~~d~~", as written, the literal "\~\~d\~\~" before
// a struck "<s>d</s>" further up the page, which it finds read and written
// back where the page holds no such literal; "e~f | g|h" the row
// "| e\~f | g\|h |", where the page tells its cells' pipes from a literal one
// by its escape; and "| 3~5 | ~~c~~ |", read and written back, the row
// "| 3\~5 | <s>c</s> |" — so a row or a cell's words copied from fetch with
// their "~" plain, as an agent writes a range of numbers, is found. "~",
// "*", "`", "$", "[", "]", "<", "{", "}", "|", "^", "\" and the ">" a line's
// start escapes are found either way. "_" isn't: as written, "| a_b | ~~d~~ |"
// and "_y_" found nothing in "| a\_b | \~\~d\~\~ |" and "\_y\_", where
// "| a\_b | ~~d~~ |" found the row and "a_b |", read and written back, its
// cell. Nor is "&amp;" where the page has "\&amp;", nor "1." for "1\.", nor
// the "#" and "-" a line's start escapes: "# h", "- d" are found as written
// inside "\# h", "\- d", past the escape's backslash, which stays before
// the words put there ("Z h" wrote "\\Z h", where "> q" put for "\> q" took
// the backslash).

// notionMarkdownLooseEscapes are the characters whose escape text looked
// for in a page may leave out, or write where the page doesn't.
const notionMarkdownLooseEscapes = "*~`$[]<{}|^\\>"

// notionMarkdownLooseText is Markdown with its escapes of
// notionMarkdownLooseEscapes left out, and for each of its bytes where it
// stands in the Markdown: from its first byte, the escape's backslash for
// an escaped one, to past its last.
type notionMarkdownLooseText struct {
	text     string
	from, to []int
}

func notionMarkdownLoosened(markdown string) notionMarkdownLooseText {
	var text strings.Builder
	from, to := make([]int, 0, len(markdown)), make([]int, 0, len(markdown))
	for index := 0; index < len(markdown); index++ {
		start := index
		if markdown[index] == '\\' && index+1 < len(markdown) && strings.IndexByte(notionMarkdownLooseEscapes, markdown[index+1]) >= 0 {
			index++
		}
		text.WriteByte(markdown[index])
		from, to = append(from, start), append(to, index+1)
	}
	return notionMarkdownLooseText{text: text.String(), from: from, to: to}
}

// notionMarkdownLooseFound is the first stretch of page that reads as text
// does with the escapes of both left out (notionMarkdownLooseEscapes), as
// the page writes it; "" where none does.
func notionMarkdownLooseFound(page, text string) string {
	wanted := notionMarkdownLoosened(text).text
	if wanted == "" {
		return ""
	}
	loose := notionMarkdownLoosened(page)
	at := strings.Index(loose.text, wanted)
	if at < 0 {
		return ""
	}
	return page[loose.from[at]:loose.to[at+len(wanted)-1]]
}

// notionMarkdownEscapeTaken is text found as written in page, with the
// backslash before its first place when that escapes its first character
// and the escape may be left out: a change takes the escape with the
// character, as Notion's does (seen 2026-11-30: "~5 and" put "to 6 and" for
// "3\~5 and" as "3to 6 and", where "_b" left "\_b"'s backslash as one).
func notionMarkdownEscapeTaken(page, written string) string {
	at := strings.Index(page, written)
	if at <= 0 || strings.IndexByte(notionMarkdownLooseEscapes, written[0]) < 0 {
		return written
	}
	backslashes := at - len(strings.TrimRight(page[:at], `\`))
	if backslashes%2 == 0 {
		return written
	}
	return `\` + written
}
