package app

import (
	"maps"
	"strings"
	"unicode/utf16"

	"github.com/reearth/ygo/crdt"
)

// A write that read a block's text as the page stands — page Markdown, and
// a block as the Notion-compatible API reads it: words suggested in left
// out, words suggested away in, formatting as it was — and gives its text
// again keeps the open suggestions in it where the words around them stay,
// as a person typing over the same words does: the words a suggestion
// suggests in stay where they stood, and the words it suggests away or
// formats stay marked so where the write leaves them. Marked words the
// write changes are its own, as typing over struck words makes them; a
// suggestion's words in the middle of a change go where the change ends.
// Before, an agent's update_content over words someone's open suggestion
// struck took that suggestion's new words away with no word, and any change
// of the block's text left its suggestions empty (2026-12-03).

// graphTextReplacing is how a change's text update takes its block's text.
type graphTextReplacing int

const (
	// Written into a block of no text only.
	graphTextIntoEmpty graphTextReplacing = iota
	// The text the update gives, whatever the block held.
	graphTextReplaced
	// The text as it stands, the block's open suggestions kept.
	graphTextReplacedAsItStands
)

// textReplacing is how the change's text updates take their blocks' text.
func (hooks contentGraphMutationHooks) textReplacing() graphTextReplacing {
	switch {
	case !hooks.ReplaceExistingText:
		return graphTextIntoEmpty
	case hooks.KeepSuggestedText:
		return graphTextReplacedAsItStands
	}
	return graphTextReplaced
}

// graphTextSuggestedIn is a run of words suggested in: where it stands among
// the words as they stand, and the run as stored.
type graphTextSuggestedIn struct {
	at         int
	insert     any
	attributes crdt.Attributes
}

// graphTextMarkedRun is a run of words that stand but are marked by a
// suggestion — suggested away, or formatted — with all it holds.
type graphTextMarkedRun struct {
	start, end int
	attributes crdt.Attributes
}

// graphTextOpenSuggestions is what a block's text holds of open
// suggestions, read before the update replaces it.
type graphTextOpenSuggestions struct {
	standing   []uint16
	suggested  []graphTextSuggestedIn
	marked     []graphTextMarkedRun
	suggesting bool
}

// graphTextKeptSuggestions are the open suggestions of the blocks a change
// replaces as they stand, by block; none for another change.
type graphTextKeptSuggestions map[string]graphTextOpenSuggestions

// graphTextOpenSuggestionsOf reads, before a change, the open suggestions of
// each block its updates replace as it stands.
func graphTextOpenSuggestionsOf(document *crdt.Doc, updates []graphTextUpdate, replacing graphTextReplacing) graphTextKeptSuggestions {
	if replacing != graphTextReplacedAsItStands {
		return nil
	}
	kept := graphTextKeptSuggestions{}
	for _, update := range updates {
		held := graphTextOpenSuggestions{}
		for _, delta := range document.GetText(ygoBlockTextRootPrefix + update.BlockID).ToDelta() {
			kind, _ := delta.Attributes["suggestion"].(string)
			if kind == textSuggestionInsert {
				held.suggested = append(held.suggested, graphTextSuggestedIn{
					at: len(held.standing), insert: delta.Insert, attributes: maps.Clone(delta.Attributes),
				})
				held.suggesting = true
				continue
			}
			units := graphTextDeltaUnits(delta.Insert)
			if _, stands := textAttributesAsTheyStand(delta.Attributes, false); stands && graphTextSuggestionMarked(delta.Attributes) {
				held.marked = append(held.marked, graphTextMarkedRun{
					start: len(held.standing), end: len(held.standing) + len(units), attributes: maps.Clone(delta.Attributes),
				})
				held.suggesting = true
			}
			held.standing = append(held.standing, units...)
		}
		if held.suggesting {
			kept[update.BlockID] = held
		}
	}
	return kept
}

// insert writes an update's text into its block, emptied, and puts back
// the open suggestions the block held where the update leaves the words
// around them.
func (kept graphTextKeptSuggestions) insert(
	transaction *crdt.Transaction, text *crdt.YText, update graphTextUpdate, people map[string]crdt.Attributes,
) {
	insertGraphTextSpans(transaction, text, update.Spans, people)
	held, holds := kept[update.BlockID]
	if !holds {
		return
	}
	written := graphTextSpansUnits(update.Spans)
	before, after := held.standing, written
	start := 0
	for start < len(before) && start < len(after) && before[start] == after[start] {
		start++
	}
	end := 0
	for end < len(before)-start && end < len(after)-start && before[len(before)-1-end] == after[len(after)-1-end] {
		end++
	}
	// A place among the words before is the same place after, past the
	// change by as much as it grew; one within it, its end.
	moved := func(at int) int {
		switch {
		case at <= start:
			return at
		case at >= len(before)-end:
			return at + len(after) - len(before)
		}
		return len(after) - end
	}
	// Marked words the change leaves stay marked; a run it reaches into is
	// its own, as words it typed over: the words it shares with the text
	// before (the "(" and "d)" of "(unsigned)" made "(void)") aren't kept.
	changedFrom, changedTo := start, len(before)-end
	for _, run := range held.marked {
		reached := run.start < changedTo && run.end > changedFrom ||
			changedFrom == changedTo && run.start < changedFrom && changedFrom < run.end
		if !reached {
			text.Format(transaction, moved(run.start), run.end-run.start, graphTextSuggestionAttributes(run.attributes))
		}
	}
	// Last first, so each place stands as it was read.
	for index := len(held.suggested) - 1; index >= 0; index-- {
		run := held.suggested[index]
		at := moved(run.at)
		if words, isText := run.insert.(string); isText {
			text.Insert(transaction, at, words, run.attributes)
		} else {
			text.InsertEmbed(transaction, at, run.insert, run.attributes)
		}
	}
}

// graphTextSuggestionMarked tells a run marked by a suggestion.
func graphTextSuggestionMarked(attributes crdt.Attributes) bool {
	for key := range attributes {
		if strings.HasPrefix(key, "suggestion") {
			return true
		}
	}
	return false
}

// graphTextSuggestionAttributes are what a marked run takes back over the
// words as they stand: its suggestion, and a suggested format's own
// formatting, what it takes away among it.
func graphTextSuggestionAttributes(attributes crdt.Attributes) crdt.Attributes {
	marks := crdt.Attributes{}
	for key, value := range attributes {
		if strings.HasPrefix(key, "suggestion") {
			marks[key] = value
		}
	}
	if kind, _ := attributes["suggestion"].(string); kind == textSuggestionFormat {
		before, _ := attributes["suggestionBefore"].(string)
		for mark := range textSuggestionBefore(before) {
			if textSuggestionMark(mark) {
				marks[mark] = attributes[mark]
			}
		}
	}
	return marks
}

// graphTextDeltaUnits are a delta's UTF-16 units; an embed is one unit no
// text holds.
func graphTextDeltaUnits(insert any) []uint16 {
	if words, isText := insert.(string); isText {
		return utf16.Encode([]rune(words))
	}
	return []uint16{graphTextEmbedUnit}
}

// graphTextSpansUnits are the UTF-16 units spans write (insertGraphTextSpans).
func graphTextSpansUnits(spans []graphTextSpan) []uint16 {
	units := []uint16{}
	for _, span := range spans {
		if graphTextEmptyPieceSpan(span) {
			units = append(units, graphTextEmbedUnit)
			continue
		}
		units = append(units, utf16.Encode([]rune(composedText(span.Text)))...)
	}
	return units
}

// graphTextEmbedUnit stands for an embed among a text's units.
const graphTextEmbedUnit = 0xFFFF
