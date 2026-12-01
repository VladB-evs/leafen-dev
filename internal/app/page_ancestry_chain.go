package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// pageAncestryIncludes reports whether ancestorID is pageID or above it,
// through database pages to the pages holding their databases. The chain
// above a page is read once a read scope (access_memo.go): a way back of a
// thousand database rows to one page asks it of that page for each row.
func pageAncestryIncludes(app core.App, pageID, ancestorID string) (bool, error) {
	chain, err := remembered(app, pageAncestryChainMemoKey{pageID}, func() (map[string]bool, error) {
		ids := []string{}
		err := app.DB().NewQuery(`
			WITH RECURSIVE [[chain]] ([[id]]) AS (
				SELECT {:pageId}
				UNION
				SELECT ` + pageAncestryParentSQL("[[page]]") + `
				FROM {{leafen_pages}} AS [[page]] JOIN [[chain]] ON [[page]].[[id]] = [[chain]].[[id]]
				WHERE [[chain]].[[id]] != ''
			)
			SELECT [[id]] FROM [[chain]] WHERE [[id]] IS NOT NULL
		`).Bind(dbx.Params{"pageId": pageID}).Column(&ids)
		chain := make(map[string]bool, len(ids))
		for _, id := range ids {
			chain[id] = true
		}
		return chain, err
	})
	return chain[ancestorID], err
}

type pageAncestryChainMemoKey struct{ pageID string }
