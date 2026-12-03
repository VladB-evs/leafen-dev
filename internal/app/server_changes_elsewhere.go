package app

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A server whose data lives elsewhere takes no changes of its own: one whose
// data moved to another server that took its replica over (replica_owner.go),
// and a standby, which only follows its primary and, when it takes over,
// replaces its own data with the primary's — pages, comments, accounts and
// administrators alike (replica_standby.go). There is one writer of a pair's
// data; what a standby took before would go without a word as it took over
// (2026-12-02: a runbook copy, comments and a standby's own administrator
// were gone after a takeover). Reading, signing in, a person's own display
// settings and the backup settings, where the pair is looked after, still
// work; a refusal says where the data is, for a person, a script or an agent
// to go on there. A moved server's Notion-compatible API answers reads that
// way too: what it holds is from before the move, and a script reading it
// would take it for the data (2026-12-02: a script at the office address read
// pages from before the takeover with no word).

// serverAway is why this server's data lives elsewhere, and where.
type serverAway struct {
	// standby: following a primary; else moved.
	standby bool
	// where is the other server's address, "" unknown.
	where string
	// name is the server's own name, which a moved server's data carried
	// along to the server that took it over.
	name string
}

// serverAwayOf is why this server takes no changes of its own, nil when it
// does. A moved server that follows the server that took its data, as its
// standby, is a standby.
func serverAwayOf(app core.App) *serverAway {
	if standby, primary := standbyFollowing(app); standby {
		return &serverAway{standby: true, where: webOrigin(primary)}
	}
	fence := readReplicaFence(app.DataDir())
	if fence == nil {
		return nil
	}
	away := &serverAway{where: webOrigin(fence.MovedTo)}
	if settings, err := loadAdministratorSettings(app); err == nil { // dropped read: the name only adds to the words; unread, they name the address alone
		away.name = strings.TrimSpace(settings.ServerName)
	}
	return away
}

// serverChangesElsewhere says this server takes no changes of its own: its
// data moved, or it is a standby. Read on every live write too.
func serverChangesElsewhere(app core.App) bool {
	if dataMovedAway(app) {
		return true
	}
	standby, _ := standbyFollowing(app)
	return standby
}

// The standby setting is read on every change, so it is looked at again only
// every second, and at once after it changes (forgetStandbyFollowing).
var standbyFollowingCache struct {
	mu      sync.Mutex
	dir     string
	at      time.Time
	standby bool
	primary string
}

// standbyFollowing says whether this server follows a primary as its
// standby, and the primary's address.
func standbyFollowing(app core.App) (bool, string) {
	if app == nil {
		return false, ""
	}
	standbyFollowingCache.mu.Lock()
	defer standbyFollowingCache.mu.Unlock()
	dir := app.DataDir()
	if standbyFollowingCache.dir != dir || time.Since(standbyFollowingCache.at) > time.Second {
		stored, err := loadScheduledBackup(app)
		// dropped read: unread, the last answer stands, as the settings' busy read leaves the replica as it goes
		if err != nil && standbyFollowingCache.dir == dir {
			return standbyFollowingCache.standby, standbyFollowingCache.primary
		}
		standbyFollowingCache.dir, standbyFollowingCache.at = dir, time.Now()
		standbyFollowingCache.standby, standbyFollowingCache.primary = err == nil && stored.StandbyEnabled, stored.StandbyPrimaryOrigin
		if runner, ok := app.Store().Get(replicationRunnerStoreKey).(*replicationRunner); ok && standbyFollowingCache.standby {
			standbyFollowingCache.primary = firstNonEmpty(runner.standbyStatus().PrimaryOrigin, standbyFollowingCache.primary)
		}
	}
	return standbyFollowingCache.standby, standbyFollowingCache.primary
}

func forgetStandbyFollowing() {
	standbyFollowingCache.mu.Lock()
	standbyFollowingCache.at = time.Time{}
	standbyFollowingCache.mu.Unlock()
}

// message says where the data is and that nothing here is kept.
func (away serverAway) message() string {
	if away.standby {
		if away.where != "" {
			return "This server is the standby of " + away.where + ": it follows that server and takes over if it stops answering, " +
				"its own data then replaced by that server's, so it takes no changes of its own. Make them at " + away.where + "."
		}
		return "This server is a standby: it follows its primary and takes over if the primary stops answering, " +
			"its own data then replaced by the primary's, so it takes no changes of its own. Make them on the primary."
	}
	if away.where != "" {
		return "This server's data moved to another server, now at " + away.where +
			": what this server holds is from before the move, and changes here aren't kept. Go on at " + away.where + "."
	}
	if away.name != "" {
		return "This server's data moved to another server, which goes on as “" + away.name +
			"”: what this server holds is from before the move, and changes here aren't kept. Go on at that server's Leafen address."
	}
	return "This server's data moved to another server: what this server holds is from before the move, and changes here " +
		"aren't kept. Go on at the Leafen address of the server that took it over."
}

func (away serverAway) code() string {
	if away.standby {
		return errorCodeServerStandby
	}
	return errorCodeServerMoved
}

// refuse answers a request in its API's own form: the Notion-compatible
// API's in Notion's envelope, request_id last (serveNotionAnswer), with where
// to go as data a script reads.
func (away serverAway) refuse(event *core.RequestEvent) error {
	if notionAPIRequest(event.Request.URL.Path) {
		return serveNotionAnswer(event, func() error {
			return notionCompatibilityErrorWithData(event, http.StatusServiceUnavailable, "service_unavailable", away.message(),
				map[string]any{"leafen_code": away.code(), "go_to": away.where}, nil)
		})
	}
	return apiError(event, http.StatusServiceUnavailable, away.code(), away.message())
}

func notionAPIRequest(path string) bool {
	return path == notionAPIRoot || strings.HasPrefix(path, notionAPIRoot+"/")
}

// refuseChangesWhenMoved answers a change with where the data is once it
// lives elsewhere, and a moved server's Notion-compatible API reads the same
// way; a primary that can't reach its backup place, where its standby may take
// over, takes changes again once it can.
func refuseChangesWhenMoved(event *core.RequestEvent) error {
	method, path := event.Request.Method, event.Request.URL.Path
	reading := method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
	if reading && (method == http.MethodOptions || !notionAPIRequest(path) || !dataMovedAway(event.App)) {
		return event.Next()
	}
	away := serverAwayOf(event.App)
	if reading {
		if away == nil || away.standby {
			return event.Next()
		}
		return away.refuse(event)
	}
	if away == nil {
		if replicationPaused(event.App) && !changeAllowedWhileStopped(path) && !mcpCallKeptApart(event, false) {
			return apiError(event, http.StatusServiceUnavailable, errorCodeServerPaused,
				"This server can't reach its backup place, where its standby may take over; changes wait until it can.")
		}
		return event.Next()
	}
	if changeAllowedWhileStopped(path) || (away.standby && standbyOwnSetting(path)) || mcpCallKeptApart(event, !away.standby) {
		return event.Next()
	}
	return away.refuse(event)
}

// standbyOwnSetting is a standby's own way of being reached from outside,
// which its primary and the apps use to reach it while it follows; the
// primary's replaces it as it takes over. A moved server runs none at all.
func standbyOwnSetting(path string) bool {
	return path == apiRoot+serverTunnelPath || strings.HasPrefix(path, apiRoot+serverTunnelPath+"/")
}

// changeAllowedWhileStopped is a change a moved, standby or paused server
// still takes: signing in, an agent's too (its connection, a key, OAuth), a
// person's own display settings, the backup settings, and counting the
// server's usage for its settings (2026-12-02: a standby's settings said they
// couldn't count it).
func changeAllowedWhileStopped(path string) bool {
	return strings.Contains(path, "/auth-with-") || strings.Contains(path, "/auth-refresh") ||
		strings.HasPrefix(path, apiRoot+"/auth/") || strings.HasPrefix(path, apiRoot+"/admin/backups/") ||
		path == apiRoot+"/admin/reports" ||
		strings.HasPrefix(path, apiRoot+"/mcp/") || strings.HasPrefix(path, "/oauth/") ||
		path == apiRoot+"/account/display-preferences" || path == apiRoot+"/account/language"
}

// mcpReadOnlyBySurface keeps each MCP surface's tools marked read-only, for
// the refusal above to tell a call that only reads (newMCPHTTPHandler).
var mcpReadOnlyBySurface [2]atomic.Pointer[map[string]bool]

func keepMCPReadOnlyTools(surface mcpToolSurface, readOnly map[string]bool) {
	if int(surface) < len(mcpReadOnlyBySurface) {
		mcpReadOnlyBySurface[surface].Store(&readOnly)
	}
}

// mcpCallKeptApart says whether an MCP request goes on at a server that takes
// no changes of its own: the protocol's own messages, and calls only of
// leafen_call — whose operation meets this refusal again as its own request —
// and of tools that only read. A moved server lets through only the pair's
// own read-only tools among those: what the rest read is from before the move
// (an agent reading a standby's state was refused, 2026-12-02).
func mcpCallKeptApart(event *core.RequestEvent, moved bool) bool {
	path := event.Request.URL.Path
	surface := mcpToolSurfaceStrict
	switch path {
	case nativeMCPPath:
		surface = mcpToolSurfaceNative
	case mcpRoutePath, mcpSSERoutePath:
	default:
		return false
	}
	allowed := map[string]bool{"leafen_call": true, "leafen_standby": true, "leafen_server_move": true}
	if kept := mcpReadOnlyBySurface[surface].Load(); kept != nil && !moved {
		for name, readOnly := range *kept {
			allowed[name] = allowed[name] || readOnly
		}
	}
	mayWrite, _ := mcpCallMayWrite(event.Request, allowed)
	return !mayWrite
}
