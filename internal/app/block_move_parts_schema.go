package app

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 891 keeps the parts of a move too large for one request
// (block_move_parts.go) till the move that names them: the person who sent
// them, the move's request ID, the part's place in order, the page and block
// the move starts from, and the part's text. They are the server's own
// passing state, kept out of the instance export as the moves' jobs are.

func ensureBlockMovePartsSchema(app core.App) error {
	for _, statement := range []string{
		`CREATE TABLE {{leafen_block_move_parts}} (
			[[actor_id]] TEXT NOT NULL,
			[[request_id]] TEXT NOT NULL,
			[[part]] INTEGER NOT NULL CHECK ([[part]] >= 0),
			[[source_page_id]] TEXT NOT NULL,
			[[block_id]] TEXT NOT NULL,
			[[text]] TEXT NOT NULL,
			[[created_at]] INTEGER NOT NULL CHECK ([[created_at]] >= 0),
			PRIMARY KEY ([[actor_id]], [[request_id]], [[part]])
		)`,
		`CREATE INDEX [[idx_leafen_block_move_parts_created]]
			ON {{leafen_block_move_parts}} ([[created_at]])`,
	} {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	return validateBlockMovePartsSchema(app)
}

// validateBlockMovePartsSchema is its check: the table's columns and its index.
func validateBlockMovePartsSchema(app core.App) error {
	var columns, indexes int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_block_move_parts')
		WHERE [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM [[sqlite_master]]
		WHERE [[type]] = 'index' AND [[name]] = 'idx_leafen_block_move_parts_created'`).Row(&indexes); err != nil {
		return err
	}
	if columns != 7 || indexes != 1 {
		return fmt.Errorf("block move parts: %d columns, %d indexes", columns, indexes)
	}
	return nil
}
