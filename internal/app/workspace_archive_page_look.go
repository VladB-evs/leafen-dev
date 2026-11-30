package app

import (
	"database/sql"
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database page's look goes into an archive and back as a page's does: a
// database item's page and a template's, whose look is its page's
// (database_template_copy_look.go) — its cover and where it shows, its font,
// small text and full width, its outline and its inline comments, the
// columns a copy of one takes (rowPageRecordStyleColumns). Before, an
// archive carried a template without it, and a template came back from a
// workspace's archive without its cover or style.

// workspaceExportPageLookSQL is the look of the page record alias names, as
// an archive item carries it: fields of a json_object.
func workspaceExportPageLookSQL(alias string) string {
	return `'cover', ` + alias + `.[[cover]], 'coverPosition', ` + alias + `.[[cover_position]],
			'font', ` + alias + `.[[font]],
			'smallText', json(CASE WHEN ` + alias + `.[[small_text]] THEN 'true' ELSE 'false' END),
			'fullWidth', json(CASE WHEN ` + alias + `.[[full_width]] THEN 'true' ELSE 'false' END),
			'tableOfContentsDisplay', ` + alias + `.[[table_of_contents_display]],
			'inlineCommentsDisplay', ` + alias + `.[[inline_comments_display]]`
}

// workspaceExportTemplateItemSQL is a database template as an archive
// carries it, [[items]] its row: its own fields and its page's look.
var workspaceExportTemplateItemSQL = `json_patch(json_object('id', [[items]].[[id]], 'pageId', [[items]].[[page_id]],
		'dataSourceId', [[items]].[[data_source_id]], 'name', [[items]].[[name]], 'icon', [[items]].[[icon]],
		'title', [[items]].[[title]], 'properties', json([[items]].[[properties_json]]),
		'propertySpans', json([[items]].[[property_spans_json]]), 'blocks', json_array(),
		'isDefault', json(CASE WHEN [[items]].[[is_default]] THEN 'true' ELSE 'false' END),
		'position', [[items]].[[position]], 'createdAt', [[items]].[[created_at]], 'updatedAt', [[items]].[[updated_at]]),
	COALESCE((SELECT json_object(` + workspaceExportPageLookSQL("[[look]]") + `) FROM {{leafen_pages}} AS [[look]]
		WHERE [[look]].[[id]] = [[items]].[[id]] AND [[look]].[[database_template]]), '{}'))`

// archivePageLookValue is a database page's look as an archive holds it;
// one made before templates kept theirs holds none for a template.
type archivePageLookValue struct {
	Cover                  string  `json:"cover"`
	CoverPosition          int     `json:"coverPosition"`
	Font                   *string `json:"font,omitempty"`
	SmallText              *bool   `json:"smallText,omitempty"`
	FullWidth              *bool   `json:"fullWidth,omitempty"`
	TableOfContentsDisplay *string `json:"tableOfContentsDisplay,omitempty"`
	InlineCommentsDisplay  *string `json:"inlineCommentsDisplay,omitempty"`
}

// workspaceImportStagedPageLook is a database page's look as an import
// gives it.
type workspaceImportStagedPageLook struct {
	Cover         string `json:"cover,omitempty"`
	CoverPosition int    `json:"coverPosition,omitempty"`
	// Font, SmallText and FullWidth are the database page's style, as a page's.
	Font                   string `json:"font,omitempty"`
	SmallText              bool   `json:"smallText,omitempty"`
	FullWidth              bool   `json:"fullWidth,omitempty"`
	TableOfContentsDisplay string `json:"tableOfContentsDisplay,omitempty"`
	InlineCommentsDisplay  string `json:"inlineCommentsDisplay,omitempty"`
}

// workspaceImportArchivePageLook reads an archived database page's look, its
// cover naming the imported file as a page's does; a look no page holds is
// the archive's fault.
func workspaceImportArchivePageLook(db *sql.DB, look archivePageLookValue) (workspaceImportStagedPageLook, error) {
	// A database page whose font no one chose has none in its archive, and
	// shows the default one.
	if look.Font != nil && *look.Font == "" {
		look.Font = nil
	}
	if utf8.RuneCountInString(look.Cover) > maxPageCoverRunes || look.CoverPosition < 0 || look.CoverPosition > 100 ||
		look.Font != nil && !validPageFont(*look.Font) ||
		look.TableOfContentsDisplay != nil && *look.TableOfContentsDisplay != "" && !validPageTableOfContentsDisplay(*look.TableOfContentsDisplay) ||
		look.InlineCommentsDisplay != nil && *look.InlineCommentsDisplay != "" && !validPageInlineCommentsDisplay(*look.InlineCommentsDisplay) {
		return workspaceImportStagedPageLook{}, workspaceImportInputError()
	}
	cover := look.Cover
	if strings.HasPrefix(cover, workspaceImportArchiveFileMarkerPrefix) {
		var err error
		if cover, err = workspaceImportArchiveMarkedFileReference(db, cover); err != nil {
			return workspaceImportStagedPageLook{}, err
		}
	}
	return workspaceImportStagedPageLook{
		Cover: cover, CoverPosition: look.CoverPosition, Font: normalizedPageFont(look.Font),
		SmallText: look.SmallText != nil && *look.SmallText, FullWidth: look.FullWidth != nil && *look.FullWidth,
		TableOfContentsDisplay: normalizedPageTableOfContentsDisplay(look.TableOfContentsDisplay),
		InlineCommentsDisplay:  normalizedPageInlineCommentsDisplay(look.InlineCommentsDisplay),
	}, nil
}

// applyWorkspaceImportPageLook gives an imported database page its look: its
// cover with the file it names held for it, its style once chosen, and its
// outline and inline comments.
func applyWorkspaceImportPageLook(app core.App, pageID, workspaceID, ownerID string, look workspaceImportStagedPageLook) error {
	if look.Cover != "" {
		position := look.CoverPosition
		if _, err := setRowPageRecordCover(app, pageID, workspaceID, ownerID, look.Cover, &position); err != nil {
			return err
		}
		if err := replaceProductFilePageReferences(app, workspaceID, pageID, "", "none", look.Cover); err != nil {
			return err
		}
	}
	if look.Font != "" && look.Font != pageFontDefault || look.SmallText || look.FullWidth {
		font := databaseRowPageFont(look.Font)
		if _, err := setRowPageRecordStyle(app, pageID, workspaceID, ownerID, &font, &look.SmallText, &look.FullWidth); err != nil {
			return err
		}
	}
	_, err := setRowPageRecordCustomization(app, pageID, workspaceID, ownerID, &look.TableOfContentsDisplay, &look.InlineCommentsDisplay)
	return err
}
