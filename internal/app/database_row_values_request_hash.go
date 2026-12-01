package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A write of a row's values that comes again under its ID is known by what
// it asks — the row, the values it writes, those they were written over, the
// options they add, the date command it takes back, the version it restores —
// never by the row as it stands when it comes: known by the change it became
// there, which holds the row's place (its position, the row it sits under),
// a write taken already and sent again after the row was moved met the
// receipt of another change, and was refused, though it was the same one
// (2026-11-30: a note written, the row dragged in the table before the
// answer came back, the write sent again as the page opened — told "Couldn't
// save the database row." and dropped, its value saved). Each route that
// writes a row's values under an ID its caller gives is known so
// (writeDatabaseRowPageValues, writeDatabaseRowValuesBatch,
// restoreDatabaseRowPageHistoryValues, revertDatabaseRowPageValues), and so
// answers one it took already before it reads the row again: as taken,
// wherever the row sits now, and not over the value it was written over,
// which it changed itself.

// A receipt an earlier build kept knows its write by the change it became
// (graphMutationInput's operations), the row's place in it as it was then:
// the write sent again to this build after it updated, the row where it was,
// is answered as taken too, as it was before the update, and not refused for
// an ID used for another change (databaseRowValuesKnownHash).

// databaseRowValuesRequest is a row's values write as its request asks it.
type databaseRowValuesRequest struct {
	RowID              string                                `json:"rowId"`
	Values             map[string]graphRowValue              `json:"values,omitempty"`
	Expected           map[string]graphRowValue              `json:"expected,omitempty"`
	Options            map[string][]databaseRowPageNewOption `json:"options,omitempty"`
	RestoreDateCommand string                                `json:"restoreDateCommand,omitempty"`
	Redo               bool                                  `json:"redo,omitzero"`
}

// databaseRowValuesWriteRequest is a write of a row's values route as it
// asks it, alone or in its turn of inTurn alike.
func databaseRowValuesWriteRequest(rowID string, input databaseRowPageValuesInput) databaseRowValuesRequest {
	return databaseRowValuesRequest{
		RowID: rowID, Values: input.Values, Expected: input.Expected, Options: input.Options,
		RestoreDateCommand: input.RestoreDateCommand, Redo: input.Redo,
	}
}

// databaseRowValuesRequestHash is the request hash a row's values write is
// known by: its kind and its request as it was sent.
func databaseRowValuesRequestHash(kind string, request any) (string, error) {
	canonical, err := json.Marshal(request)
	if err != nil {
		return "", refuse(errDatabaseRowPageValuesInvalid, "the values don't read as JSON")
	}
	digest := sha256.Sum256(append([]byte("row-values\x00"+kind+"\x00"), canonical...))
	return hex.EncodeToString(digest[:]), nil
}

// databaseRowValuesKnownHash is the request hash a row's values write is
// matched with its page's receipt by: its request's, or, where the receipt
// under its ID holds another, the change it becomes now when an earlier build
// knew it by that one (prepared, the change without its as-read check).
func databaseRowValuesKnownHash(
	txApp core.App, authorization pageAuthorization, changeID, requestHash string,
	prepared func() (contentGraphMutationPreparation, error),
) (string, error) {
	stored, found, err := storedGraphMutationRequestHash(txApp, authorization.Workspace.OwnerID, authorization.Page.Id, changeID)
	if err != nil || !found || stored == requestHash {
		return requestHash, err
	}
	change, err := prepared()
	if err != nil || change.Deferred {
		return requestHash, err
	}
	if earlier, err := contentGraphCompoundRequestHash(graphMutationInput{Operations: change.Operations}); err == nil && earlier == stored {
		return stored, nil
	}
	return requestHash, nil
}
