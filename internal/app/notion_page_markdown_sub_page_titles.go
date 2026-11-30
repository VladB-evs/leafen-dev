package app

import (
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The titles a body's tags give pages — a new sub-page the body makes, one
// it names with a new title, a full-page database's page — are written in
// the body's own change, from its AfterApply: written in a change of their
// own after it, a server stopping between the two left the sub-pages it made
// with no title (2026-11-29: a stop at 700 and 1300 ms left a call's page
// with <page url="…"></page>). A wiki's page takes its title as its
// database's value, an inline database of several sources its name, and a
// full-page database's first source its title, each through a graph change
// of the page holding it, so those follow the body's change: what they
// rename was there before, and a stop between keeps its old title.

// titleNotionMarkdownTagPages gives, inside the body's change, the pages
// tags named the titles their tags gave where a page takes one as its own
// title, and returns the renames left to write after the change: a wiki's
// pages, those it makes among them, and inline databases.
func titleNotionMarkdownTagPages(txApp core.App, principalID string, renames []notionMarkdownRename) ([]notionMarkdownRename, error) {
	titles, left := []notionMarkdownRename{}, []notionMarkdownRename{}
	for _, rename := range renames {
		if rename.DatabaseBlockID != "" {
			left = append(left, rename)
			continue
		}
		page, err := txApp.FindRecordById(pagesCollection, rename.PageID)
		if err != nil {
			return nil, err
		}
		if rename.SourceID == "" && page.GetString("data_source_id") != "" {
			left = append(left, rename)
			continue
		}
		titles = append(titles, rename)
		// A sub-page made in a wiki becomes the wiki's page once the change is
		// made, taking its title's words alone: its title's spans follow as
		// the wiki's page's value (renameNotionMarkdownWikiPage).
		if _, inWiki, err := loadWikiPlace(txApp, page.GetString("parent_id")); err != nil {
			return nil, err
		} else if inWiki && rename.SourceID == "" {
			left = append(left, rename)
		}
	}
	return left, renameNotionMarkdownSubPages(txApp, principalID, titles)
}

// renameNotionMarkdownAfterBody writes, once the body's change is made, the
// renames it left — every one when the body changed no block, so no change
// was made — and the full-page databases' first sources, then reads the page
// back with them.
func (p *pocketBaseYgoPersistence) renameNotionMarkdownAfterBody(
	ctx context.Context, app core.App, request pageMarkdownReplacement, renames, left []notionMarkdownRename, result pageMarkdownReplaced,
) (pageMarkdownReplaced, error) {
	sources := 0
	for _, rename := range renames {
		if rename.SourceID != "" {
			sources++
		}
	}
	if len(left) == 0 && sources == 0 {
		return result, nil
	}
	if err := p.renameNotionMarkdownTagPages(ctx, app, request.PrincipalID, left); err != nil {
		return result, err
	}
	for _, rename := range renames {
		if rename.SourceID == "" {
			continue
		}
		if err := p.renameNotionMarkdownDatabaseSource(ctx, request.PrincipalID, rename.PageID, rename.SourceID, rename.Title, rename.Spans); err != nil {
			return result, err
		}
	}
	err := app.RunInTransaction(func(txApp core.App) error {
		current, err := request.Authorize(txApp)
		if err != nil {
			return err
		}
		result.After, err = projectNotionPageMarkdown(
			txApp, current.Workspace.OwnerID, current.Page.Id, request.PublicPageID, request.Reader,
		)
		return err
	})
	return result, err
}
