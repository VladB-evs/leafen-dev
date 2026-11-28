package app

import (
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// keepPocketBaseDefaults keeps two of PocketBase's defaults as they were up to
// its v0.40.6, where the server depends on them.
//
// Since v0.42.0 PocketBase answers 401 ("unknown authorization token") to an
// Authorization header it doesn't recognize, on every route, just before the
// route runs. Much of what reaches Leafen in that header is Leafen's own and
// is read by Leafen's routes, which answer a wrong one in their own words: the
// Notion-compatible API's tokens and its OAuth clients' Basic secrets, MCP
// connection tokens, app passwords (a WebDAV drive's Basic), the collaboration
// and change sockets' tokens, the move-in secrets. And a browser's expired or
// revoked sign-in goes on without a person, so a public page — or the first
// setup on an address that served another server before — still opens while
// the browser holds an old token. So the server takes that refusal off.
//
// Since v0.41.0 PocketBase's thumbnails refuse an image of more than 100<<20
// pixels where no limit is set; the server gives them its own
// (keepPocketBaseThumbLimit).
func keepPocketBaseDefaults(event *core.ServeEvent) {
	event.Router.Unbind(apis.DefaultRejectUnknownTokenMiddlewareId)
	keepPocketBaseThumbLimit()
}
