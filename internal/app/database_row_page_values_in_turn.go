package app

import (
	"fmt"
	"strings"
)

// A row's writes of its values can come in one request, one after another
// (inTurn), each under its own mutation ID, as a page's content changes can
// (content_graph_in_turn.go): the route takes each in its turn as it takes
// one write alone (writeDatabaseRowPageValues), each over the value it was
// written over, so one it took already — sent by itself too — is answered as
// taken, and each sent again later by its own ID is too. That is how a row
// page's writes not yet answered go as the page goes (the editor's
// nativeLeavingTogether.ts): sent as one write made of them all under a new
// ID, each went again in its turn after the next opening, and was refused
// for the value it was written over, which a later one had changed
// (2026-11-30: a row page's title typed, a letter taken back and another
// typed as the tab closed, on a server answering in 400 ms). The first write
// refused stops the rest, refused as it would be alone, and the request is
// answered as its last write is.

// databaseRowPageValuesWrites are the writes a request of a row's values
// holds, in their turn: the request itself, or each of inTurn as a write of
// its own; and what keeps them from being taken, or "".
func databaseRowPageValuesWrites(input databaseRowPageValuesInput) ([]databaseRowPageValuesInput, string) {
	if len(input.InTurn) == 0 {
		return []databaseRowPageValuesInput{input}, ""
	}
	if reason := databaseRowPageValuesInTurnRefusal(input); reason != "" {
		return nil, reason
	}
	writes := make([]databaseRowPageValuesInput, 0, len(input.InTurn))
	for _, write := range input.InTurn {
		writes = append(writes, databaseRowPageValuesInput{
			MutationID: strings.TrimSpace(write.MutationID), Values: write.Values, Expected: write.Expected, Options: write.Options,
		})
	}
	return writes, ""
}

// databaseRowPageValuesInTurnRefusal is what keeps a row's writes in turn
// from being taken, or "": they go alone, each with its own ID.
func databaseRowPageValuesInTurnRefusal(input databaseRowPageValuesInput) string {
	switch {
	case len(input.InTurn) > databaseRowPageValuesInTurn:
		return fmt.Sprintf("inTurn holds %d writes, over %d: send them as more than one request", len(input.InTurn), databaseRowPageValuesInTurn)
	case len(input.Values) > 0 || len(input.Expected) > 0 || len(input.Options) > 0 || input.RestoreDateCommand != "" || input.Redo:
		return "inTurn goes alone: each of its writes holds its own values, the request none"
	}
	seen := make(map[string]struct{}, len(input.InTurn))
	for index, write := range input.InTurn {
		id := strings.TrimSpace(write.MutationID)
		if id == "" || len(id) > 128 {
			return fmt.Sprintf("inTurn[%d].mutationId is a new id of yours, 1–128 bytes, so the same change sent again isn't made twice", index)
		}
		if _, twice := seen[id]; twice {
			return fmt.Sprintf("inTurn[%d].mutationId %q names an earlier write of inTurn: each goes once", index, id)
		}
		seen[id] = struct{}{}
	}
	return ""
}
