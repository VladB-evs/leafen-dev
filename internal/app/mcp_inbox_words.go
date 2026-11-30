package app

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What leafen_inbox says of each notice, whatever its kind, by one rule: its
// headline in words (says) — the sentence its email says, and Leafen's own
// notices the words their inbox row says (system_notice_words.go) — and its
// line (preview) as the person's inbox row shows it under that, empty when
// the row shows none. A share's notice said neither, and a comment's no
// headline, while Leafen's own said both (2026-11-29: a script reading the
// list by preview stopped at the first share).

// mcpInboxNoticesSaid gives each notice its headline and its line in words;
// a suggested edit's, what it suggests and how it was settled
// (suggestion_thread_words.go).
func mcpInboxNoticesSaid(app core.App, notices []mcpInboxNotice, language string) {
	items := make([]storedNotificationEmailItem, len(notices))
	for index, notice := range notices {
		items[index] = storedNotificationEmailItem{
			Kind: notice.Kind, ActivityKey: notice.ActivityKey, PageID: notice.PageID, ActorID: notice.ActorID,
			BlockID: notice.BlockID, CommentID: notice.CommentID, Title: notice.Title,
		}
	}
	notificationItemsSuggested(app, items)
	for index, notice := range notices {
		actor := notificationEmailActor(language, map[string]string{notice.ActorID: notice.Actor}, notice.ActorID)
		if notice.Kind == "system" {
			plain := strings.TrimSpace(notice.Title)
			notices[index].Says = systemNoticeHeadline(language, notice.ActivityKey, systemNoticeSubject{
				Actor: actor, Quoted: quotedEmailTitle(language, plain), Plain: plain, Name: notice.Title,
			})
			notices[index].Preview = mcpInboxSystemLine(language, notice)
			continue
		}
		notices[index].Says = notificationEmailHeadline(language, items[index], actor)
		notices[index].Preview = mcpInboxLine(language, notice)
		if suggestion := items[index].Suggestion; suggestion != nil {
			notices[index].Preview = suggestionThreadLine(language, *suggestion)
		}
	}
}

// mcpInboxLine is a notice's line as its inbox row shows it: an access
// request's says only whether it asks to edit, its role being all it holds.
func mcpInboxLine(language string, notice mcpInboxNotice) string {
	if notice.Kind != "access_request" {
		return notice.Preview
	}
	switch {
	case notice.Preview != "edit":
		return ""
	case language == accountLanguageKo:
		return "편집 권한을 요청했습니다."
	}
	return "Requested edit access"
}

// mcpInboxSystemLine is the line under one of Leafen's own notices as its
// inbox row shows it: a wiki's lapsed verification has none, its headline
// saying it all. (A change to someone's access to a page is a line of their
// workspace's updates, never of an inbox: notificationInInboxSQL.)
func mcpInboxSystemLine(language string, notice mcpInboxNotice) string {
	if strings.HasPrefix(notice.ActivityKey, "wiki-verification-expired:") {
		return ""
	}
	return systemNoticeLine(language, notice.ActivityKey, notice.Preview)
}
