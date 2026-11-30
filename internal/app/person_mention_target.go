package app

import "strings"

// personMentionUserID is the person a stored person mention names: a Leafen
// ID as it is, and the public ID notion-get-users gives as the Leafen ID it
// wraps (notion_user_identity.go). An agent's mention of someone who wasn't
// yet one of the workspace's people was kept by their public ID, as
// "@Anonymous" (resolveMarkdownPersonMentions); once they are — a page shared
// with them — every reader of the mention reads them by it, by their name
// now, as a mention made then would read. Any other ID, a kept UUID no person
// has among them, stays as it is.
func personMentionUserID(userID string) string {
	trimmed := strings.TrimSpace(userID)
	if trimmed == "" || validNotionCompatibleInternalID(trimmed) {
		return userID
	}
	if normalized, isUUID := normalizeNotionUUIDRequest(trimmed); isUUID {
		if internal, err := resolveNotionCompatibleUserID(strings.ToLower(normalized)); err == nil {
			return internal
		}
	}
	return userID
}
