package app

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Remote access comes back by itself. The way out the administrator chose
// is started again whenever it stops — waiting longer each time it keeps
// failing, so a way that can't open costs the server little — and at once
// when this computer's network comes back: a NAS up before its router after
// a power cut, a container whose network was taken away and given back, a
// cable or Wi-Fi back. While it is down the remote access screen and an
// administrator agent's leafen_remote_access say so and why, open screens
// follow it (server_settings_follow.go), and the server's log says when it
// went down and when it opened again. No one has to press anything.
//
// The network is read from this computer alone and nothing is sent for it:
// whether the system has a route out, and which addresses its network
// interfaces hold. A route can stand while the router or the provider
// beyond it is down; then the way comes back at its next try, within
// tunnelRetryMost.

const (
	// The first wait before a way that stopped starts again, and the longest
	// it grows to while it keeps failing.
	tunnelRetryFirst = 2 * time.Second
	tunnelRetryMost  = time.Minute
	// How often the server looks at its network while it waits to start a
	// way again, and while one is open.
	tunnelNetworkLookWaiting = 2 * time.Second
	tunnelNetworkLookOpen    = 10 * time.Second
)

// tunnelOfflineText is why a way waits while this computer has no route out.
const tunnelOfflineText = "This computer has no network to reach outside with; remote access opens again by itself as soon as it has."

// tunnelNetwork is what this computer has to reach outside with.
type tunnelNetwork struct {
	// A route leads out of this computer.
	routed bool
	// The addresses its network interfaces hold, loopback and link-local left out.
	addresses string
}

// lookTunnelNetwork reads this computer's network now.
var lookTunnelNetwork = func() tunnelNetwork {
	return tunnelNetwork{routed: routeLeadsOut(), addresses: interfaceAddresses()}
}

// cameBack says whether the network is back since before: a route out where
// there was none, or other addresses with one (another network, a new lease).
func (network tunnelNetwork) cameBack(before tunnelNetwork) bool {
	return network.routed && (!before.routed || network.addresses != before.addresses)
}

// routeLeadsOut says whether the system has a route out of this computer, to
// IPv4 or IPv6: a UDP socket's connect only asks for one, and fails at once
// where there is none (a container without its network, no cable, Wi-Fi off).
func routeLeadsOut() bool {
	for _, target := range []string{"192.0.2.1:9", "[2001:db8::1]:9"} {
		// outward: a UDP connect sends nothing; it asks the system for a route to a documentation address no one holds
		conn, err := net.Dial("udp", target)
		if err == nil {
			_ = conn.Close()
			return true
		}
	}
	return false
}

func interfaceAddresses() string {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	kept := make([]string, 0, len(addresses))
	for _, address := range addresses {
		prefix, err := netip.ParsePrefix(address.String())
		if err != nil {
			continue
		}
		if ip := prefix.Addr(); !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
			kept = append(kept, ip.String())
		}
	}
	sort.Strings(kept)
	return strings.Join(kept, ",")
}

// supervise keeps the way running until it is ended, starting it again after
// it stops: after tunnelRetryFirst, twice as long each time it fails quickly
// up to tunnelRetryMost, and at once when the network comes back.
func (tunnel *serverTunnel) supervise(ctx context.Context, settings serverTunnelSettings, token string) {
	wait := tunnelRetryFirst
	for ctx.Err() == nil {
		started := time.Now()
		failure := tunnel.runOnce(ctx, settings, token)
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			wait = tunnelRetryFirst
		}
		network := lookTunnelNetwork()
		tunnel.set(serverTunnelStateRetrying, "", offlineFailure(failure, network))
		cameBack, ended := waitTunnelRetry(ctx, wait, network)
		if ended {
			return
		}
		if wait = min(wait*2, tunnelRetryMost); cameBack {
			wait = tunnelRetryFirst
		}
	}
}

// waitTunnelRetry waits before the next start: wait long, or until the
// network comes back since before (cameBack), or until the way is ended.
func waitTunnelRetry(ctx context.Context, wait time.Duration, before tunnelNetwork) (cameBack, ended bool) {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	look := time.NewTicker(tunnelNetworkLookWaiting)
	defer look.Stop()
	for {
		select {
		case <-ctx.Done():
			return false, true
		case <-timer.C:
			return false, false
		case <-look.C:
			if lookTunnelNetwork().cameBack(before) {
				return true, false
			}
		}
	}
}

// setDropped says an open way lost its connection while its program keeps
// running to get it back: retrying, and why. Its address stays the server's,
// for links and requests alike, since it comes back at the same one.
func (tunnel *serverTunnel) setDropped(failure tunnelFailure) {
	tunnel.mu.Lock()
	dropping := tunnel.state == serverTunnelStateOn
	if !dropping && (tunnel.state != serverTunnelStateRetrying || tunnel.url == "") {
		tunnel.mu.Unlock()
		return
	}
	if dropping || failure.kind != tunnel.failure.kind {
		noteServerSettingsChangedSoon(tunnel.app)
	}
	if dropping {
		tunnel.since = time.Now().UnixMilli()
	}
	tunnel.state, tunnel.failure = serverTunnelStateRetrying, failure
	address := tunnel.url
	tunnel.mu.Unlock()
	if dropping {
		logTunnelTurn(tunnel.app, serverTunnelStateRetrying, address, failure)
	}
}

// watchOpenNetwork keeps an open way's state true to this computer's network
// until ctx ends — dropped while no route leads out, open at address again
// once one does — for a way that gets its connection back by itself and
// doesn't say when it lost it (Tailscale).
func (tunnel *serverTunnel) watchOpenNetwork(ctx context.Context, address string) {
	look := time.NewTicker(tunnelNetworkLookOpen)
	defer look.Stop()
	dropped := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-look.C:
		}
		switch routed := lookTunnelNetwork().routed; {
		case !routed && !dropped:
			dropped = true
			tunnel.setDropped(failedTunnel(tunnelFailureOffline, tunnelOfflineText))
		case routed && dropped:
			dropped = false
			tunnel.set(serverTunnelStateOn, address, noTunnelFailure)
		}
	}
}

// sayStartingNetwork says, while a way is starting, that it waits for this
// computer's network, and takes that back once the network is there.
func (tunnel *serverTunnel) sayStartingNetwork() {
	offline := !lookTunnelNetwork().routed
	tunnel.mu.Lock()
	defer tunnel.mu.Unlock()
	if tunnel.state != serverTunnelStateStarting || offline == (tunnel.failure.kind == tunnelFailureOffline) {
		return
	}
	tunnel.failure = noTunnelFailure
	if offline {
		tunnel.failure = failedTunnel(tunnelFailureOffline, tunnelOfflineText)
	}
	noteServerSettingsChangedSoon(tunnel.app)
}

// logTunnelTurn writes a way's turns to the server's log and its output — a
// container's or a NAS's log among them: open at its address, and down with
// why; once a turn, not at every try.
func logTunnelTurn(app core.App, state, address string, failure tunnelFailure) {
	if app == nil {
		return
	}
	switch state {
	case serverTunnelStateOn:
		app.Logger().Info("Remote access is open", "address", address)
		fmt.Println("Remote access is open at " + address + ".")
	case serverTunnelStateRetrying:
		app.Logger().Warn("Remote access is down; it opens again by itself", "kind", failure.kind, "reason", failure.text)
		fmt.Println("Warning: remote access is down (" + failure.kind + "); it opens again by itself. " + failure.text)
	}
}
