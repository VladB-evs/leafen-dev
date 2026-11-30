package app

import (
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A Notion-hosted file's URL as the Notion-compatible answers give it: a
// download capability whose path ends with the file's name, as Notion's own
// file URLs do (seen 2026-11-29: …/<space>/<file>/<name>, the name as the
// upload stored it, percent-encoded). Programs written for Notion read a
// file's name and extension from that last segment — a static blog builder
// saves a picture under it and labels a file link with it, a Markdown
// converter titles a file's link with it — so it is there for them. The token
// decides what is served; a name after it must be the file's, so an address
// with its name changed opens nothing, as a changed signed URL of Notion's.

// notionHostedFileLifetime is how long a hosted file's URL lasts in the
// public API's answers — a page's cover and icon, a file or media block, a
// files property, a comment's attachment and a page's Markdown links — as
// Notion's (seen 2026-11-29 on all but a comment's: expiry_time an hour after
// the read, X-Amz-Expires=3600, a new URL at every read), against the five
// minutes of Leafen's own download capability: a blog builder that lists its
// posts first and fetches their pictures at the end of a long build, or a
// converter that downloads a page's files after writing it out, gets them
// within that hour.
// Each download still checks that the reader may read the file then.
const notionHostedFileLifetime = time.Hour

// notionHostedFileExpiryTime is a hosted file's expiry_time as Notion writes
// it: UTC with all three millisecond digits, a trailing zero kept (seen
// 2026-11-29 on covers, icons, file and image blocks and files properties:
// "…T11:30:54.890Z"), so a strict date parser reads every one the same way.
func notionHostedFileExpiryTime(expiresAt int64) string {
	return time.UnixMilli(expiresAt).UTC().Format("2006-01-02T15:04:05.000Z")
}

// notionHostedFileExpiryNames says whether the expiry_time a client sent back
// with a hosted file names the moment its URL expires: the same instant in
// any RFC 3339 spelling, so a copy taken before the millisecond digits were
// all written still names its file.
func notionHostedFileExpiryNames(sent string, expiresAt int64) bool {
	at, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(sent))
	return err == nil && at.UnixMilli() == expiresAt
}

// fileTransferDownloadCapabilityNamedPath is the download capability's path
// with the file's name after its token.
const fileTransferDownloadCapabilityNamedPath = fileTransferDownloadCapabilityPath + "/{name}"

// notionHostedFileAddress is the URL of a file's download capability under
// origin, with the file's name after the token when it has one that reads as
// a path segment.
func notionHostedFileAddress(origin, token, name string) string {
	return origin + fileCapabilityNamedPath(token, name)
}

// fileCapabilityNamedPath is a download capability's path, the file's name —
// its original_name, which the download checks (fileCapabilityNameFits) —
// after its token when it has one that reads as a path segment: the path
// every address of a hosted file takes, a JSON answer's, a page Markdown's
// link and an agent's download URL alike.
func fileCapabilityNamedPath(token, name string) string {
	path := apiRoot + strings.Replace(fileTransferDownloadCapabilityPath, "{token}", url.PathEscape(token), 1)
	if name = strings.TrimSpace(name); name != "" && name != "." && name != ".." {
		path += "/" + url.PathEscape(name)
	}
	return path
}

// fileCapabilityInPath is the token a download capability's path holds and
// the file's name after it, "" when there is none; false for any other path.
func fileCapabilityInPath(path string) (string, string, bool) {
	rest, found := strings.CutPrefix(path, apiRoot+strings.TrimSuffix(fileTransferDownloadCapabilityPath, "{token}"))
	token, name, _ := strings.Cut(rest, "/")
	return token, name, found && token != ""
}

// fileCapabilityNameFits says whether a name an address gives after its
// token, unescaped, is its file's: none given fits too.
func fileCapabilityNameFits(name string, file *core.Record) bool {
	return name == "" || name == strings.TrimSpace(file.GetString("original_name"))
}
