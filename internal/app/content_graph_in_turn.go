package app

import (
	"fmt"
	"strings"
)

// A page's changes can come in one request, one after another (inTurn), each
// under its own mutation ID: the content route takes each in its turn as it
// takes one change alone (createContentGraphMutation), so one it took
// already — sent by itself too, and landed first — is answered as taken and
// it goes on to the next, and each sent again later by its own ID is answered
// as taken. That is how a page's changes not yet answered go as the page goes
// (the editor's nativeLeavingTogether.ts): sent apart then, two reach the
// server in either order; sent as one change made of them all under a new
// ID, each was taken again when it went again in its turn after the next
// opening, and a block's deletion among them was refused, the block gone
// already (2026-11-30: a new line's link picker closed by Escape as the tab
// closed, on a server answering in 400 ms; kept back instead, the line stayed
// on the server until the page was opened again in that browser). The first
// change refused stops the rest, refused as it would be alone, its place
// named (inTurn[n]).

// graphMutationsInTurn are the changes a request holds, in their turn: the
// request itself, or each of inTurn as a change of its own with its text;
// and what keeps them from being taken, or "".
func graphMutationsInTurn(input graphMutationInput) ([]graphMutationInput, string) {
	if len(input.InTurn) == 0 {
		return []graphMutationInput{input}, ""
	}
	if reason := graphMutationsInTurnRefusal(input); reason != "" {
		return nil, reason
	}
	changes := make([]graphMutationInput, 0, len(input.InTurn))
	for _, change := range input.InTurn {
		changes = append(changes, graphMutationInput{
			MutationID: strings.TrimSpace(change.MutationID), Operations: change.Operations, Words: change.Words, Typing: change.Typing,
		})
	}
	return changes, ""
}

// graphMutationsInTurnRefusal is what keeps a request's changes in turn from
// being taken, or "": they go alone, each a change of the page's content with
// its own ID.
func graphMutationsInTurnRefusal(input graphMutationInput) string {
	switch {
	case len(input.InTurn) > maxGraphMutationsInTurn:
		return fmt.Sprintf("inTurn holds %d changes, over %d: send them as more than one request", len(input.InTurn), maxGraphMutationsInTurn)
	case len(input.Operations) > 0 || input.BasePageCursor != nil || input.BaseGraphRevision != nil || input.PageTitle != nil ||
		len(input.TextUpdates) > 0 || input.PageKind != nil || input.ReplacesPage != nil || input.Words != "" || input.Typing != "" ||
		len(input.RowTemplates) > 0 || input.AsHeld:
		return "inTurn goes alone: each of its changes holds its own operations, the request none"
	}
	seen := make(map[string]struct{}, len(input.InTurn))
	for index, change := range input.InTurn {
		id := strings.TrimSpace(change.MutationID)
		if id == "" || len(id) > maxGraphIdentifierLength {
			return fmt.Sprintf("inTurn[%d].mutationId is a new id of yours, 1–%d bytes, so the same change sent again isn't made twice",
				index, maxGraphIdentifierLength)
		}
		if _, twice := seen[id]; twice {
			return fmt.Sprintf("inTurn[%d].mutationId %q names an earlier change of inTurn: each goes once", index, id)
		}
		seen[id] = struct{}{}
	}
	return ""
}

// graphRefusalInTurn names the change of inTurn a refusal is about, its
// field as inTurn[n]. names it; a change alone, err as it is.
func graphRefusalInTurn(err error, inTurn bool, turn int) error {
	if !inTurn {
		return err
	}
	return graphRefusalAt(err, fmt.Sprintf("inTurn[%d].", turn))
}
