package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page still open at one of the server's earlier addresses goes on at the
// address the server answers at now once its person gives it that one
// (web/src/lib/addressCarry.ts): its requests carry its sign-in as a bearer
// token and pass at any origin, but a page's live connections — a page's
// room, the workspace's changes — open only from the server's own address,
// so the text typed there while the address was gone stayed on that
// device for good (2026-12-02: three edits in a tab at a quick tunnel's
// address after Leafen started again at another). They open from an earlier
// address of this server too: one that forwards here (server_address_forwarding.go)
// and a quick tunnel's the server came up at before, which nothing forwards
// from — kept a while in the data folder, as a tab can be opened again days
// later. Like the packaged client's page, such a page gains nothing without
// its sign-in.

const (
	earlierQuickAddressesFile = "earlier-quick-addresses.json"
	earlierQuickAddressKept   = 30 * 24 * time.Hour
	earlierQuickAddressesMost = 20
	earlierQuickStoreKey      = "leafenEarlierQuickAddresses"
)

type earlierQuickAddress struct {
	Origin string `json:"origin"`
	Until  int64  `json:"until"`
}

type earlierQuickAddresses struct {
	mu    sync.Mutex
	read  bool
	known []earlierQuickAddress
}

func earlierQuickAddressesPath(app core.App) string {
	return filepath.Join(app.DataDir(), addressWatchFolder, earlierQuickAddressesFile)
}

func earlierQuickAddressesOf(app core.App) *earlierQuickAddresses {
	kept, _ := app.Store().GetOrSet(earlierQuickStoreKey, func() any { return &earlierQuickAddresses{} }).(*earlierQuickAddresses)
	return kept
}

// current are the addresses not yet over, read from the data folder the first time.
func (kept *earlierQuickAddresses) current(app core.App, now time.Time) []earlierQuickAddress {
	if !kept.read {
		kept.read = true
		// dropped read: none kept is none to open from
		if data, err := os.ReadFile(earlierQuickAddressesPath(app)); err == nil {
			_ = json.Unmarshal(data, &kept.known)
		}
	}
	live := []earlierQuickAddress{}
	for _, address := range kept.known {
		if address.Until > now.UnixMilli() {
			live = append(live, address)
		}
	}
	kept.known = live
	return live
}

// rememberEarlierQuickAddress keeps a quick tunnel's address the server no
// longer has.
func rememberEarlierQuickAddress(app core.App, origin string) {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	if app == nil || origin == "" {
		return
	}
	kept := earlierQuickAddressesOf(app)
	kept.mu.Lock()
	defer kept.mu.Unlock()
	now := time.Now()
	next := []earlierQuickAddress{}
	for _, address := range kept.current(app, now) {
		if !sameAddress(address.Origin, origin) {
			next = append(next, address)
		}
	}
	next = append(next, earlierQuickAddress{Origin: origin, Until: now.Add(earlierQuickAddressKept).UnixMilli()})
	if len(next) > earlierQuickAddressesMost {
		next = next[len(next)-earlierQuickAddressesMost:]
	}
	kept.known = next
	if os.MkdirAll(filepath.Dir(earlierQuickAddressesPath(app)), 0o700) != nil {
		return
	}
	data, _ := json.Marshal(next)
	if err := os.WriteFile(earlierQuickAddressesPath(app), data, 0o600); err != nil {
		app.Logger().Warn("leafen earlier quick address not kept", "error", err)
	}
}

// socketOriginsOf are the origins besides the server's own a page's live
// connection may come from: the packaged client's page, and the server's
// earlier addresses.
func socketOriginsOf(app core.App) []string {
	origins := append(append([]string{}, packagedClientOrigins...), earlierServerAddresses()...)
	if app == nil {
		return origins
	}
	kept := earlierQuickAddressesOf(app)
	kept.mu.Lock()
	defer kept.mu.Unlock()
	for _, address := range kept.current(app, time.Now()) {
		origins = append(origins, address.Origin)
	}
	return origins
}
