package app

import (
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

// A browser's socket can send no Authorization header, so the screens carry
// their sign-in in a WebSocket subprotocol the server agrees to — "leafen",
// then "leafen.token.<token>" — never in the socket's address, which a
// browser's console line for a dropped connection, a proxy's and a server's
// access logs keep whole, and which a sign-in that lasts long outlives in
// them. The server answers "leafen" alone, never the token. An address's
// ?token= is still read for a screen loaded before (request_log_redaction.go
// keeps it out of this server's own log).

const (
	socketSubprotocol      = "leafen"
	socketTokenSubprotocol = socketSubprotocol + ".token."
)

// socketSubprotocols are the subprotocols a socket the screens open agrees to.
var socketSubprotocols = []string{socketSubprotocol}

// socketToken is the sign-in a socket's request carries: its Authorization
// header, its token subprotocol or, from a screen loaded before, its
// address's token.
func socketToken(request *http.Request) string {
	if token := bearerToken(request); token != "" {
		return token
	}
	for _, protocol := range websocket.Subprotocols(request) {
		if token, found := strings.CutPrefix(protocol, socketTokenSubprotocol); found && token != "" {
			return token
		}
	}
	return request.URL.Query().Get("token")
}
