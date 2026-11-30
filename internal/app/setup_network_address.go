package app

import (
	"net/url"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// setupNetworkAddress is the address on the server's own network that its
// administrators' browsers opened it at last — an office NAS's LAN address,
// such as http://nas.local:8090 — the one the screens' connection texts name, as
// they make them at the browser's own address. `leafen setup status` names
// it beside this computer's, which in a container is the host's loopback
// (LEAFEN_PUBLISHED_PORT) and no other computer reaches: an agent on
// another computer of the office has the address to connect at. "" where
// no administrator has opened it at such an address.
func setupNetworkAddress(app core.App) string {
	used := []string{}
	// dropped read: a status's words only; unread, the network's address goes unnamed
	if err := app.DB().NewQuery(`SELECT [[origin]] FROM {{leafen_server_administrator_addresses}}
		ORDER BY [[used_at]] DESC, [[origin]]`).Column(&used); err != nil {
		return ""
	}
	for _, origin := range used {
		if parsed, err := url.Parse(origin); err == nil && placeOfHost(hostName(parsed.Host)) == placeNetwork {
			return origin
		}
	}
	return ""
}
