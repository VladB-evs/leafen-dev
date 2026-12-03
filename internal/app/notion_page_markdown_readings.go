package app

import "slices"

// A page's Markdown write reads its new Markdown, and the body's as written
// over it, into blocks twice: whether the write changes any block at all
// (sameMarkdownBlocks), then its plan (notionMarkdownReplacementPlan). On a
// page of thousands of blocks each reading of the whole body was most of the
// write's time — an agent's line added to a 5,000-block page read the page's
// Markdown four times — so the readings the check makes stay on the body as
// read for the write (readBefore) and its plan takes them, each once: the
// plan may change the blocks it reads, so a later reading of the same
// Markdown (checkBlocks before a write that makes things first) reads anew.

// notionMarkdownReadings are a write's readings of Markdown written over the
// body, by the Markdown read, until its plan takes them.
type notionMarkdownReadings struct {
	texts map[string]notionMarkdownReading
}

type notionMarkdownReading struct {
	items []workspaceImportStagedItem
	err   error
}

// newNotionMarkdownReadings keeps a write's readings.
func newNotionMarkdownReadings() *notionMarkdownReadings {
	return &notionMarkdownReadings{texts: map[string]notionMarkdownReading{}}
}

// readOver reads Markdown written over the body as parseNotionMarkdown does,
// with the body's line ends and site pages; with keep the reading stays for
// the write's plan, read only until then, and without it a reading kept is
// taken. A body of none reads it as a new page's.
func (current *notionPageMarkdownProjection) readOver(markdown string, keep bool) ([]workspaceImportStagedItem, error) {
	if current == nil {
		return parseNotionMarkdown(markdown, false, nil)
	}
	if current.readings != nil {
		if reading, ok := current.readings.texts[markdown]; ok {
			if !keep {
				delete(current.readings.texts, markdown)
			}
			return reading.items, reading.err
		}
	}
	items, err := parseNotionMarkdown(markdown, current.KeepLineEnds, current.SitePages)
	if keep && current.readings != nil {
		current.readings.texts[markdown] = notionMarkdownReading{items: items, err: err}
	}
	return items, err
}

// sameMarkdownBlocks tells whether Markdown makes the same blocks as the
// body's, read as the body reads Markdown written over it: the same types,
// text, marks and content under the same parents.
func sameMarkdownBlocks(markdown string, before notionPageMarkdownProjection) bool {
	leftItems, leftErr := before.readOver(markdown, true)
	rightItems, rightErr := before.readOver(before.Markdown, true)
	if leftErr != nil || rightErr != nil || len(leftItems) != len(rightItems) {
		return false
	}
	return slices.Equal(notionMarkdownItemShapes(leftItems), notionMarkdownItemShapes(rightItems))
}
