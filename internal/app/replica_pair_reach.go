package app

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Where the two servers of a pair reach each other, besides each one's
// public address. That address can be the same for both: a tunnel follows
// the data to the server that took over, so an old primary paired again as
// the standby still names it, though its tunnel runs no more (2026-12-02: the
// primary asked its standby at its own address, found itself, and said the
// pair didn't reach each other). Each beat carries the server's other
// addresses — the one on its network its administrators open it at, and the
// one it listens at when that names a host — and the other server asks
// them in turn, the one that answered last first. A primary never asks its
// own public address: that is itself; the server answering a check must be
// the pair's other one (checkReplicaPair), so asking a wrong address is only
// a check unanswered.

// pairReachMost is how many other addresses a beat carries.
const pairReachMost = 3

// serverListenAddress is where this server listens, kept as it starts serving.
var serverListenAddress atomic.Pointer[string]

func noteServerListenAddress(event *core.ServeEvent) {
	if event.Server != nil && event.Server.Addr != "" {
		address := event.Server.Addr
		serverListenAddress.Store(&address)
	}
}

// pairReachCache keeps the addresses a minute: the beat goes out every two seconds.
var pairReachCache struct {
	mu   sync.Mutex
	dir  string
	at   time.Time
	kept []string
}

// pairReach is this server's other addresses for its pair, none its public one.
func pairReach(app core.App) []string {
	if app == nil {
		return nil
	}
	pairReachCache.mu.Lock()
	defer pairReachCache.mu.Unlock()
	if pairReachCache.dir == app.DataDir() && time.Since(pairReachCache.at) < time.Minute {
		return pairReachCache.kept
	}
	public := webOrigin(configuredPublicOrigin())
	kept := []string{}
	add := func(address string) {
		origin := webOrigin(address)
		if origin == "" || origin == public || len(kept) >= pairReachMost {
			return
		}
		for _, already := range kept {
			if already == origin {
				return
			}
		}
		kept = append(kept, origin)
	}
	add(setupNetworkAddress(app))
	add(configuredServerAddress())
	for _, origin := range listenOrigins() {
		add(origin)
	}
	pairReachCache.dir, pairReachCache.at, pairReachCache.kept = app.DataDir(), time.Now(), kept
	return kept
}

// listenOrigins are the addresses the server listens at: its host, or for
// every host, this computer's addresses on its network — not in a container,
// whose addresses no other computer opens.
func listenOrigins() []string {
	held := serverListenAddress.Load()
	if held == nil {
		return nil
	}
	host, port, err := net.SplitHostPort(*held)
	if err != nil {
		return nil
	}
	if address, err := netip.ParseAddr(host); host != "" && (err != nil || !address.IsUnspecified()) {
		return []string{"http://" + net.JoinHostPort(host, port)}
	}
	if runningInContainer() {
		return nil
	}
	interfaces, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	origins := []string{}
	for _, each := range interfaces {
		prefix, err := netip.ParsePrefix(each.String())
		if err == nil && addressToOpenInNetwork(prefix.Addr()) {
			origins = append(origins, "http://"+net.JoinHostPort(prefix.Addr().Unmap().String(), port))
		}
	}
	return origins
}

// pairCandidates are the other server's addresses to ask, its public one
// first, without own (a primary's own public address) and repeats.
func pairCandidates(origin string, reach []string, own string) []string {
	own = webOrigin(own)
	candidates := []string{}
	for _, address := range append([]string{origin}, reach...) {
		address = webOrigin(address)
		if address == "" || address == own {
			continue
		}
		seen := false
		for _, already := range candidates {
			seen = seen || already == address
		}
		if !seen {
			candidates = append(candidates, address)
		}
	}
	return candidates
}

// askPair asks the pair's other server at each of its addresses, first the
// one that answered last, until one answers; it answers that answer and where.
func askPair(ctx context.Context, candidates []string, first, secret, holder, serving string) (replicaPairAnswer, string, error) {
	ordered := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate == first {
			ordered = append([]string{candidate}, ordered...)
		} else {
			ordered = append(ordered, candidate)
		}
	}
	for _, candidate := range ordered {
		if answer, err := checkReplicaPair(ctx, candidate, secret, holder, serving); err == nil {
			return answer, candidate, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return replicaPairAnswer{}, "", errReplicaPairUnanswered
}

// standbyAddress is the address a primary names its standby by: the one its
// direct check was answered at, else the first it would ask; "" when the
// standby gives none but this server's own.
func (lease *primaryLease) standbyAddress(standby *replicaStandbyBeat) string {
	if standby == nil {
		return ""
	}
	candidates := pairCandidates(standby.Origin, standby.Reach, configuredPublicOrigin())
	lease.mu.Lock()
	reached := lease.reached
	lease.mu.Unlock()
	for _, candidate := range candidates {
		if candidate == reached {
			return reached
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

func (lease *primaryLease) noteReached(address string) {
	lease.mu.Lock()
	defer lease.mu.Unlock()
	lease.reached = address
}

// takeoverFrom is the server a takeover note names: the primary's public
// address, unless that is this server's own now — the tunnel came along —
// when it is one of the primary's other addresses, which tells the two apart.
func takeoverFrom(takeover map[string]any) string {
	from, _ := takeover["from"].(string)
	if from == "" || webOrigin(from) != webOrigin(configuredPublicOrigin()) {
		return from
	}
	reach, _ := takeover["reach"].([]any)
	for _, each := range reach {
		if address, ok := each.(string); ok && webOrigin(address) != "" && webOrigin(address) != webOrigin(configuredPublicOrigin()) {
			return address
		}
	}
	return ""
}
