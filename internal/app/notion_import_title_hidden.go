package app

import "errors"

// A Notion database whose title is hidden ("제목 숨기기" beside its title, or
// "데이터 소스 제목 숨기기" on a tab) shows its view tabs alone where its title
// stood, one tab too, on every tab at once: the setting is the database's,
// an inline database's as a linked one's. A linked database's block, shown,
// heads with "↗" and the name of the source its open tab shows; hidden, a
// person sees only its tab's name there (seen 2026-12-01 in Chrome, two tabs
// at different times: a linked view whose one tab was named "Linked tasks
// (not done)" showed that tab alone where Leafen, before, headed it with its
// source's name). Notion's API says it only in the data source version, as
// the database's show_data_source_title false, which the import reads where
// it reads the database in that version: a database of one source with its
// archived rows (databaseDataSourceIDs), one of several with its sources
// (databaseOfSources), and a linked one as the older version refused it
// (notionProviderLinkedRefusal). Every view the import makes of it hides its
// data source's title (showDataSourceTitle false), as Leafen keeps the
// setting on each view.

// notionTitleHidden reads show_data_source_title: hidden only when false.
func notionTitleHidden(shown *bool) bool {
	return shown != nil && !*shown
}

// notionProviderLinkedRefusal is a database the older version refused that
// the data source version read as one of one source, as a linked database
// reads: still refused, with whether Notion hides its title, and the database
// as that version read it, which says whether Notion shows it on a page of
// its own (notion_import_linked_full_page.go).
type notionProviderLinkedRefusal struct {
	refused     error
	titleHidden bool
	database    notionProviderObject
}

func (err *notionProviderLinkedRefusal) Error() string { return err.refused.Error() }

func (err *notionProviderLinkedRefusal) Unwrap() error { return err.refused }

// notionImportRefusedTitleHidden says whether a database Notion refused hides
// its title, as far as the read said.
func notionImportRefusedTitleHidden(err error) bool {
	var refused *notionProviderLinkedRefusal
	return errors.As(err, &refused) && refused.titleHidden
}

// withNotionImportTitleHidden starts a view's settings with its data source's
// title hidden when Notion hides its database's.
func withNotionImportTitleHidden(base map[string]any, plan notionImportViewPlan) map[string]any {
	if plan.TitleHidden {
		base["showDataSourceTitle"] = false
	}
	return base
}
