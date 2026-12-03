package app

import (
	"cmp"
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The pages an app lists under a page (page_children_routes.go) are where
// the sidebar puts them: its sub-pages, and for a wiki's own page or a page
// of a wiki the wiki's pages that sit under it (pageWikiChildIDsSQL), whose
// parent is their data source. Listing by parent alone left every wiki page
// out of the tree, for its owner too — no folder for them in the Drive, and
// a wiki's page said it held nothing (2026-12-02). The two are read each in
// the sidebar's order, and put together in it.

// pageChildPlace is one way pages sit right under the page {:parentId}: a
// condition on [[page]], and the index a read of them by their place may
// take.
type pageChildPlace struct {
	index  string
	placed string
}

var (
	// pageChildSubPages are the pages whose parent the page is.
	pageChildSubPages = pageChildPlace{
		index: ` INDEXED BY [[` + pagePositionIndex + `]]`, placed: `[[page]].[[parent_id]] = {:parentId}`,
	}
	// pageChildWikiPages are the wiki's pages under it.
	pageChildWikiPages = pageChildPlace{placed: `[[page]].[[id]] IN (` + pageWikiChildIDsSQL("{:parentId}") + `)`}
)

// pageChildPlaces are the ways pages sit right under a page ("" for the
// workspace's top, where no wiki page sits): the wiki's pages only for a
// wiki's own page or a page of a wiki, so other pages are read as before.
func pageChildPlaces(app core.App, parentID string) ([]pageChildPlace, error) {
	places := []pageChildPlace{pageChildSubPages}
	if parentID == "" {
		return places, nil
	}
	holds := false
	err := app.DB().NewQuery(`
		SELECT EXISTS (SELECT 1 FROM {{leafen_data_sources}} [[wiki_source]] INDEXED BY [[idx_leafen_data_sources_page_id_lookup]]
				WHERE [[wiki_source]].[[page_id]] = {:parentId} AND [[wiki_source]].[[wiki]] = 1)
			OR EXISTS (SELECT 1 FROM {{leafen_database_rows}} [[wiki_parent]]
				JOIN {{leafen_data_sources}} [[wiki_source]] ON [[wiki_source]].[[id]] = [[wiki_parent]].[[data_source_id]]
				WHERE [[wiki_parent]].[[id]] = {:parentId} AND [[wiki_source]].[[wiki]] = 1)
	`).Bind(dbx.Params{"parentId": parentID}).Row(&holds)
	if err != nil || !holds {
		return places, err
	}
	return append(places, pageChildWikiPages), nil
}

// readPlacedPageChildren reads up to limit pages under a page in each of its
// places, and keeps the first limit of them all in the sidebar's order.
func readPlacedPageChildren(
	places []pageChildPlace, limit int, read func(place pageChildPlace) ([]pageChildWire, error),
) ([]pageChildWire, error) {
	rows := []pageChildWire{}
	for _, place := range places {
		placed, err := read(place)
		if err != nil {
			return nil, err
		}
		rows = append(rows, placed...)
	}
	if len(places) > 1 {
		slices.SortStableFunc(rows, func(left, right pageChildWire) int {
			return cmp.Or(cmp.Compare(left.Position, right.Position), cmp.Compare(left.ID, right.ID))
		})
	}
	return rows[:min(len(rows), limit)], nil
}
