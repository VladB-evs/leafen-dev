package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/reearth/ygo/crdt"
)

// Migration 878 names the person mentions an agent kept by someone's public
// ID as "@Anonymous" — written while they weren't yet one of the
// workspace's people (resolveMarkdownPersonMentions) — once they are: a page
// shared with them since, or kept from before they left. Such a mention is
// written as a mention of them made now is, by their own ID and "@" with
// their name, in a page's text and its blocks' table cells and captions, in
// database cells, in comments and in the previews of the notices that quote
// them. One whose ID doesn't name a person for certain — a kept UUID no
// account has, someone who isn't the workspace's, one without a name — or
// whose words aren't "@Anonymous" stays as it is. Each mention it names is
// kept in leafen_person_mention_repairs as it was and as it is now, where it
// stands (a page's text by the block and the place in its text, anything
// else by its span's place), so it can be put back as it was. A person
// named so is counted as told of a page mention they may open: the late
// naming sends no one a notice.

func ensureNativePersonMentionRepairsSchema(app core.App) error {
	// A record goes with its page, and so with its workspace (workspace_deletion_inventory.go).
	for _, statement := range []string{`CREATE TABLE {{leafen_person_mention_repairs}} (
		[[id]] INTEGER PRIMARY KEY AUTOINCREMENT,
		[[place]] TEXT NOT NULL CHECK ([[place]] IN ('page_text', 'block_content', 'cell', 'comment', 'notification')),
		[[workspace_id]] TEXT NOT NULL,
		[[page_id]] TEXT NOT NULL REFERENCES {{leafen_pages}} ([[id]]) ON DELETE CASCADE,
		[[block_id]] TEXT NOT NULL DEFAULT '',
		[[row_id]] TEXT NOT NULL DEFAULT '',
		[[property_id]] TEXT NOT NULL DEFAULT '',
		[[comment_id]] TEXT NOT NULL DEFAULT '',
		[[notification_id]] TEXT NOT NULL DEFAULT '',
		[[position]] INTEGER NOT NULL CHECK ([[position]] >= 0),
		[[old_user_id]] TEXT NOT NULL,
		[[old_text]] TEXT NOT NULL,
		[[new_user_id]] TEXT NOT NULL,
		[[new_text]] TEXT NOT NULL,
		[[repaired_at]] INTEGER NOT NULL
	)`, `CREATE INDEX [[idx_leafen_person_mention_repairs_page]] ON {{leafen_person_mention_repairs}} ([[page_id]])`,
		`CREATE INDEX [[idx_leafen_person_mention_repairs_workspace]] ON {{leafen_person_mention_repairs}} ([[workspace_id]])`} {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	return validateNativePersonMentionRepairsSchema(app)
}

func validateNativePersonMentionRepairsSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_person_mention_repairs')
		WHERE [[name]] IN ('place', 'workspace_id', 'page_id', 'block_id', 'row_id', 'property_id', 'comment_id',
			'notification_id', 'position', 'old_user_id', 'old_text', 'new_user_id', 'new_text', 'repaired_at')
			AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	var indexes int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM [[sqlite_master]]
		WHERE [[type]] = 'index' AND [[name]] IN ('idx_leafen_person_mention_repairs_page', 'idx_leafen_person_mention_repairs_workspace')`).Row(&indexes); err != nil {
		return err
	}
	if columns != 14 || indexes != 2 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}

// personMentionRepair is the migration's turn: who each kept ID names in a
// workspace, and when it runs.
type personMentionRepair struct {
	app    core.App
	now    int64
	people map[string]string
	named  int
}

// personMentionRepaired is a mention named: where it stood and what it was.
type personMentionRepaired struct {
	place, workspaceID, pageID, blockID, rowID, propertyID, commentID, notificationID string
	position                                                                          int
	oldUserID, oldText, newUserID, newText                                            string
}

// nameKeptPersonMentions is the migration's content step.
func nameKeptPersonMentions(app core.App) error {
	repair := &personMentionRepair{app: app, now: time.Now().UnixMilli(), people: map[string]string{}}
	for _, step := range []func() error{repair.comments, repair.notifications, repair.structure, repair.texts} {
		if err := step(); err != nil {
			return err
		}
	}
	if repair.named > 0 {
		app.Logger().Info("person mentions kept as @Anonymous named by the people they name", "mentions", repair.named)
	}
	return nil
}

// person is who a mention kept as "@Anonymous" by userID names in the
// workspace, by their Leafen ID and words, false where it names no one of its
// people for certain.
func (repair *personMentionRepair) person(workspaceID, userID, text string) (string, string, bool, error) {
	if text != notionUnknownPersonMentionText {
		return "", "", false, nil
	}
	internal := personMentionUserID(userID)
	if internal == userID {
		return "", "", false, nil
	}
	key := workspaceID + "\x00" + internal
	words, seen := repair.people[key]
	if !seen {
		found, err := notionPeopleInWorkspace(repair.app, workspaceID, []string{internal})
		if err != nil {
			return "", "", false, err
		}
		if name := strings.TrimSpace(found[internal].Name); name != "" {
			words = "@" + strings.TrimPrefix(name, "@")
		}
		repair.people[key] = words
	}
	return internal, words, words != "", nil
}

// spans names the person mentions a list of stored spans holds; it changes
// them in place and gives what it named, each by its span's place.
func (repair *personMentionRepair) spans(workspaceID string, spans []map[string]json.RawMessage, at personMentionRepaired) ([]personMentionRepaired, error) {
	named := []personMentionRepaired{}
	for index, span := range spans {
		var mention, userID, text string
		_ = json.Unmarshal(span["mention"], &mention)
		_ = json.Unmarshal(span["userId"], &userID)
		_ = json.Unmarshal(span["text"], &text)
		if mention != "person" {
			continue
		}
		internal, words, ok, err := repair.person(workspaceID, userID, text)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		span["userId"], _ = json.Marshal(internal)
		span["text"], _ = json.Marshal(words)
		one := at
		one.position, one.oldUserID, one.oldText, one.newUserID, one.newText = index, userID, text, internal, words
		named = append(named, one)
	}
	return named, nil
}

// record keeps what was named, as it was and as it is.
func (repair *personMentionRepair) record(named []personMentionRepaired) error {
	for _, one := range named {
		if _, err := repair.app.DB().NewQuery(`INSERT INTO {{leafen_person_mention_repairs}}
			([[place]], [[workspace_id]], [[page_id]], [[block_id]], [[row_id]], [[property_id]], [[comment_id]],
				[[notification_id]], [[position]], [[old_user_id]], [[old_text]], [[new_user_id]], [[new_text]], [[repaired_at]])
			VALUES ({:place}, {:workspaceId}, {:pageId}, {:blockId}, {:rowId}, {:propertyId}, {:commentId},
				{:notificationId}, {:position}, {:oldUserId}, {:oldText}, {:newUserId}, {:newText}, {:now})`).Bind(dbx.Params{
			"place": one.place, "workspaceId": one.workspaceID, "pageId": one.pageID, "blockId": one.blockID,
			"rowId": one.rowID, "propertyId": one.propertyID, "commentId": one.commentID, "notificationId": one.notificationID,
			"position": one.position, "oldUserId": one.oldUserID, "oldText": one.oldText, "newUserId": one.newUserID,
			"newText": one.newText, "now": repair.now,
		}).Execute(); err != nil {
			return err
		}
		repair.named++
	}
	return nil
}

// keptMentionsSQL says stored text, an SQL expression, may hold a person
// mention kept as "@Anonymous".
func keptMentionsSQL(stored string) string {
	return `(instr(` + stored + `, '` + notionUnknownPersonMentionText + `') > 0 AND ` + stored + ` LIKE '%"mention":"person"%')`
}

// comments names them in comments' bodies; a comment named reads as a new
// revision of itself, its writer and times as they were.
func (repair *personMentionRepair) comments() error {
	rows := []struct {
		ID          string `db:"id"`
		WorkspaceID string `db:"workspace_id"`
		PageID      string `db:"page_id"`
		Body        string `db:"body_json"`
	}{}
	if err := repair.app.DB().NewQuery(`SELECT [[id]], [[workspace_id]], [[page_id]], [[body_json]] FROM {{leafen_comments}}
		WHERE ` + keptMentionsSQL("[[body_json]]") + ` ORDER BY [[id]]`).All(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		body := map[string]json.RawMessage{}
		spans := []map[string]json.RawMessage{}
		if json.Unmarshal([]byte(row.Body), &body) != nil || json.Unmarshal(body["rich"], &spans) != nil {
			continue
		}
		named, err := repair.spans(row.WorkspaceID, spans, personMentionRepaired{
			place: "comment", workspaceID: row.WorkspaceID, pageID: row.PageID, commentID: row.ID,
		})
		if err != nil || len(named) == 0 {
			return err
		}
		if body["rich"], err = json.Marshal(spans); err != nil {
			return err
		}
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		if _, err := repair.app.DB().NewQuery(`UPDATE {{leafen_comments}} SET [[body_json]] = {:body}, [[revision]] = [[revision]] + 1
			WHERE [[id]] = {:id}`).Bind(dbx.Params{"body": string(encoded), "id": row.ID}).Execute(); err != nil {
			return err
		}
		if err := repair.record(named); err != nil {
			return err
		}
		if err := markSearchDirtyByPageID(repair.app, row.PageID); err != nil {
			return err
		}
	}
	return nil
}

// notifications names them in the previews of the notices that quote them:
// the preview's words follow where they are the preview's spans' words.
func (repair *personMentionRepair) notifications() error {
	rows := []struct {
		ID          string `db:"id"`
		WorkspaceID string `db:"workspace_id"`
		PageID      string `db:"page_id"`
		Preview     string `db:"preview"`
		Spans       string `db:"preview_spans"`
	}{}
	if err := repair.app.DB().NewQuery(`SELECT [[id]], [[workspace_id]], [[page_id]], [[preview]], [[preview_spans]] FROM {{leafen_notifications}}
		WHERE ` + keptMentionsSQL("[[preview_spans]]") + ` ORDER BY [[id]]`).All(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		spans := []map[string]json.RawMessage{}
		if json.Unmarshal([]byte(row.Spans), &spans) != nil {
			continue
		}
		before := personMentionSpansWords(spans)
		named, err := repair.spans(row.WorkspaceID, spans, personMentionRepaired{
			place: "notification", workspaceID: row.WorkspaceID, pageID: row.PageID, notificationID: row.ID,
		})
		if err != nil || len(named) == 0 {
			return err
		}
		preview := row.Preview
		if preview == before {
			preview = personMentionSpansWords(spans)
		}
		encoded, err := json.Marshal(spans)
		if err != nil {
			return err
		}
		if _, err := repair.app.DB().NewQuery(`UPDATE {{leafen_notifications}} SET [[preview_spans]] = {:spans}, [[preview]] = {:preview}
			WHERE [[id]] = {:id}`).Bind(dbx.Params{"spans": string(encoded), "preview": preview, "id": row.ID}).Execute(); err != nil {
			return err
		}
		if err := repair.record(named); err != nil {
			return err
		}
	}
	return nil
}

// personMentionSpansWords is stored spans' words, in turn.
func personMentionSpansWords(spans []map[string]json.RawMessage) string {
	var words strings.Builder
	for _, span := range spans {
		var text string
		_ = json.Unmarshal(span["text"], &text)
		words.WriteString(text)
	}
	return words.String()
}

// pageWorkspace is a page's owner and workspace.
func (repair *personMentionRepair) pageWorkspace(pageID string) (string, string, bool, error) {
	page := struct {
		Owner     string `db:"owner"`
		Workspace string `db:"workspace"`
	}{}
	err := repair.app.DB().NewQuery(`SELECT [[owner]], [[workspace]] FROM {{leafen_pages}} WHERE [[id]] = {:id}`).
		Bind(dbx.Params{"id": pageID}).One(&page)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	return page.Owner, page.Workspace, err == nil && page.Workspace != "", err
}

// texts names them in pages' text, which a page's open document holds:
// each such mention is written again in its place, by the person's ID and
// words, with the rest of its formatting, as Leafen's own change of the page.
func (repair *personMentionRepair) texts() error {
	rooms := []string{}
	if err := repair.app.DB().NewQuery(`SELECT [[room]] FROM (
			SELECT [[room]] FROM {{leafen_ygo_document_states}} WHERE instr([[state]], CAST({:words} AS BLOB)) > 0
			UNION SELECT [[room]] FROM {{leafen_ygo_updates}} WHERE instr([[update_blob]], CAST({:words} AS BLOB)) > 0
		) WHERE [[room]] IN (SELECT [[id]] FROM {{leafen_pages}}) ORDER BY [[room]]`).
		Bind(dbx.Params{"words": notionUnknownPersonMentionText}).Column(&rooms); err != nil {
		return err
	}
	for _, pageID := range rooms {
		if err := repair.pageText(pageID); err != nil {
			return err
		}
	}
	return nil
}

type personMentionTextEdit struct {
	blockID    string
	index, len int
	attributes crdt.Attributes
	named      personMentionRepaired
}

func (repair *personMentionRepair) pageText(pageID string) error {
	_, workspaceID, found, err := repair.pageWorkspace(pageID)
	if err != nil || !found {
		return err
	}
	documents := map[string]*notionYgoDocument{}
	document, err := loadNotionYgoDocument(repair.app, pageID, documents)
	if err != nil || !document.found {
		return err
	}
	blockIDs := []string{}
	if err := repair.app.DB().NewQuery(`SELECT [[id]] FROM {{leafen_blocks}} WHERE [[page_id]] = {:pageId} ORDER BY [[id]]`).
		Bind(dbx.Params{"pageId": pageID}).Column(&blockIDs); err != nil {
		return err
	}
	edits := []personMentionTextEdit{}
	for _, blockID := range blockIDs {
		index := 0
		for _, delta := range document.doc.GetText(ygoBlockTextRootPrefix + blockID).ToDelta() {
			if delta.Op != crdt.DeltaOpInsert {
				continue
			}
			length := graphTextDeltaLength(delta)
			text, isText := delta.Insert.(string)
			userID, _ := delta.Attributes["userId"].(string)
			if isText && delta.Attributes["mention"] == "person" {
				internal, words, ok, err := repair.person(workspaceID, userID, text)
				if err != nil {
					return err
				}
				if ok {
					attributes := crdt.Attributes{}
					for key, value := range delta.Attributes {
						attributes[key] = value
					}
					attributes["userId"] = internal
					edits = append(edits, personMentionTextEdit{blockID: blockID, index: index, len: length, attributes: attributes,
						named: personMentionRepaired{place: "page_text", workspaceID: workspaceID, pageID: pageID, blockID: blockID,
							position: index, oldUserID: userID, oldText: text, newUserID: internal, newText: words}})
				}
			}
			index += length
		}
	}
	if len(edits) == 0 {
		return nil
	}
	// Each block's from its end, so the places before stay where they were.
	document.doc.Transact(func(transaction *crdt.Transaction) {
		for _, edit := range slices.Backward(edits) {
			text := transaction.GetText(ygoBlockTextRootPrefix + edit.blockID)
			text.Delete(transaction, edit.index, edit.len)
			text.Insert(transaction, edit.index, composedText(edit.named.newText), edit.attributes)
		}
	})
	if err := saveNotionYgoDocuments(repair.app, leafenSystemAuthorID, documents); err != nil {
		return err
	}
	named := make([]personMentionRepaired, 0, len(edits))
	for _, edit := range edits {
		named = append(named, edit.named)
		if err := repair.toldOf(pageID, edit.blockID, edit.named.newUserID); err != nil {
			return err
		}
	}
	return repair.record(named)
}

// toldOf counts someone who may open the page as told of its block's
// mention of them, as one there since they could: naming it late sends no
// notice. One who can't open it yet is told once they can, as anyone is.
func (repair *personMentionRepair) toldOf(pageID, blockID, userID string) error {
	if _, err := authorizeCommentNotificationTarget(repair.app, userID, pageID); err != nil {
		if isPermissionDenied(err) {
			return nil
		}
		return err
	}
	_, err := repair.app.DB().NewQuery(`INSERT INTO {{leafen_page_person_mentions}} ([[page_id]], [[block_id]], [[user_id]], [[created_at]])
		VALUES ({:pageId}, {:blockId}, {:userId}, {:now}) ON CONFLICT DO NOTHING`).Bind(dbx.Params{
		"pageId": pageID, "blockId": blockID, "userId": userID, "now": repair.now,
	}).Execute()
	return err
}
