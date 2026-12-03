package app

import (
	"bytes"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/reearth/ygo/crdt"
)

// A page's text document keeps each string it holds — the userId a mention
// names and what a move kept of that person beside it among them — as its
// UTF-8 bytes, in the stored state and the updates after it
// (importedPeopleMarkedBlobSQL). A document none of whose bytes hold an ID
// mentions no one by it, so a write that looks for someone's mention in a
// page asks those bytes first, and reads the text block by block only when
// they may hold it: decoding every block of a long page, for a person it
// doesn't mention, held the one write connection as long as the page is long.

// pageTextDocumentBytes are the bytes a page's text document is made of: as
// stored, or, with live while someone has the page open, its open room's.
func pageTextDocumentBytes(app core.App, pageID string, live bool) ([][]byte, error) {
	if live {
		if room := openPageTextRoom(app, pageID); room != nil {
			return [][]byte{crdt.EncodeStateAsUpdateV1(room, nil)}, nil
		}
	}
	_, parts, _, err := loadYgoStreamParts(app, ygoCollaborationStream, pageID)
	return parts, err
}

// partsHold says whether one of parts holds needle's bytes.
func partsHold(parts [][]byte, needle []byte) bool {
	for _, part := range parts {
		if bytes.Contains(part, needle) {
			return true
		}
	}
	return false
}

// asciiLower is a copy of value with its ASCII letters in lower case, the
// rest of its bytes as they are.
func asciiLower(value []byte) []byte {
	lowered := make([]byte, len(value))
	for index, character := range value {
		if 'A' <= character && character <= 'Z' {
			character += 'a' - 'A'
		}
		lowered[index] = character
	}
	return lowered
}
