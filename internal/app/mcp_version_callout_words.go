package app

// A callout's words, in Leafen, are most often its first line: a paragraph
// inside it, as the screen makes one (notion_block_callout_line.go), where
// Notion's callout holds them as its own text, which get-version-changes
// writes in its tag, the blocks inside it listed apart (seen 2026-11-14). So
// a version's callout is written with the line that stands as its words, as
// fetch writes it, and that line is the callout's: a change of its words is
// the callout's change, with who made it, and the line isn't listed on its
// own (2026-12-02: an agent read a callout as <callout icon="💡"></callout>,
// its words a paragraph apart).

// mcpVersionCalloutLines are a version's callouts whose words are their
// first line: each callout's line, and each line's callout.
type mcpVersionCalloutLines struct {
	line    map[string]pageHistoryBlockWire
	callout map[string]string
}

// mcpVersionCalloutLinesOf reads a version's callouts' lines by the rule the
// page's own reads keep (calloutWordsOnLine): a callout without text of its
// own whose first block, by its place, stands as its words.
func mcpVersionCalloutLinesOf(blocks []pageHistoryBlockWire) mcpVersionCalloutLines {
	first := map[string]pageHistoryBlockWire{}
	for _, block := range blocks {
		if block.ParentID == "" {
			continue
		}
		held, has := first[block.ParentID]
		if !has || block.Position < held.Position || block.Position == held.Position && block.ID < held.ID {
			first[block.ParentID] = block
		}
	}
	lines := mcpVersionCalloutLines{line: map[string]pageHistoryBlockWire{}, callout: map[string]string{}}
	for _, block := range blocks {
		if block.Type != graphBlockTypeCallout || block.PlainText != "" {
			continue
		}
		line, has := first[block.ID]
		if !has || !calloutWordsOnLine(block.Content, line.Type, line.Content) {
			continue
		}
		lines.line[block.ID], lines.callout[line.ID] = line, block.ID
	}
	return lines
}

// inside is what a block is written with: its line, for a callout whose
// words it is.
func (lines mcpVersionCalloutLines) inside(block pageHistoryBlockWire) []pageHistoryBlockWire {
	if line, has := lines.line[block.ID]; has {
		return []pageHistoryBlockWire{line}
	}
	return nil
}

// mcpVersionCalloutWordsChanged reports whether a callout's words differ between two
// versions' lines.
func mcpVersionCalloutWordsChanged(was, is mcpVersionCalloutLines, calloutID string) bool {
	before, had := was.line[calloutID]
	after, has := is.line[calloutID]
	if had != has {
		return true
	}
	return had && (before.Type != after.Type || before.PlainText != after.PlainText ||
		mcpVersionContentAsCompared(before.Content) != mcpVersionContentAsCompared(after.Content))
}

// mcpVersionCalloutEdits counts who changed a callout's line, in either
// version, as the callout's.
func mcpVersionCalloutEdits(edits map[string]*mcpVersionEdits, versions ...mcpVersionCalloutLines) {
	for _, lines := range versions {
		for lineID, calloutID := range lines.callout {
			if edits[lineID] == nil {
				continue
			}
			if edits[calloutID] == nil {
				edits[calloutID] = &mcpVersionEdits{}
			}
			edits[calloutID].merge(edits[lineID])
		}
	}
}
