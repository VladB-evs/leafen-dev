package app

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/reearth/ygo/crdt"
)

// A mention of someone a move kept, matched to no one here yet — a Notion
// person a migration kept by name (notion-user:<their Notion ID>), or a
// person a workspace move from another Leafen server brought as a stand-in
// (leafen-user:<their ID>) — reads by the ID it keeps them by, as a person
// value holding them does (notion_people_value_held.go): the public API's
// rich text gives {"object": "user", "id": …} with the words the mention
// shows, and page Markdown and an agent's fetch its user:// address with
// their name, which notion-get-users answers for a Notion person. Beside
// the ID the mention keeps what the move knew of them (notionUser,
// leafenUser) for matching them later, which stays once they are matched
// and is no formatting. (2026-12-01: the API read a paragraph holding such
// a mention as unsupported, before matching and after, and an agent's fetch
// read it as an unknown block.)

const (
	notionKeptNotionPersonKey = "notionUser"
	notionKeptLeafenPersonKey = "leafenUser"
)

// notionKeptPersonMentionName is the name a mention of someone a move kept
// shows: its words without their "@".
func notionKeptPersonMentionName(words string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(words), "@"))
}

// personMention checks and names a person mention a write makes: a person
// of the workspace by "@" and their name; a bot of the workspace's
// connections, or the writing token's own, by its ID and its name; one the
// page holds already as it is held (notion_mention_held.go); anyone else as
// Notion keeps or refuses them.
func (preparation *notionMentionPreparation) personMention(span *graphTextSpan) error {
	if span.UserID == "" || span.PageID != "" || span.DatabaseID != "" || span.CustomEmojiID != "" ||
		span.Date != "" || span.DateEnd != "" || span.DateTimeZone != "" {
		return invalidNotionRichTextMention()
	}
	// One held by the public ID of someone who is the workspace's now — an
	// agent's mention kept as "@Anonymous" before they were — is written by
	// their own ID, as a mention of them made now is (personMentionUserID).
	if internal := personMentionUserID(span.UserID); internal != span.UserID {
		if _, here, err := loadNotionMentionUser(preparation.app, preparation.current.Workspace.WorkspaceID, internal); err != nil {
			return err
		} else if here {
			span.UserID = internal
		}
	}
	name, found := preparation.userNames[span.UserID]
	if !found {
		user, accessible, err := loadNotionMentionUser(
			preparation.app, preparation.current.Workspace.WorkspaceID, span.UserID,
		)
		if err != nil {
			return err
		}
		if !accessible {
			// A bot of the workspace's connections, or the writing
			// token's own, is kept by its ID and named as it is, as
			// in Notion (seen 2026-11-10); page Markdown keeps one as
			// a mention of no one, as Notion's Markdown does (seen
			// 2026-11-11: "@Anonymous").
			if bot, found := notionMentionBotFor(preparation.app, preparation.identity, preparation.current.Workspace.WorkspaceID, span.UserID); found && !preparation.markdown {
				preparation.userNames[span.UserID] = bot.Name
				span.UserID, span.Text = bot.ID, "@"+bot.Name
				return nil
			}
			// One the page holds already stays as it is held, whoever
			// writes it back and however.
			if userID, words, held, err := preparation.held.mention(span.UserID); err != nil || held {
				if held {
					span.UserID, span.Text = userID, words
				}
				return err
			}
			publicID, err := notionCompatibleUserID(span.UserID)
			if notionBotUserIDShape(span.UserID) {
				publicID, err = span.UserID, nil
			}
			// Markdown keeps a mention of someone who isn't here by
			// the ID written, as Notion's does (seen 2026-11-11);
			// one who has left, by their public ID, as one no person
			// here has (notionUnknownPersonMention), whom the editor
			// draws so.
			if _, isUUID := normalizeNotionUUIDRequest(span.UserID); preparation.markdown && (err == nil || isUUID) {
				if isUUID {
					preparation.userNames[span.UserID] = strings.TrimPrefix(notionUnknownPersonMentionText, "@")
				} else {
					span.UserID = publicID
				}
				span.Text = notionUnknownPersonMentionText
				return nil
			}
			if err != nil {
				return invalidNotionRichTextMention()
			}
			return &notionMentionRefusal{missingUser: publicID}
		}
		name = strings.TrimSpace(user.Name)
		preparation.userNames[span.UserID] = name
	}
	span.Text = notionPersonMentionWords(name, span.UserID)
	return nil
}

// notionBlockPersonMention reads a person mention as Notion's API reads one;
// false for one the official form can't hold.
func notionBlockPersonMention(
	app core.App,
	authorization notionBlockAuthorization,
	attributes crdt.Attributes,
	content string,
) (map[string]any, bool, error) {
	userID, userOK := attributes["userId"].(string)
	if !userOK || userID == "" || notionRichTextAttributeActive(attributes["pageId"]) ||
		notionRichTextAttributeActive(attributes["databaseId"]) ||
		notionRichTextAttributeActive(attributes["customEmojiId"]) ||
		notionRichTextAttributeActive(attributes["date"]) ||
		notionRichTextAttributeActive(attributes["dateEnd"]) ||
		notionRichTextAttributeActive(attributes["dateTimeZone"]) ||
		notionLinkMentionPreviewActive(attributes) {
		return nil, false, nil
	}
	// Someone a move kept reads by the ID it keeps them by, with the words
	// it shows, as the editor draws it.
	if validImportedPeopleSourceID(userID) {
		return map[string]any{"type": "user", "user": map[string]any{"object": "user", "id": userID}}, true, nil
	}
	// A connection's bot, or the reading token's own, reads as Notion's
	// mention of one (seen 2026-11-10); another token's bot reads by its
	// ID alone, as its people values do; one page Markdown kept
	// as no one's (notionUnknownPersonMention) reads as such.
	if bot, found := notionMentionBotFor(app, authorization.Identity, authorization.Page.Workspace.WorkspaceID, userID); found &&
		!notionUnknownPersonMention(userID, content) {
		var name any
		if bot.Name != "" {
			name = bot.Name
		}
		return map[string]any{
			"type": "user", "user": map[string]any{
				"object": "user", "id": bot.ID, "name": name, "avatar_url": nil, "type": "bot", "bot": map[string]any{},
			},
			notionMentionPlainTextKey: "@" + bot.Name,
		}, true, nil
	}
	// Someone who has left stays mentioned, by the ID alone.
	user, inWorkspace, err := loadNotionMentionUser(
		app, authorization.Page.Workspace.WorkspaceID, userID,
	)
	if err != nil { // dropped read: a projection only; unread, the mention reads as one the reader can't open
		return nil, false, nil
	}
	publicID, err := notionCompatibleUserID(userID)
	// One kept by an ID no person here has, which Markdown keeps
	// (notion_markdown_person_mentions.go), reads by that ID.
	if _, isUUID := normalizeNotionUUIDRequest(userID); err != nil && isUUID {
		publicID, err = strings.TrimSpace(userID), nil
	}
	if err != nil {
		return nil, false, nil
	}
	// The person reads as a person value does (notionPersonObject).
	emailed := notionIdentityEmailed(app, authorization.Identity)
	person, err := notionPersonObject(authorization.Identity, emailed, user, inWorkspace, publicID)
	if err != nil {
		return nil, false, nil
	}
	mention := map[string]any{"type": "user", "user": person}
	// It reads with the person's name now (person_mention_names.go).
	if name := strings.TrimSpace(user.Name); name != "" {
		mention[notionMentionPlainTextKey] = "@" + name
	}
	return mention, true, nil
}
