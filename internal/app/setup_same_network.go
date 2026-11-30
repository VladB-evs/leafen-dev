package app

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The first setup asks no code of a person on the server's own network (a
// person who had
// just installed Leafen on a NAS was stopped by a code they couldn't know
// where to find): a request from this computer (loopback), a private network
// (RFC 1918, IPv6 unique local), a link-local address, or Tailscale
// (100.64.0.0/10) makes the first administrator from a name alone. Behind a
// reverse proxy — a NAS's (Synology's adds X-Real-IP and X-Forwarded-For),
// Caddy, Nginx — the connection comes from the proxy, so where that
// connection is the network's own, every original address the proxy passed
// on (Forwarded, X-Forwarded-For, X-Real-Ip) must be the network's too. A
// header is read only behind such a peer: one sent from outside straight to
// the server proves nothing, and one a person outside sends through the
// proxy stands left of the address the proxy adds, which is theirs. Nothing
// to set up for anyone. A request from the outside internet still takes the
// code (setup_code.go), and its screen names where the setup link is. The
// headers are read where every request's address is (client_address.go);
// this rule is the stricter reading of them.
//
// A server in a container behind a port mapping sees every visitor — the
// office's and, through a forwarded port, the internet's — come from its
// container network's gateway (container_gateway_address.go), and the
// mapping passes on whatever headers the visitor wrote. Such a visitor
// counts as the network's only in the first twelve hours after the server
// first started, which a NAS's first setup falls in; after them, a server
// still not set up takes the setup link, and its screen says why and where
// the link is (setupAddressUnproven).

// setupContainerGatewaySpan is how long after the server first starts a
// visitor through its container network's gateway sets it up with a name
// alone.
const setupContainerGatewaySpan = 12 * time.Hour

// tunnelClientUnknownKey marks a request that came through Leafen's own
// tunnel door with no person's address (server_tunnel_door.go): it came from
// outside all the same.
type tunnelClientUnknownKey struct{}

// requestFromNetwork says whether a request comes from this computer or its
// network, through every proxy it passed.
func requestFromNetwork(request *http.Request) bool {
	if unknown, _ := request.Context().Value(tunnelClientUnknownKey{}).(bool); unknown {
		return false
	}
	if !addressInNetwork(parseForwardedAddress(request.RemoteAddr)) {
		return false
	}
	for _, original := range forwardedOriginalAddresses(request.Header) {
		if !addressInNetwork(parseForwardedAddress(original)) {
			return false
		}
	}
	return true
}

// setupAddressUnproven says whether a request the network rule above lets
// in came through the container network's gateway after the span in which
// such a visitor still sets the server up with a name alone.
func setupAddressUnproven(app core.App, request *http.Request) bool {
	return requestThroughContainerGateway(request) && time.Since(serverFirstStarted(app)) >= setupContainerGatewaySpan
}

// markTunnelClientUnknown keeps on a request that it came through the door
// without a person's address.
func markTunnelClientUnknown(e *core.RequestEvent) {
	e.Request = e.Request.WithContext(context.WithValue(e.Request.Context(), tunnelClientUnknownKey{}, true))
}

// setupHomeAddress is an address in the server's own network the server
// knows opens it, for the outside's setup screen to name: the one written
// (LEAFEN_PUBLIC_URL) when it is in the network, else the network's address
// this request's connection came in on that a person there opens
// (addressToOpenInNetwork) — not in a container, whose addresses are its own
// little network's rather than the home's, nor on a connection that came in
// over TLS, whose certificate names the server, not an address: an address
// would open with a certificate warning. "" when it knows none.
func setupHomeAddress(request *http.Request) string {
	if written := configuredServerAddress(); written != "" {
		if parsed, err := url.Parse(written); err == nil && !hostOutsideNetwork(parsed.Host) && !mcpLoopbackHost(parsed.Host) {
			return written
		}
	}
	if runningInContainer() || request.TLS != nil {
		return ""
	}
	local, ok := request.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok || local == nil {
		return ""
	}
	address, err := netip.ParseAddrPort(local.String())
	if err != nil || !addressToOpenInNetwork(address.Addr()) {
		return ""
	}
	return "http://" + netip.AddrPortFrom(address.Addr().WithZone("").Unmap(), address.Port()).String()
}
