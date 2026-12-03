package app

import (
	"net/http"
	"strings"
)

// What a request does — read or write — is one rule for the server and the
// web: a GET, a HEAD or an OPTIONS reads by its method, and the routes
// contracts/reads-sent-as-posts.json names read though they go as a POST
// (readRoutesSentAsPosts), for what an address can't carry or for their
// size. The web reads the same list (web/src/lib/readRequests.ts), so a
// read the data-epoch guard lets through is never refused on the device as
// a write, nor a write let through there that the guard refuses. A read-only
// key may call them too (userKeyWritesThatRead).

var readRouteSentAsPost = func() map[string]bool {
	routes := make(map[string]bool, len(readRoutesSentAsPosts))
	for _, path := range readRoutesSentAsPosts {
		routes[path] = true
	}
	return routes
}()

// routeReads is whether a call to a native route, by its method and its
// path below apiRoot as the router names it, reads.
func routeReads(method, path string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return method == http.MethodPost && readRouteSentAsPost[path]
}

// requestReads is whether a request reads, by the route the router matched
// it to (a request no route matched is a write, as its method says).
func requestReads(request *http.Request) bool {
	pattern := request.Pattern
	if _, path, hasMethod := strings.Cut(pattern, " "); hasMethod {
		pattern = path
	}
	return routeReads(request.Method, strings.TrimPrefix(pattern, apiRoot))
}
